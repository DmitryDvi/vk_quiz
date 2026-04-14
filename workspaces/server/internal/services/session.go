package services

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/shared/sqlc"
)

const roomCodeChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
const roomCodeLen = 6

type SessionService struct {
	q *sqlc.Queries
}

func NewSessionService(q *sqlc.Queries) *SessionService {
	return &SessionService{q: q}
}

func (s *SessionService) Start(ctx context.Context, quizID, organizerID uuid.UUID) (sqlc.QuizSession, error) {
	quiz, err := s.q.GetQuizByID(ctx, quizID)
	if err != nil {
		return sqlc.QuizSession{}, apierr.NotFound("quiz not found")
	}
	if quiz.OrganizerID != organizerID {
		return sqlc.QuizSession{}, apierr.Forbidden("not the quiz owner")
	}

	questions, err := s.q.GetQuestionsByQuizID(ctx, quizID)
	if err != nil {
		return sqlc.QuizSession{}, apierr.Internal(fmt.Errorf("check questions: %w", err))
	}
	if len(questions) == 0 {
		return sqlc.QuizSession{}, apierr.Validation("quiz must have at least one question")
	}

	roomCode, err := s.generateUniqueRoomCode(ctx)
	if err != nil {
		return sqlc.QuizSession{}, err
	}

	session, err := s.q.CreateQuizSession(ctx, sqlc.CreateQuizSessionParams{
		QuizID:   quizID,
		RoomCode: roomCode,
	})
	if err != nil {
		return sqlc.QuizSession{}, apierr.Internal(fmt.Errorf("create quiz session: %w", err))
	}

	return session, nil
}

func (s *SessionService) Lookup(ctx context.Context, roomCode string) (sqlc.LookupSessionRow, error) {
	if roomCode == "" {
		return sqlc.LookupSessionRow{}, apierr.BadRequest("room_code is required")
	}

	row, err := s.q.LookupSession(ctx, roomCode)
	if err != nil {
		return sqlc.LookupSessionRow{}, apierr.NotFound("session not found")
	}
	return row, nil
}

func (s *SessionService) Join(ctx context.Context, sessionID, userID uuid.UUID, isGuest bool) (sqlc.SessionParticipant, error) {
	session, err := s.q.GetQuizSessionWithOrganizer(ctx, sessionID)
	if err != nil {
		return sqlc.SessionParticipant{}, apierr.NotFound("session not found")
	}

	if session.Status == "finished" {
		return sqlc.SessionParticipant{}, apierr.BadRequest("session has already finished")
	}

	if isGuest && !session.AllowGuests {
		return sqlc.SessionParticipant{}, apierr.Forbidden("this quiz does not allow guest players")
	}

	if session.OrganizerID == userID {
		return sqlc.SessionParticipant{QuizSessionID: sessionID, UserID: userID}, nil
	}

	participant, err := s.q.AddParticipant(ctx, sqlc.AddParticipantParams{
		QuizSessionID: sessionID,
		UserID:        userID,
	})
	if err != nil {
		return sqlc.SessionParticipant{}, apierr.Internal(fmt.Errorf("add participant: %w", err))
	}

	return participant, nil
}

func (s *SessionService) Get(ctx context.Context, sessionID uuid.UUID) (sqlc.GetQuizSessionWithOrganizerRow, error) {
	session, err := s.q.GetQuizSessionWithOrganizer(ctx, sessionID)
	if err != nil {
		return sqlc.GetQuizSessionWithOrganizerRow{}, apierr.NotFound("session not found")
	}
	return session, nil
}

func (s *SessionService) Results(ctx context.Context, sessionID uuid.UUID) ([]sqlc.GetSessionResultsRow, error) {
	results, err := s.q.GetSessionResults(ctx, sessionID)
	if err != nil {
		return nil, apierr.Internal(fmt.Errorf("get session results: %w", err))
	}
	return results, nil
}

func (s *SessionService) GetParticipants(ctx context.Context, sessionID uuid.UUID) ([]sqlc.GetParticipantsRow, error) {
	participants, err := s.q.GetParticipants(ctx, sessionID)
	if err != nil {
		return nil, apierr.Internal(fmt.Errorf("get participants: %w", err))
	}
	return participants, nil
}

func (s *SessionService) GetLeaderboard(ctx context.Context, sessionID uuid.UUID) ([]sqlc.GetLeaderboardRow, error) {
	entries, err := s.q.GetLeaderboard(ctx, sessionID)
	if err != nil {
		return nil, apierr.Internal(fmt.Errorf("get leaderboard: %w", err))
	}
	return entries, nil
}

func (s *SessionService) generateUniqueRoomCode(ctx context.Context) (string, error) {
	for range 10 {
		code := generateRoomCode()
		exists, err := s.q.RoomCodeExists(ctx, code)
		if err != nil {
			return "", apierr.Internal(fmt.Errorf("check room code: %w", err))
		}
		if !exists {
			return code, nil
		}
	}
	return "", apierr.Internal(fmt.Errorf("failed to generate unique room code after 10 attempts"))
}

func generateRoomCode() string {
	b := make([]byte, roomCodeLen)
	for i := range b {
		b[i] = roomCodeChars[rand.Intn(len(roomCodeChars))]
	}
	return string(b)
}
