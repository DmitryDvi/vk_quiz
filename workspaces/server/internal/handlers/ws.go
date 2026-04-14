package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"sync"
	"time"

	fws "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"vkquiz/server/internal/services"
	"vkquiz/server/internal/ws"
	"vkquiz/shared/db"
	"vkquiz/shared/sqlc"
)

const lobbyParticipantDisconnectGrace = 10 * time.Second

type WSHandler struct {
	hub        *ws.Hub
	sessionSvc *services.SessionService
	q          *sqlc.Queries
	cleanupMu  sync.Mutex
	pending    map[string]map[uuid.UUID]*time.Timer
}

func NewWSHandler(hub *ws.Hub, sessionSvc *services.SessionService, q *sqlc.Queries) *WSHandler {
	return &WSHandler{
		hub:        hub,
		sessionSvc: sessionSvc,
		q:          q,
		pending:    make(map[string]map[uuid.UUID]*time.Timer),
	}
}

func (h *WSHandler) Upgrade() fiber.Handler {
	return fws.New(func(c *fws.Conn) {
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok || userID == uuid.Nil {
			_ = c.WriteJSON(ws.Envelope{
				Type: ws.TypeError,
				Data: ws.ErrorPayload{Code: "unauthorized", Message: "authentication required"},
			})
			return
		}

		sessionIDStr := c.Query("session_id")
		if sessionIDStr == "" {
			_ = c.WriteJSON(ws.Envelope{
				Type: ws.TypeError,
				Data: ws.ErrorPayload{Code: "bad_request", Message: "session_id query parameter is required"},
			})
			return
		}

		sessionID, err := uuid.Parse(sessionIDStr)
		if err != nil {
			_ = c.WriteJSON(ws.Envelope{
				Type: ws.TypeError,
				Data: ws.ErrorPayload{Code: "bad_request", Message: "invalid session_id"},
			})
			return
		}

		quizSession, err := h.q.GetQuizSessionByID(context.Background(), sessionID)
		if err != nil {
			_ = c.WriteJSON(ws.Envelope{
				Type: ws.TypeError,
				Data: ws.ErrorPayload{Code: "not_found", Message: "session not found"},
			})
			return
		}

		quiz, err := h.q.GetQuizByID(context.Background(), quizSession.QuizID)
		if err != nil {
			_ = c.WriteJSON(ws.Envelope{
				Type: ws.TypeError,
				Data: ws.ErrorPayload{Code: "not_found", Message: "quiz not found"},
			})
			return
		}

		questions, err := h.q.GetQuestionsByQuizID(context.Background(), quizSession.QuizID)
		if err != nil {
			_ = c.WriteJSON(ws.Envelope{
				Type: ws.TypeError,
				Data: ws.ErrorPayload{Code: "internal_error", Message: "failed to load quiz"},
			})
			return
		}

		room := h.hub.GetOrCreateRoom(sessionID.String(), func() *ws.Room {
			return ws.NewRoom(sessionID.String(), quizSession.QuizID, quiz.OrganizerID, len(questions))
		})

		client := ws.NewClient(c.Conn, userID)
		room.AddClient(client)
		h.cancelPendingLobbyRemoval(sessionID, userID)
		defer func() {
			room.RemoveClient(userID)
			if userID != quiz.OrganizerID && room.GetState() == ws.StateWaiting {
				h.scheduleLobbyParticipantRemoval(sessionID, userID, room)
				return
			}

			room.Broadcast(ws.TypePlayerLeft, ws.PlayerLeftPayload{
				UserID:      userID,
				PlayerCount: room.PlayerCount(),
			})
		}()

		if userID != quiz.OrganizerID {
			user, err := h.q.GetUserByID(context.Background(), userID)
			if err == nil {
				room.Broadcast(ws.TypePlayerJoined, ws.PlayerJoinedPayload{
					UserID:      userID,
					DisplayName: user.DisplayName,
					AvatarUrl:   user.AvatarUrl,
					PlayerCount: room.PlayerCount(),
				})
			}
		}

		h.syncClientState(client, room)

		go client.WritePump()

		client.ReadPump(func(env ws.Envelope) {
			h.handleMessage(client, room, quizSession, env)
		})
	})
}

