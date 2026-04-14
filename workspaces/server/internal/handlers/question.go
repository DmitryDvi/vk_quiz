package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/services"
)

type QuestionHandler struct {
	quizSvc *services.QuizService
}

func NewQuestionHandler(quizSvc *services.QuizService) *QuestionHandler {
	return &QuestionHandler{quizSvc: quizSvc}
}

type questionBody struct {
	QuestionType string `json:"question_type"`
	QuestionText string `json:"question_text"`
	ImageUrl     *string `json:"image_url"`
	AnswerMode   string `json:"answer_mode"`
	Points       int32  `json:"points"`
	Options      []struct {
		Text      string `json:"text"`
		IsCorrect bool   `json:"is_correct"`
	} `json:"options"`
}

func (h *QuestionHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	quizID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid quiz id"))
	}

	var body questionBody
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.QuestionText == "" {
		return apierr.Respond(c, apierr.Validation("question_text is required"))
	}
	if body.QuestionType == "" {
		body.QuestionType = "single_choice"
	}
	if body.AnswerMode == "" {
		body.AnswerMode = "classic"
	}
	if body.Points <= 0 {
		body.Points = 1000
	}

	opts := make([]services.AnswerOptionInput, len(body.Options))
	for i, o := range body.Options {
		opts[i] = services.AnswerOptionInput{Text: o.Text, IsCorrect: o.IsCorrect}
	}

	question, err := h.quizSvc.CreateQuestion(c.Context(), services.CreateQuestionInput{
		QuizID:       quizID,
		OrganizerID:  userID,
		QuestionType: body.QuestionType,
		QuestionText: body.QuestionText,
		ImageUrl:     body.ImageUrl,
		AnswerMode:   body.AnswerMode,
		Points:       body.Points,
		Options:      opts,
	})
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(question)
}

func (h *QuestionHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	questionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid question id"))
	}

	var body questionBody
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.QuestionText == "" {
		return apierr.Respond(c, apierr.Validation("question_text is required"))
	}

	opts := make([]services.AnswerOptionInput, len(body.Options))
	for i, o := range body.Options {
		opts[i] = services.AnswerOptionInput{Text: o.Text, IsCorrect: o.IsCorrect}
	}

	question, err := h.quizSvc.UpdateQuestion(c.Context(), services.UpdateQuestionInput{
		ID:           questionID,
		OrganizerID:  userID,
		QuestionType: body.QuestionType,
		QuestionText: body.QuestionText,
		ImageUrl:     body.ImageUrl,
		AnswerMode:   body.AnswerMode,
		Points:       body.Points,
		Options:      opts,
	})
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(question)
}

func (h *QuestionHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	questionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid question id"))
	}

	if err := h.quizSvc.DeleteQuestion(c.Context(), questionID, userID); err != nil {
		return apierr.Respond(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *QuestionHandler) Reorder(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	quizID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid quiz id"))
	}

	var body struct {
		Orders []services.QuestionOrder `json:"orders"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if len(body.Orders) == 0 {
		return apierr.Respond(c, apierr.Validation("orders is required"))
	}

	if err := h.quizSvc.ReorderQuestions(c.Context(), services.ReorderInput{
		QuizID:      quizID,
		OrganizerID: userID,
		Orders:      body.Orders,
	}); err != nil {
		return apierr.Respond(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
