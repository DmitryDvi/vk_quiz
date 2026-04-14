package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/shared/sqlc"
)

func AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok || userID == uuid.Nil {
			return apierr.Respond(c, apierr.Unauthorized("authentication required"))
		}
		return c.Next()
	}
}

func VKAuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("userID").(uuid.UUID)
		if !ok || userID == uuid.Nil {
			return apierr.Respond(c, apierr.Unauthorized("authentication required"))
		}

		session, ok := c.Locals("user").(sqlc.GetSessionWithUserRow)
		if !ok || session.IsGuest {
			return apierr.Respond(c, apierr.Forbidden("VK authentication required"))
		}
		return c.Next()
	}
}
