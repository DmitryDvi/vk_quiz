package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/shared/sqlc"
)

type DashboardHandler struct {
	q *sqlc.Queries
}

func NewDashboardHandler(q *sqlc.Queries) *DashboardHandler {
	return &DashboardHandler{q: q}
}

func (h *DashboardHandler) MyQuizzes(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	quizzes, err := h.q.GetMyQuizzesWithStats(c.Context(), userID)
	if err != nil {
		return apierr.Respond(c, apierr.Internal(err))
	}
	return c.JSON(quizzes)
}

func (h *DashboardHandler) History(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	history, err := h.q.GetParticipationHistory(c.Context(), userID)
	if err != nil {
		return apierr.Respond(c, apierr.Internal(err))
	}
	return c.JSON(history)
}

func (h *DashboardHandler) ActiveSessions(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uuid.UUID)

	sessions, err := h.q.GetMyActiveSessions(c.Context(), userID)
	if err != nil {
		return apierr.Respond(c, apierr.Internal(err))
	}
	return c.JSON(sessions)
}
