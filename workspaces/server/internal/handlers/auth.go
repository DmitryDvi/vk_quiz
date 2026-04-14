package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/config"
	"vkquiz/server/internal/services"
)

type AuthHandler struct {
	authSvc *services.AuthService
	cfg     *config.Config
}

func NewAuthHandler(authSvc *services.AuthService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, cfg: cfg}
}

func (h *AuthHandler) VKLogin(c *fiber.Ctx) error {
	var body struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"code_verifier"`
		DeviceID     string `json:"device_id"`
		State        string `json:"state"`
		RedirectURI  string `json:"redirect_uri"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.Code == "" {
		return apierr.Respond(c, apierr.Validation("code is required"))
	}
	if body.CodeVerifier == "" {
		return apierr.Respond(c, apierr.Validation("code_verifier is required"))
	}
	if body.DeviceID == "" {
		return apierr.Respond(c, apierr.Validation("device_id is required"))
	}
	if body.State == "" {
		return apierr.Respond(c, apierr.Validation("state is required"))
	}

	user, sessionID, err := h.authSvc.VKLogin(c.Context(), services.VKLoginParams{
		Code:         body.Code,
		CodeVerifier: body.CodeVerifier,
		DeviceID:     body.DeviceID,
		State:        body.State,
		RedirectURI:  body.RedirectURI,
	})
	if err != nil {
		return apierr.Respond(c, err)
	}

	h.setSessionCookie(c, sessionID)
	return c.JSON(user)
}

func (h *AuthHandler) GuestLogin(c *fiber.Ctx) error {
	var body struct {
		DisplayName string `json:"display_name"`
	}
	if err := c.BodyParser(&body); err != nil {
		return apierr.Respond(c, apierr.BadRequest("invalid request body"))
	}
	if body.DisplayName == "" {
		return apierr.Respond(c, apierr.Validation("display_name is required"))
	}

	user, sessionID, err := h.authSvc.GuestLogin(c.Context(), body.DisplayName)
	if err != nil {
		return apierr.Respond(c, err)
	}

	h.setSessionCookie(c, sessionID)
	return c.JSON(user)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	cookie := c.Cookies(h.cfg.SessionCookieName)
	if cookie == "" {
		return c.SendStatus(fiber.StatusOK)
	}
	sessionID, err := uuid.Parse(cookie)
	if err != nil {
		return c.SendStatus(fiber.StatusOK)
	}
	_ = h.authSvc.Logout(c.Context(), sessionID)
	h.clearSessionCookie(c)
	return c.SendStatus(fiber.StatusOK)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return apierr.Respond(c, apierr.Unauthorized("not authenticated"))
	}

	user, err := h.authSvc.GetUser(c.Context(), userID)
	if err != nil {
		return apierr.Respond(c, err)
	}
	return c.JSON(user)
}

func (h *AuthHandler) setSessionCookie(c *fiber.Ctx, sessionID uuid.UUID) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.SessionCookieName,
		Value:    sessionID.String(),
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		MaxAge:   int(h.cfg.SessionDuration.Seconds()),
		Secure:   h.cfg.CookieSecure,
		HTTPOnly: true,
		SameSite: "Lax",
	})
}

func (h *AuthHandler) clearSessionCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.SessionCookieName,
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.CookieDomain,
		MaxAge:   -1,
		Secure:   h.cfg.CookieSecure,
		HTTPOnly: true,
		SameSite: "Lax",
	})
}
