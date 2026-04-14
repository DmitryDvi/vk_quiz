package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/services"
)

type QuizHandler struct {
	quizSvc *services.QuizService
}

func NewQuizHandler(quizSvc *services.QuizService) *QuizHandler {
	return &QuizHandler{quizSvc: quizSvc}
}

func (h *QuizHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	var body struct {
		Title                  string  `json:"title"`
		Description            *string `json:"description"`
		Category               *string `json:"category"`
		TimePerQuestionSec     int32   `json:"time_per_question_sec"`
		RevealDurationSec      int32   `json:"reveal_duration_sec"`
		LeaderboardDurationSec int32   `json:"leaderboard_duration_sec"`
		AllowGuests            bool    `json:"allow_guests"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.Title == "" {
		return apierr.Respond(c, apierr.Validation("title is required"))
	}
	if body.TimePerQuestionSec <= 0 {
		body.TimePerQuestionSec = 30
	}
	if body.RevealDurationSec <= 0 {
		body.RevealDurationSec = 5
	}
	if body.LeaderboardDurationSec <= 0 {
		body.LeaderboardDurationSec = 10
	}

	quiz, err := h.quizSvc.Create(c.Context(), services.CreateQuizInput{
		OrganizerID:            userID,
		Title:                  body.Title,
		Description:            body.Description,
		Category:               body.Category,
		TimePerQuestionSec:     body.TimePerQuestionSec,
		RevealDurationSec:      body.RevealDurationSec,
		LeaderboardDurationSec: body.LeaderboardDurationSec,
		AllowGuests:            body.AllowGuests,
	})
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(quiz)
}

func (h *QuizHandler) List(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	quizzes, err := h.quizSvc.List(c.Context(), userID)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(quizzes)
}

func (h *QuizHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid quiz id"))
	}

	quiz, err := h.quizSvc.Get(c.Context(), id)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(quiz)
}

func (h *QuizHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid quiz id"))
	}

	var body struct {
		Title                  string  `json:"title"`
		Description            *string `json:"description"`
		Category               *string `json:"category"`
		TimePerQuestionSec     int32   `json:"time_per_question_sec"`
		RevealDurationSec      int32   `json:"reveal_duration_sec"`
		LeaderboardDurationSec int32   `json:"leaderboard_duration_sec"`
		AllowGuests            bool    `json:"allow_guests"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.Title == "" {
		return apierr.Respond(c, apierr.Validation("title is required"))
	}

	quiz, err := h.quizSvc.Update(c.Context(), services.UpdateQuizInput{
		ID:                     id,
		OrganizerID:            userID,
		Title:                  body.Title,
		Description:            body.Description,
		Category:               body.Category,
		TimePerQuestionSec:     body.TimePerQuestionSec,
		RevealDurationSec:      body.RevealDurationSec,
		LeaderboardDurationSec: body.LeaderboardDurationSec,
		AllowGuests:            body.AllowGuests,
	})
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(quiz)
}

func (h *QuizHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid quiz id"))
	}

	if err := h.quizSvc.Delete(c.Context(), id, userID); err != nil {
		return apierr.Respond(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
