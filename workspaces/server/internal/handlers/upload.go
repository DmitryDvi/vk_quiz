package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/config"
)

type UploadHandler struct {
	cfg *config.Config
}

func NewUploadHandler(cfg *config.Config) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

var allowedImageTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

func (h *UploadHandler) Upload(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return apierr.Respond(c, apierr.BadRequest("file is required"))
	}

	if file.Size > h.cfg.MaxUploadSize {
		return apierr.Respond(c, apierr.BadRequest(
			fmt.Sprintf("file size exceeds maximum of %d bytes", h.cfg.MaxUploadSize),
		))
	}

	contentType := file.Header.Get("Content-Type")
	if !allowedImageTypes[contentType] {
		return apierr.Respond(c, apierr.BadRequest("only image files are allowed (jpeg, png, gif, webp)"))
	}

	ext := filepath.Ext(file.Filename)
	if ext == "" {
		switch contentType {
		case "image/jpeg":
			ext = ".jpg"
		case "image/png":
			ext = ".png"
		case "image/gif":
			ext = ".gif"
		case "image/webp":
			ext = ".webp"
		}
	}
	ext = strings.ToLower(ext)

	if err := os.MkdirAll(h.cfg.UploadsDir, 0755); err != nil {
		return apierr.Respond(c, apierr.Internal(fmt.Errorf("create uploads dir: %w", err)))
	}

	filename := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), uuid.New().String(), ext)
	savePath := filepath.Join(h.cfg.UploadsDir, filename)

	if err := c.SaveFile(file, savePath); err != nil {
		return apierr.Respond(c, apierr.Internal(fmt.Errorf("save file: %w", err)))
	}

	return c.JSON(fiber.Map{
		"url": "/uploads/" + filename,
	})
}