func (h *WSHandler) handleMessage(client *ws.Client, room *ws.Room, session sqlc.QuizSession, env ws.Envelope) {
	switch env.Type {
	case ws.TypePing:
		client.Send(ws.Envelope{Type: ws.TypePong})

	case ws.TypeSubmitAnswer:
		if room.IsOrganizer(client.UserID) {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "forbidden", Message: "Ведущий не может отвечать на вопросы"}})
			return
		}
		raw, err := json.Marshal(env.Data)
		if err != nil {
			return
		}
		var p ws.SubmitAnswerPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "bad_request", Message: "invalid submit_answer payload"}})
			return
		}
		h.handleSubmitAnswer(client, room, session, p)

	case ws.TypeStartQuiz:
		if !room.IsOrganizer(client.UserID) {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "forbidden", Message: "only organizer can start quiz"}})
			return
		}
		h.handleStartQuiz(room, session)

	case ws.TypeSkip:
		if !room.IsOrganizer(client.UserID) {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "forbidden", Message: "only organizer can skip"}})
			return
		}
		h.handleSkip(room, session)

	case ws.TypePause:
		if !room.IsOrganizer(client.UserID) {
			return
		}
		remaining := room.PauseTimer()
		room.Broadcast(ws.TypeTimerPaused, ws.TimerPausedPayload{RemainingMs: remaining.Milliseconds()})

	case ws.TypeResume:
		if !room.IsOrganizer(client.UserID) {
			return
		}
		h.handleResume(room, session)

	case ws.TypeKickPlayer:
		if !room.IsOrganizer(client.UserID) {
			return
		}
		raw, err := json.Marshal(env.Data)
		if err != nil {
			return
		}
		var p ws.KickPlayerPayload
		if err := json.Unmarshal(raw, &p); err != nil {
			return
		}
		room.SendToClient(p.UserID, ws.TypePlayerKicked, ws.PlayerKickedPayload{UserID: p.UserID})
		room.RemoveClient(p.UserID)
		room.Broadcast(ws.TypePlayerLeft, ws.PlayerLeftPayload{
			UserID:      p.UserID,
			PlayerCount: room.PlayerCount(),
		})
		if room.GetState() == ws.StateWaiting {
			_ = h.q.RemoveParticipant(context.Background(), sqlc.RemoveParticipantParams{
				QuizSessionID: session.ID,
				UserID:        p.UserID,
			})
		}

	case ws.TypeEndQuiz:
		if !room.IsOrganizer(client.UserID) {
			return
		}
		h.finishQuiz(room, session)

	default:
		log.Printf("ws: unknown message type: %s from user %s", env.Type, client.UserID)
	}
}

