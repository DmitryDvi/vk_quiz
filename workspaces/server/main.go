package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"vkquiz/server/internal/apierr"
	"vkquiz/server/internal/config"
	"vkquiz/server/internal/routes"
	"vkquiz/server/internal/ws"
	"vkquiz/shared/db"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	if err := db.Connect(ctx, db.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		Database: cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	}); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	hub := ws.NewHub()

	app := fiber.New(fiber.Config{
		AppName:               "VK Quiz API",
		DisableStartupMessage: cfg.IsProduction(),
		ErrorHandler:          errorHandler,
		BodyLimit:             10 * 1024 * 1024,
		ProxyHeader:           "X-Real-IP",
	})

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${method} ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.FrontendURL,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept",
		AllowCredentials: true,
		MaxAge:           86400,
	}))

	routes.Setup(app, routes.Deps{
		Config: cfg,
		Hub:    hub,
	})

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(shutCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func errorHandler(c *fiber.Ctx, err error) error {
	if e, ok := err.(*apierr.Error); ok {
		if e.Internal != nil {
			log.Printf("ERROR [%s %s]: %v", c.Method(), c.Path(), e.Internal)
		}
		return apierr.Respond(c, e)
	}
	if e, ok := err.(*fiber.Error); ok {
		return c.Status(e.Code).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    "http_error",
				"message": e.Message,
			},
		})
	}
	log.Printf("ERROR [%s %s]: %v", c.Method(), c.Path(), err)
	return apierr.Respond(c, apierr.Internal(err))
}
