package ws

import (
	"time"

	"github.com/google/uuid"
)

type Envelope struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Client → Server message types
const (
	TypeSubmitAnswer = "submit_answer"
	TypeStartQuiz    = "start_quiz"
	TypeSkip         = "skip"
	TypePause        = "pause"
	TypeResume       = "resume"
	TypeKickPlayer   = "kick_player"
	TypeEndQuiz      = "end_quiz"
	TypePing         = "ping"
)

// Server → Client message types
const (
	TypePlayerJoined   = "player_joined"
	TypePlayerLeft     = "player_left"
	TypePlayerKicked   = "player_kicked"
	TypeQuestionStart  = "question_start"
	TypeQuestionEnd    = "question_end"
	TypeLeaderboard    = "leaderboard"
	TypeTimerPaused    = "timer_paused"
	TypeTimerResumed   = "timer_resumed"
	TypeAnswerAccepted = "answer_accepted"
	TypeQuizFinished   = "quiz_finished"
	TypeError          = "error"
	TypePong           = "pong"
)

// Inbound payloads

type SubmitAnswerPayload struct {
	QuestionID uuid.UUID   `json:"question_id"`
	OptionIDs  []uuid.UUID `json:"option_ids"`
}

type KickPlayerPayload struct {
	UserID uuid.UUID `json:"user_id"`
}

// Outbound payloads

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type PlayerJoinedPayload struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	AvatarUrl   *string   `json:"avatar_url"`
	PlayerCount int       `json:"player_count"`
}

type PlayerLeftPayload struct {
	UserID      uuid.UUID `json:"user_id"`
	PlayerCount int       `json:"player_count"`
}

type PlayerKickedPayload struct {
	UserID uuid.UUID `json:"user_id"`
}

type AnswerOptionInfo struct {
	ID        uuid.UUID `json:"id"`
	Text      string    `json:"text"`
	IsCorrect bool      `json:"is_correct,omitempty"`
}

type QuestionStartPayload struct {
	QuestionIndex  int                `json:"question_index"`
	TotalQuestions int                `json:"total_questions"`
	QuestionID     uuid.UUID          `json:"question_id"`
	QuestionText   string             `json:"question_text"`
	QuestionType   string             `json:"question_type"`
	AnswerMode     string             `json:"answer_mode"`
	ImageUrl       *string            `json:"image_url,omitempty"`
	Options        []AnswerOptionInfo `json:"options"`
	TimeLimitSec   int                `json:"time_limit_sec"`
	StartedAt      time.Time          `json:"started_at"`
}

type AnswerAcceptedPayload struct {
	QuestionID        uuid.UUID   `json:"question_id"`
	SelectedOptionIDs []uuid.UUID `json:"selected_option_ids,omitempty"`
}

type QuestionEndPayload struct {
	QuestionID        uuid.UUID          `json:"question_id"`
	CorrectOptions    []uuid.UUID        `json:"correct_options"`
	Options           []AnswerOptionInfo `json:"options"`
	AnswerStats       map[string]int     `json:"answer_stats,omitempty"`
	RevealDurationSec int                `json:"reveal_duration_sec"`
	StartedAt         time.Time          `json:"started_at"`
}

type LeaderboardEntry struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	AvatarUrl   *string   `json:"avatar_url"`
	Score       int32     `json:"score"`
	Rank        int64     `json:"rank"`
}

type LeaderboardPayload struct {
	Entries            []LeaderboardEntry `json:"entries"`
	DisplayDurationSec int                `json:"display_duration_sec"`
	StartedAt          time.Time          `json:"started_at"`
}

type TimerPausedPayload struct {
	RemainingMs int64 `json:"remaining_ms"`
}

type TimerResumedPayload struct {
	RemainingMs int64     `json:"remaining_ms"`
	StartedAt   time.Time `json:"started_at"`
}

type QuizFinishedPayload struct {
	Leaderboard []LeaderboardEntry `json:"leaderboard"`
}
