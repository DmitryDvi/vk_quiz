package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/shared/sqlc"
)

type QuizService struct {
	q *sqlc.Queries
}

func NewQuizService(q *sqlc.Queries) *QuizService {
	return &QuizService{q: q}
}

type QuestionWithOptions struct {
	sqlc.Question
	Options []sqlc.AnswerOption `json:"options"`
}

type QuizWithQuestions struct {
	sqlc.Quiz
	Questions []QuestionWithOptions `json:"questions"`
}

type CreateQuizInput struct {
	OrganizerID            uuid.UUID
	Title                  string
	Description            *string
	Category               *string
	TimePerQuestionSec     int32
	RevealDurationSec      int32
	LeaderboardDurationSec int32
	AllowGuests            bool
}

type UpdateQuizInput struct {
	ID                     uuid.UUID
	OrganizerID            uuid.UUID
	Title                  string
	Description            *string
	Category               *string
	TimePerQuestionSec     int32
	RevealDurationSec      int32
	LeaderboardDurationSec int32
	AllowGuests            bool
}

type AnswerOptionInput struct {
	Text      string
	IsCorrect bool
}

type CreateQuestionInput struct {
	QuizID       uuid.UUID
	OrganizerID  uuid.UUID
	QuestionType string
	QuestionText string
	ImageUrl     *string
	AnswerMode   string
	Points       int32
	Options      []AnswerOptionInput
}

type UpdateQuestionInput struct {
	ID           uuid.UUID
	OrganizerID  uuid.UUID
	QuestionType string
	QuestionText string
	ImageUrl     *string
	AnswerMode   string
	Points       int32
	Options      []AnswerOptionInput
}

func (s *QuizService) Create(ctx context.Context, in CreateQuizInput) (sqlc.Quiz, error) {
	quiz, err := s.q.CreateQuiz(ctx, sqlc.CreateQuizParams{
		OrganizerID:            in.OrganizerID,
		Title:                  in.Title,
		Description:            in.Description,
		Category:               in.Category,
		TimePerQuestionSec:     in.TimePerQuestionSec,
		RevealDurationSec:      in.RevealDurationSec,
		LeaderboardDurationSec: in.LeaderboardDurationSec,
		AllowGuests:            in.AllowGuests,
	})
	if err != nil {
		return sqlc.Quiz{}, apierr.Internal(fmt.Errorf("create quiz: %w", err))
	}
	return quiz, nil
}

func (s *QuizService) List(ctx context.Context, organizerID uuid.UUID) ([]sqlc.Quiz, error) {
	quizzes, err := s.q.ListQuizzesByOrganizer(ctx, organizerID)
	if err != nil {
		return nil, apierr.Internal(fmt.Errorf("list quizzes: %w", err))
	}
	return quizzes, nil
}

func (s *QuizService) Get(ctx context.Context, id uuid.UUID) (QuizWithQuestions, error) {
	quiz, err := s.q.GetQuizByID(ctx, id)
	if err != nil {
		return QuizWithQuestions{}, apierr.NotFound("quiz not found")
	}

	questions, err := s.q.GetQuestionsByQuizID(ctx, id)
	if err != nil {
		return QuizWithQuestions{}, apierr.Internal(fmt.Errorf("get questions: %w", err))
	}

	qwo := make([]QuestionWithOptions, 0, len(questions))
	for _, q := range questions {
		opts, err := s.q.GetOptionsByQuestionID(ctx, q.ID)
		if err != nil {
			return QuizWithQuestions{}, apierr.Internal(fmt.Errorf("get options: %w", err))
		}
		qwo = append(qwo, QuestionWithOptions{Question: q, Options: opts})
	}

	return QuizWithQuestions{Quiz: quiz, Questions: qwo}, nil
}

