package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/services"
	"vkquiz/shared/sqlc"
)

type SessionHandler struct {
	sessionSvc *services.SessionService
	quizSvc    *services.QuizService
}

func NewSessionHandler(sessionSvc *services.SessionService, quizSvc *services.QuizService) *SessionHandler {
	return &SessionHandler{sessionSvc: sessionSvc, quizSvc: quizSvc}
}

func (h *SessionHandler) Start(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	quizID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid quiz id"))
	}

	session, err := h.sessionSvc.Start(c.Context(), quizID, userID)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(session)
}

func (h *SessionHandler) Lookup(c *fiber.Ctx) error {
	roomCode := c.Query("room_code")
	if roomCode == "" {
		return apierr.Respond(c, apierr.BadRequest("room_code query parameter is required"))
	}

	row, err := h.sessionSvc.Lookup(c.Context(), roomCode)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(row)
}

func (h *SessionHandler) Join(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)
	session, _ := c.Locals("user").(sqlc.GetSessionWithUserRow)

	var body struct {
		SessionID uuid.UUID `json:"session_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.SessionID == uuid.Nil {
		return apierr.Respond(c, apierr.Validation("session_id is required"))
	}

	participant, err := h.sessionSvc.Join(c.Context(), body.SessionID, userID, session.IsGuest)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(participant)
}

func (h *SessionHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid session id"))
	}

	session, err := h.sessionSvc.Get(c.Context(), id)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(session)
}

func (h *SessionHandler) Results(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid session id"))
	}

	results, err := h.sessionSvc.Results(c.Context(), id)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(results)
}
