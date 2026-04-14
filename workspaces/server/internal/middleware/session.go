package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/config"
	"vkquiz/shared/db"
	"vkquiz/shared/sqlc"
)

func Session(cfg *config.Config) fiber.Handler {
	q := sqlc.New(db.Pool)

	return func(c *fiber.Ctx) error {
		cookie := c.Cookies(cfg.SessionCookieName)
		if cookie == "" {
			return c.Next()
		}

		sessionID, err := uuid.Parse(cookie)
		if err != nil {
			return c.Next()
		}

		session, err := q.GetSessionWithUser(c.Context(), sessionID)
		if err != nil {
			return c.Next()
		}

		c.Locals("userID", session.UserID)
		c.Locals("user", session)
		return c.Next()
	}
}