func (s *QuizService) Update(ctx context.Context, in UpdateQuizInput) (sqlc.Quiz, error) {
	existing, err := s.q.GetQuizByID(ctx, in.ID)
	if err != nil {
		return sqlc.Quiz{}, apierr.NotFound("quiz not found")
	}
	if existing.OrganizerID != in.OrganizerID {
		return sqlc.Quiz{}, apierr.Forbidden("not the quiz owner")
	}

	quiz, err := s.q.UpdateQuiz(ctx, sqlc.UpdateQuizParams{
		ID:                     in.ID,
		Title:                  in.Title,
		Description:            in.Description,
		Category:               in.Category,
		TimePerQuestionSec:     in.TimePerQuestionSec,
		RevealDurationSec:      in.RevealDurationSec,
		LeaderboardDurationSec: in.LeaderboardDurationSec,
		AllowGuests:            in.AllowGuests,
	})
	if err != nil {
		return sqlc.Quiz{}, apierr.Internal(fmt.Errorf("update quiz: %w", err))
	}
	return quiz, nil
}

func (s *QuizService) Delete(ctx context.Context, id, organizerID uuid.UUID) error {
	existing, err := s.q.GetQuizByID(ctx, id)
	if err != nil {
		return apierr.NotFound("quiz not found")
	}
	if existing.OrganizerID != organizerID {
		return apierr.Forbidden("not the quiz owner")
	}

	if err := s.q.DeleteQuiz(ctx, id); err != nil {
		return apierr.Internal(fmt.Errorf("delete quiz: %w", err))
	}
	return nil
}

func (s *QuizService) CreateQuestion(ctx context.Context, in CreateQuestionInput) (QuestionWithOptions, error) {
	quiz, err := s.q.GetQuizByID(ctx, in.QuizID)
	if err != nil {
		return QuestionWithOptions{}, apierr.NotFound("quiz not found")
	}
	if quiz.OrganizerID != in.OrganizerID {
		return QuestionWithOptions{}, apierr.Forbidden("not the quiz owner")
	}

	maxOrder, err := s.q.GetMaxQuestionOrder(ctx, in.QuizID)
	if err != nil {
		return QuestionWithOptions{}, apierr.Internal(fmt.Errorf("get max order: %w", err))
	}

	question, err := s.q.CreateQuestion(ctx, sqlc.CreateQuestionParams{
		QuizID:       in.QuizID,
		OrderIndex:   maxOrder + 1,
		QuestionType: in.QuestionType,
		QuestionText: in.QuestionText,
		ImageUrl:     in.ImageUrl,
		AnswerMode:   in.AnswerMode,
		Points:       in.Points,
	})
	if err != nil {
		return QuestionWithOptions{}, apierr.Internal(fmt.Errorf("create question: %w", err))
	}

	opts, err := s.createOptions(ctx, question.ID, in.Options)
	if err != nil {
		return QuestionWithOptions{}, err
	}

	return QuestionWithOptions{Question: question, Options: opts}, nil
}

func (s *QuizService) UpdateQuestion(ctx context.Context, in UpdateQuestionInput) (QuestionWithOptions, error) {
	existing, err := s.q.GetQuestionByID(ctx, in.ID)
	if err != nil {
		return QuestionWithOptions{}, apierr.NotFound("question not found")
	}

	quiz, err := s.q.GetQuizByID(ctx, existing.QuizID)
	if err != nil {
		return QuestionWithOptions{}, apierr.NotFound("quiz not found")
	}
	if quiz.OrganizerID != in.OrganizerID {
		return QuestionWithOptions{}, apierr.Forbidden("not the quiz owner")
	}

	question, err := s.q.UpdateQuestion(ctx, sqlc.UpdateQuestionParams{
		ID:           in.ID,
		QuestionType: in.QuestionType,
		QuestionText: in.QuestionText,
		ImageUrl:     in.ImageUrl,
		AnswerMode:   in.AnswerMode,
		Points:       in.Points,
	})
	if err != nil {
		return QuestionWithOptions{}, apierr.Internal(fmt.Errorf("update question: %w", err))
	}

	if err := s.q.DeleteOptionsByQuestionID(ctx, in.ID); err != nil {
		return QuestionWithOptions{}, apierr.Internal(fmt.Errorf("delete options: %w", err))
	}

	opts, err := s.createOptions(ctx, question.ID, in.Options)
	if err != nil {
		return QuestionWithOptions{}, err
	}

	return QuestionWithOptions{Question: question, Options: opts}, nil
}