func (h *WSHandler) handleSubmitAnswer(client *ws.Client, room *ws.Room, session sqlc.QuizSession, p ws.SubmitAnswerPayload) {
	if room.IsOrganizer(client.UserID) {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "forbidden", Message: "Ведущий не может отвечать на вопросы"}})
		return
	}
	if !room.HasParticipant(client.UserID) {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "forbidden", Message: "Участник не найден в сессии"}})
		return
	}
	if room.GetState() != ws.StateQuestion {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "question_not_active", Message: "Вопрос сейчас неактивен"}})
		return
	}
	activeQuestionID := room.GetActiveQuestionID()
	if activeQuestionID == uuid.Nil || activeQuestionID != p.QuestionID {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "question_mismatch", Message: "Этот вопрос уже завершён"}})
		return
	}

	remaining, paused := room.GetTimerSnapshot()
	if !paused && remaining <= 0 {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "question_not_active", Message: "Время на вопрос истекло"}})
		return
	}
	if room.IsPaused() {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "game_paused", Message: "Игра на паузе"}})
		return
	}

	ctx := context.Background()
	if db.Pool == nil {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "База данных недоступна"}})
		return
	}

	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось сохранить ответ"}})
		return
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := h.q.WithTx(tx)

	already, err := qtx.HasAnswered(ctx, sqlc.HasAnsweredParams{
		QuizSessionID: session.ID,
		UserID:        client.UserID,
		QuestionID:    p.QuestionID,
	})
	if err != nil {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось проверить ответ"}})
		return
	}
	if already {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "already_answered", Message: "Вы уже ответили на этот вопрос"}})
		return
	}

	opts, err := qtx.GetOptionsByQuestionID(ctx, p.QuestionID)
	if err != nil {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось загрузить варианты"}})
		return
	}

	validOptionSet := make(map[uuid.UUID]bool)
	correctSet := make(map[uuid.UUID]bool)
	for _, o := range opts {
		validOptionSet[o.ID] = true
		if o.IsCorrect {
			correctSet[o.ID] = true
		}
	}

	selectedSet := make(map[uuid.UUID]bool)
	for _, id := range p.OptionIDs {
		if !validOptionSet[id] {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "bad_request", Message: "Выбран несуществующий вариант ответа"}})
			return
		}
		selectedSet[id] = true
	}
	selectedOptionIDs := make([]uuid.UUID, 0, len(selectedSet))
	for id := range selectedSet {
		selectedOptionIDs = append(selectedOptionIDs, id)
	}

	isCorrect := len(selectedSet) == len(correctSet)
	if isCorrect {
		for id := range correctSet {
			if !selectedSet[id] {
				isCorrect = false
				break
			}
		}
	}

	question, err := qtx.GetQuestionByID(ctx, p.QuestionID)
	if err != nil {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось загрузить вопрос"}})
		return
	}

	var pointsAwarded int32
	if isCorrect {
		const graceSeconds = 2.0
		timeLimitSec := room.GetQuestionTimeLimitSec()
		if timeLimitSec <= 0 {
			pointsAwarded = question.Points
		} else {
			effective := float64(timeLimitSec) - graceSeconds
			var ratio float64
			if remaining.Seconds() >= effective || effective <= 0 {
				ratio = 1.0
			} else {
				ratio = remaining.Seconds() / effective
			}
			pts := int32(math.Round(float64(question.Points) * ratio))
			if pts < 1 {
				pts = 1
			}
			pointsAwarded = pts
		}
	}

	_, err = qtx.RecordAnswer(ctx, sqlc.RecordAnswerParams{
		QuizSessionID:     session.ID,
		UserID:            client.UserID,
		QuestionID:        p.QuestionID,
		SelectedOptionIds: selectedOptionIDs,
		IsCorrect:         isCorrect,
		PointsAwarded:     pointsAwarded,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "already_answered", Message: "Вы уже ответили на этот вопрос"}})
			return
		}
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось сохранить ответ"}})
		return
	}

	if isCorrect && pointsAwarded > 0 {
		if err := qtx.UpdateParticipantScore(ctx, sqlc.UpdateParticipantScoreParams{
			QuizSessionID: session.ID,
			UserID:        client.UserID,
			Score:         pointsAwarded,
		}); err != nil {
			client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось обновить счёт"}})
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		client.Send(ws.Envelope{Type: ws.TypeError, Data: ws.ErrorPayload{Code: "internal_error", Message: "Не удалось завершить сохранение ответа"}})
		return
	}

	client.Send(ws.Envelope{Type: ws.TypeAnswerAccepted, Data: ws.AnswerAcceptedPayload{QuestionID: p.QuestionID, SelectedOptionIDs: selectedOptionIDs}})
}

func (h *WSHandler) handleStartQuiz(room *ws.Room, session sqlc.QuizSession) {
	_ = h.q.UpdateQuizSessionStatus(context.Background(), sqlc.UpdateQuizSessionStatusParams{
		ID:     session.ID,
		Status: "active",
	})
	room.SetState(ws.StateQuestion)
	h.broadcastQuestion(room, session, 0)
}

func (h *WSHandler) handleSkip(room *ws.Room, session sqlc.QuizSession) {
	state := room.GetState()
	room.ClearActiveQuestionID()
	room.StopTimer()

	switch state {
	case ws.StateQuestion:
		h.advanceQuestion(room, session)

	case ws.StateAnswerReveal:
		quiz, err := h.q.GetQuizByID(context.Background(), session.QuizID)
		if err != nil {
			return
		}
		leaderSec := int(quiz.LeaderboardDurationSec)
		if leaderSec <= 0 {
			leaderSec = 10
		}
		h.broadcastLeaderboard(room, session, leaderSec, room.CurrentIndex)

	case ws.StateLeaderboard:
		h.broadcastQuestion(room, session, room.CurrentIndex)
	}
}

