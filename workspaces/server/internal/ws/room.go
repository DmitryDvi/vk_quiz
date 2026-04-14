package ws

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type RoomState string

const (
	StateWaiting      RoomState = "waiting"
	StateQuestion     RoomState = "question_active"
	StateAnswerReveal RoomState = "answer_reveal"
	StateLeaderboard  RoomState = "leaderboard"
	StateFinished     RoomState = "finished"
)

type Room struct {
	mu sync.RWMutex

	SessionID      string
	QuizID         uuid.UUID
	OrganizerID    uuid.UUID
	State          RoomState
	CurrentIndex   int
	TotalQuestions int

	organizer    *Client
	participants map[uuid.UUID]*Client

	timer          *time.Timer
	timerStart     time.Time
	timerDuration  time.Duration
	paused         bool
	pauseRemaining time.Duration
	activeQuestion        uuid.UUID
	questionTimeLimitSec int

	lastQuestionEnv    *Envelope
	lastRevealEnv      *Envelope
	lastLeaderboardEnv *Envelope
}

func NewRoom(sessionID string, quizID, organizerID uuid.UUID, totalQuestions int) *Room {
	return &Room{
		SessionID:      sessionID,
		QuizID:         quizID,
		OrganizerID:    organizerID,
		State:          StateWaiting,
		TotalQuestions: totalQuestions,
		participants:   make(map[uuid.UUID]*Client),
	}
}

func (r *Room) AddClient(client *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if client.UserID == r.OrganizerID {
		r.organizer = client
	} else {
		r.participants[client.UserID] = client
	}
}

func (r *Room) RemoveClient(userID uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.organizer != nil && r.organizer.UserID == userID {
		r.organizer = nil
	} else {
		delete(r.participants, userID)
	}
}

func (r *Room) Broadcast(msgType string, data any) {
	msg := Envelope{Type: msgType, Data: data}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.organizer != nil {
		r.organizer.Send(msg)
	}
	for _, p := range r.participants {
		p.Send(msg)
	}
}

func (r *Room) BroadcastToParticipants(msgType string, data any) {
	msg := Envelope{Type: msgType, Data: data}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.participants {
		p.Send(msg)
	}
}

func (r *Room) SendToClient(userID uuid.UUID, msgType string, data any) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	msg := Envelope{Type: msgType, Data: data}
	if r.organizer != nil && r.organizer.UserID == userID {
		r.organizer.Send(msg)
		return
	}
	if p, ok := r.participants[userID]; ok {
		p.Send(msg)
	}
}

func (r *Room) PlayerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.participants)
}

func (r *Room) IsOrganizer(userID uuid.UUID) bool {
	return userID == r.OrganizerID
}

func (r *Room) CacheQuestionStart(env Envelope) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastQuestionEnv = &env
	r.lastRevealEnv = nil
	r.lastLeaderboardEnv = nil
}

func (r *Room) CacheReveal(env Envelope) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastRevealEnv = &env
	r.lastLeaderboardEnv = nil
}

func (r *Room) CacheLeaderboard(env Envelope) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastLeaderboardEnv = &env
}

func (r *Room) GetSyncEnvelopes() []Envelope {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var envs []Envelope
	if r.lastQuestionEnv != nil {
		envs = append(envs, *r.lastQuestionEnv)
	}
	if r.lastRevealEnv != nil {
		envs = append(envs, *r.lastRevealEnv)
	}
	if r.lastLeaderboardEnv != nil {
		envs = append(envs, *r.lastLeaderboardEnv)
	}
	return envs
}

func (r *Room) ConnectedParticipantIDs() []uuid.UUID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]uuid.UUID, 0, len(r.participants))
	for id := range r.participants {
		ids = append(ids, id)
	}
	return ids
}

func (r *Room) HasParticipant(userID uuid.UUID) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.participants[userID]
	return ok
}

func (r *Room) SetActiveQuestionID(questionID uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.activeQuestion = questionID
}

func (r *Room) GetActiveQuestionID() uuid.UUID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.activeQuestion
}

func (r *Room) ClearActiveQuestionID() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.activeQuestion = uuid.Nil
}

func (r *Room) SetQuestionTimeLimitSec(sec int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.questionTimeLimitSec = sec
}

func (r *Room) GetQuestionTimeLimitSec() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.questionTimeLimitSec
}

func (r *Room) SetState(s RoomState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.State = s
}

func (r *Room) GetState() RoomState {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.State
}

// StartTimer starts a countdown for the current question. onExpire is called
// from a goroutine when the timer fires naturally (not when stopped).
func (r *Room) StartTimer(d time.Duration, onExpire func()) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.timer != nil {
		r.timer.Stop()
	}
	r.timerDuration = d
	r.timerStart = time.Now()
	r.paused = false
	r.timer = time.AfterFunc(d, onExpire)
}

// StopTimer stops the current timer and returns remaining duration.
func (r *Room) StopTimer() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.timer == nil {
		return 0
	}
	r.timer.Stop()
	elapsed := time.Since(r.timerStart)
	remaining := r.timerDuration - elapsed
	if remaining < 0 {
		remaining = 0
	}
	return remaining
}

// PauseTimer pauses the timer and returns remaining duration.
func (r *Room) PauseTimer() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.timer == nil || r.paused {
		return r.pauseRemaining
	}
	r.timer.Stop()
	elapsed := time.Since(r.timerStart)
	r.pauseRemaining = r.timerDuration - elapsed
	if r.pauseRemaining < 0 {
		r.pauseRemaining = 0
	}
	r.paused = true
	return r.pauseRemaining
}

// GetTimerSnapshot returns the remaining duration and whether the timer is paused.
func (r *Room) GetTimerSnapshot() (remaining time.Duration, isPaused bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.paused {
		return r.pauseRemaining, true
	}
	if r.timer == nil {
		return 0, false
	}
	elapsed := time.Since(r.timerStart)
	rem := r.timerDuration - elapsed
	if rem < 0 {
		rem = 0
	}
	return rem, false
}

// IsPaused returns whether the room timer is currently paused.
func (r *Room) IsPaused() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.paused
}

// ResumeTimer resumes a paused timer. onExpire is called when it fires.
func (r *Room) ResumeTimer(onExpire func()) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.paused || r.pauseRemaining <= 0 {
		return 0
	}
	r.timerStart = time.Now()
	r.timerDuration = r.pauseRemaining
	r.paused = false
	r.timer = time.AfterFunc(r.pauseRemaining, onExpire)
	return r.pauseRemaining
}