func (s *QuizService) DeleteQuestion(ctx context.Context, questionID, organizerID uuid.UUID) error {
	existing, err := s.q.GetQuestionByID(ctx, questionID)
	if err != nil {
		return apierr.NotFound("question not found")
	}

	quiz, err := s.q.GetQuizByID(ctx, existing.QuizID)
	if err != nil {
		return apierr.NotFound("quiz not found")
	}
	if quiz.OrganizerID != organizerID {
		return apierr.Forbidden("not the quiz owner")
	}

	if err := s.q.DeleteQuestion(ctx, questionID); err != nil {
		return apierr.Internal(fmt.Errorf("delete question: %w", err))
	}
	return nil
}

type ReorderInput struct {
	QuizID      uuid.UUID
	OrganizerID uuid.UUID
	Orders      []QuestionOrder
}

type QuestionOrder struct {
	ID         uuid.UUID `json:"id"`
	OrderIndex int32     `json:"order_index"`
}

func (s *QuizService) ReorderQuestions(ctx context.Context, in ReorderInput) error {
	quiz, err := s.q.GetQuizByID(ctx, in.QuizID)
	if err != nil {
		return apierr.NotFound("quiz not found")
	}
	if quiz.OrganizerID != in.OrganizerID {
		return apierr.Forbidden("not the quiz owner")
	}

	for _, o := range in.Orders {
		if err := s.q.UpdateQuestionOrder(ctx, sqlc.UpdateQuestionOrderParams{
			ID:         o.ID,
			OrderIndex: o.OrderIndex,
		}); err != nil {
			return apierr.Internal(fmt.Errorf("update question order: %w", err))
		}
	}
	return nil
}

func (s *QuizService) GetQuestionCount(ctx context.Context, quizID uuid.UUID) (int32, error) {
	maxOrder, err := s.q.GetMaxQuestionOrder(ctx, quizID)
	if err != nil {
		return 0, apierr.Internal(fmt.Errorf("get question count: %w", err))
	}
	return maxOrder + 1, nil
}

func (s *QuizService) GetQuestionsByQuizID(ctx context.Context, quizID uuid.UUID) ([]QuestionWithOptions, error) {
	questions, err := s.q.GetQuestionsByQuizID(ctx, quizID)
	if err != nil {
		return nil, apierr.Internal(fmt.Errorf("get questions: %w", err))
	}

	result := make([]QuestionWithOptions, 0, len(questions))
	for _, q := range questions {
		opts, err := s.q.GetOptionsByQuestionID(ctx, q.ID)
		if err != nil {
			return nil, apierr.Internal(fmt.Errorf("get options: %w", err))
		}
		result = append(result, QuestionWithOptions{Question: q, Options: opts})
	}
	return result, nil
}

func (s *QuizService) createOptions(ctx context.Context, questionID uuid.UUID, inputs []AnswerOptionInput) ([]sqlc.AnswerOption, error) {
	opts := make([]sqlc.AnswerOption, 0, len(inputs))
	for i, opt := range inputs {
		o, err := s.q.CreateAnswerOption(ctx, sqlc.CreateAnswerOptionParams{
			QuestionID: questionID,
			OptionText: opt.Text,
			IsCorrect:  opt.IsCorrect,
			OrderIndex: int32(i),
		})
		if err != nil {
			return nil, apierr.Internal(fmt.Errorf("create option: %w", err))
		}
		opts = append(opts, o)
	}
	return opts, nil
}