func (h *WSHandler) handleResume(room *ws.Room, session sqlc.QuizSession) {
	remaining := room.ResumeTimer(func() {
		h.advanceQuestion(room, session)
	})
	room.Broadcast(ws.TypeTimerResumed, ws.TimerResumedPayload{RemainingMs: remaining.Milliseconds(), StartedAt: time.Now()})
}

func (h *WSHandler) broadcastQuestion(room *ws.Room, session sqlc.QuizSession, index int) {
	ctx := context.Background()
	questions, err := h.q.GetQuestionsByQuizID(ctx, session.QuizID)
	if err != nil || index >= len(questions) {
		h.finishQuiz(room, session)
		return
	}

	quiz, err := h.q.GetQuizByID(ctx, session.QuizID)
	if err != nil {
		return
	}

	q := questions[index]
	opts, err := h.q.GetOptionsByQuestionID(ctx, q.ID)
	if err != nil {
		return
	}

	optInfos := make([]ws.AnswerOptionInfo, len(opts))
	for i, o := range opts {
		optInfos[i] = ws.AnswerOptionInfo{ID: o.ID, Text: o.OptionText}
	}

	_ = h.q.UpdateQuizSessionQuestionIndex(ctx, sqlc.UpdateQuizSessionQuestionIndexParams{
		ID:                   session.ID,
		CurrentQuestionIndex: int32(index),
	})

	timeLimitSec := int(quiz.TimePerQuestionSec)
	if timeLimitSec <= 0 {
		timeLimitSec = 30
	}

	room.SetState(ws.StateQuestion)
	room.SetActiveQuestionID(q.ID)
	room.SetQuestionTimeLimitSec(timeLimitSec)
	qPayload := ws.QuestionStartPayload{
		QuestionIndex:  index,
		TotalQuestions: room.TotalQuestions,
		QuestionID:     q.ID,
		QuestionText:   q.QuestionText,
		QuestionType:   q.QuestionType,
		AnswerMode:     q.AnswerMode,
		ImageUrl:       q.ImageUrl,
		Options:        optInfos,
		TimeLimitSec:   timeLimitSec,
		StartedAt:      time.Now(),
	}
	room.CacheQuestionStart(ws.Envelope{Type: ws.TypeQuestionStart, Data: qPayload})
	room.Broadcast(ws.TypeQuestionStart, qPayload)

	room.StartTimer(
		time.Duration(timeLimitSec)*time.Second,
		func() { h.advanceQuestion(room, session) },
	)
}

func (h *WSHandler) advanceQuestion(room *ws.Room, session sqlc.QuizSession) {
	ctx := context.Background()
	questions, err := h.q.GetQuestionsByQuizID(ctx, session.QuizID)
	if err != nil {
		return
	}

	current := room.CurrentIndex
	if current >= len(questions) {
		h.finishQuiz(room, session)
		return
	}

	q := questions[current]
	opts, err := h.q.GetOptionsByQuestionID(ctx, q.ID)
	if err != nil {
		return
	}

	correctIDs := make([]uuid.UUID, 0)
	optInfos := make([]ws.AnswerOptionInfo, len(opts))
	for i, o := range opts {
		optInfos[i] = ws.AnswerOptionInfo{ID: o.ID, Text: o.OptionText, IsCorrect: o.IsCorrect}
		if o.IsCorrect {
			correctIDs = append(correctIDs, o.ID)
		}
	}

	quiz, err := h.q.GetQuizByID(ctx, session.QuizID)
	if err != nil {
		return
	}

	statsRows, _ := h.q.GetAnswerStats(ctx, sqlc.GetAnswerStatsParams{
		QuizSessionID: session.ID,
		QuestionID:    q.ID,
	})
	answerStats := make(map[string]int, len(statsRows))
	for _, row := range statsRows {
		if raw, ok := row.OptionID.([16]byte); ok {
			answerStats[uuid.UUID(raw).String()] = int(row.Count)
		}
	}

	revealSec := int(quiz.RevealDurationSec)
	if revealSec <= 0 {
		revealSec = 5
	}

	room.SetState(ws.StateAnswerReveal)
	room.ClearActiveQuestionID()
	revealPayload := ws.QuestionEndPayload{
		QuestionID:        q.ID,
		CorrectOptions:    correctIDs,
		Options:           optInfos,
		AnswerStats:       answerStats,
		RevealDurationSec: revealSec,
		StartedAt:         time.Now(),
	}
	room.CacheReveal(ws.Envelope{Type: ws.TypeQuestionEnd, Data: revealPayload})
	room.Broadcast(ws.TypeQuestionEnd, revealPayload)

	leaderSec := int(quiz.LeaderboardDurationSec)
	if leaderSec <= 0 {
		leaderSec = 10
	}

	next := current + 1
	room.CurrentIndex = next

	room.StartTimer(time.Duration(revealSec)*time.Second, func() {
		h.broadcastLeaderboard(room, session, leaderSec, next)
	})
}

func (h *WSHandler) broadcastLeaderboard(room *ws.Room, session sqlc.QuizSession, durationSec int, nextIndex int) {
	entries, err := h.q.GetLeaderboard(context.Background(), session.ID)
	if err != nil {
		entries = nil
	}

	lbEntries := make([]ws.LeaderboardEntry, len(entries))
	for i, e := range entries {
		lbEntries[i] = ws.LeaderboardEntry{
			UserID:      e.UserID,
			DisplayName: e.DisplayName,
			AvatarUrl:   e.AvatarUrl,
			Score:       e.Score,
			Rank:        e.Rank,
		}
	}

	room.SetState(ws.StateLeaderboard)
	lbPayload := ws.LeaderboardPayload{
		Entries:            lbEntries,
		DisplayDurationSec: durationSec,
		StartedAt:          time.Now(),
	}
	room.CacheLeaderboard(ws.Envelope{Type: ws.TypeLeaderboard, Data: lbPayload})
	room.Broadcast(ws.TypeLeaderboard, lbPayload)

	if nextIndex >= room.TotalQuestions {
		room.StartTimer(time.Duration(durationSec)*time.Second, func() {
			h.finishQuiz(room, session)
		})
		return
	}

	room.StartTimer(time.Duration(durationSec)*time.Second, func() {
		h.broadcastQuestion(room, session, nextIndex)
	})
}

func (h *WSHandler) finishQuiz(room *ws.Room, session sqlc.QuizSession) {
	room.SetState(ws.StateFinished)
	room.ClearActiveQuestionID()
	_ = h.q.UpdateQuizSessionStatus(context.Background(), sqlc.UpdateQuizSessionStatusParams{
		ID:     session.ID,
		Status: "finished",
	})

	entries, err := h.q.GetLeaderboard(context.Background(), session.ID)
	if err != nil {
		room.Broadcast(ws.TypeQuizFinished, ws.QuizFinishedPayload{})
		return
	}

	leaderboard := make([]ws.LeaderboardEntry, len(entries))
	for i, e := range entries {
		leaderboard[i] = ws.LeaderboardEntry{
			UserID:      e.UserID,
			DisplayName: e.DisplayName,
			AvatarUrl:   e.AvatarUrl,
			Score:       e.Score,
			Rank:        e.Rank,
		}
	}

	room.Broadcast(ws.TypeQuizFinished, ws.QuizFinishedPayload{Leaderboard: leaderboard})
	h.hub.RemoveRoom(session.ID.String())
}

func (h *WSHandler) syncClientState(client *ws.Client, room *ws.Room) {
	state := room.GetState()

	if state == ws.StateWaiting {
		for _, pid := range room.ConnectedParticipantIDs() {
			if pid == client.UserID {
				continue
			}
			user, err := h.q.GetUserByID(context.Background(), pid)
			if err != nil {
				continue
			}
			client.Send(ws.Envelope{
				Type: ws.TypePlayerJoined,
				Data: ws.PlayerJoinedPayload{
					UserID:      pid,
					DisplayName: user.DisplayName,
					AvatarUrl:   user.AvatarUrl,
					PlayerCount: room.PlayerCount(),
				},
			})
		}
		return
	}

	remaining, paused := room.GetTimerSnapshot()

	for _, env := range room.GetSyncEnvelopes() {
		if env.Type == ws.TypeQuestionStart && state == ws.StateQuestion {
			if orig, ok := env.Data.(ws.QuestionStartPayload); ok {
				remSec := int((remaining + time.Second - 1) / time.Second)
				if remaining <= 0 {
					remSec = 0
				}
				patched := orig
				patched.TimeLimitSec = remSec
				patched.StartedAt = time.Now()
				client.Send(ws.Envelope{Type: ws.TypeQuestionStart, Data: patched})
				if paused {
					client.Send(ws.Envelope{
						Type: ws.TypeTimerPaused,
						Data: ws.TimerPausedPayload{RemainingMs: remaining.Milliseconds()},
					})
				}
				continue
			}
		}

		if env.Type == ws.TypeQuestionEnd && state == ws.StateAnswerReveal {
			if orig, ok := env.Data.(ws.QuestionEndPayload); ok {
				remSec := int((remaining + time.Second - 1) / time.Second)
				if remaining <= 0 {
					remSec = 0
				}
				patched := orig
				patched.RevealDurationSec = remSec
				patched.StartedAt = time.Now()
				client.Send(ws.Envelope{Type: ws.TypeQuestionEnd, Data: patched})
				if paused {
					client.Send(ws.Envelope{
						Type: ws.TypeTimerPaused,
						Data: ws.TimerPausedPayload{RemainingMs: remaining.Milliseconds()},
					})
				}
				continue
			}
		}

		if env.Type == ws.TypeLeaderboard && state == ws.StateLeaderboard {
			if orig, ok := env.Data.(ws.LeaderboardPayload); ok {
				remSec := int((remaining + time.Second - 1) / time.Second)
				if remaining <= 0 {
					remSec = 0
				}
				patched := orig
				patched.DisplayDurationSec = remSec
				patched.StartedAt = time.Now()
				client.Send(ws.Envelope{Type: ws.TypeLeaderboard, Data: patched})
				if paused {
					client.Send(ws.Envelope{
						Type: ws.TypeTimerPaused,
						Data: ws.TimerPausedPayload{RemainingMs: remaining.Milliseconds()},
					})
				}
				continue
			}
		}

		client.Send(env)
	}

	if state == ws.StateQuestion && !room.IsOrganizer(client.UserID) {
		activeQID := room.GetActiveQuestionID()
		if activeQID != uuid.Nil {
			sessionUUID, err := uuid.Parse(room.SessionID)
			if err == nil {
				selectedIDs, err := h.q.GetParticipantAnswer(context.Background(), sqlc.GetParticipantAnswerParams{
					QuizSessionID: sessionUUID,
					UserID:        client.UserID,
					QuestionID:    activeQID,
				})
				if err == nil {
					client.Send(ws.Envelope{
						Type: ws.TypeAnswerAccepted,
						Data: ws.AnswerAcceptedPayload{QuestionID: activeQID, SelectedOptionIDs: selectedIDs},
					})
				}
			}
		}
	}
}

func (h *WSHandler) cancelPendingLobbyRemoval(sessionID, userID uuid.UUID) {
	h.cleanupMu.Lock()
	defer h.cleanupMu.Unlock()

	sessionTimers, ok := h.pending[sessionID.String()]
	if !ok {
		return
	}
	timer, ok := sessionTimers[userID]
	if !ok {
		return
	}
	timer.Stop()
	delete(sessionTimers, userID)
	if len(sessionTimers) == 0 {
		delete(h.pending, sessionID.String())
	}
}

func (h *WSHandler) scheduleLobbyParticipantRemoval(sessionID, userID uuid.UUID, room *ws.Room) {
	h.cleanupMu.Lock()
	sessionKey := sessionID.String()
	sessionTimers, ok := h.pending[sessionKey]
	if !ok {
		sessionTimers = make(map[uuid.UUID]*time.Timer)
		h.pending[sessionKey] = sessionTimers
	}
	if old, exists := sessionTimers[userID]; exists {
		old.Stop()
	}
	sessionTimers[userID] = time.AfterFunc(lobbyParticipantDisconnectGrace, func() {
		h.cleanupMu.Lock()
		if timers, ok := h.pending[sessionKey]; ok {
			delete(timers, userID)
			if len(timers) == 0 {
				delete(h.pending, sessionKey)
			}
		}
		h.cleanupMu.Unlock()

		if room.GetState() != ws.StateWaiting || room.HasParticipant(userID) {
			return
		}

		room.Broadcast(ws.TypePlayerLeft, ws.PlayerLeftPayload{
			UserID:      userID,
			PlayerCount: room.PlayerCount(),
		})

		_ = h.q.RemoveParticipant(context.Background(), sqlc.RemoveParticipantParams{
			QuizSessionID: sessionID,
			UserID:        userID,
		})
	})
	h.cleanupMu.Unlock()
}
