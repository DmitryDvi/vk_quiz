package routes

import (
	"time"

	fws "github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"

	"vkquiz/server/internal/config"
	"vkquiz/server/internal/handlers"
	"vkquiz/server/internal/middleware"
	"vkquiz/server/internal/services"
	"vkquiz/server/internal/ws"
	"vkquiz/shared/db"
	"vkquiz/shared/sqlc"
)

type Deps struct {
	Config *config.Config
	Hub    *ws.Hub
}

func Setup(app *fiber.App, d Deps) {
	q := sqlc.New(db.Pool)

	authSvc := services.NewAuthService(q, d.Config)
	quizSvc := services.NewQuizService(q)
	sessionSvc := services.NewSessionService(q)

	authH := handlers.NewAuthHandler(authSvc, d.Config)
	quizH := handlers.NewQuizHandler(quizSvc)
	questionH := handlers.NewQuestionHandler(quizSvc)
	sessionH := handlers.NewSessionHandler(sessionSvc, quizSvc)
	dashboardH := handlers.NewDashboardHandler(q)
	uploadH := handlers.NewUploadHandler(d.Config)
	wsH := handlers.NewWSHandler(d.Hub, sessionSvc, q)

	app.Use(middleware.Session(d.Config))

	rl := middleware.RateLimiter(middleware.RateLimiterConfig{
		MaxRequests: 120,
		Window:      time.Minute,
	})

	auth := middleware.AuthRequired()
	vkAuth := middleware.VKAuthRequired()

	api := app.Group("/api", rl)

	api.Post("/auth/vk", authH.VKLogin)
	api.Post("/auth/guest", authH.GuestLogin)
	api.Post("/auth/logout", authH.Logout)
	api.Get("/auth/me", authH.Me)

	quizGroup := api.Group("/quizzes", auth, vkAuth)
	quizGroup.Post("/", quizH.Create)
	quizGroup.Get("/", quizH.List)
	quizGroup.Get("/:id", quizH.Get)
	quizGroup.Put("/:id", quizH.Update)
	quizGroup.Delete("/:id", quizH.Delete)

	quizGroup.Post("/:id/questions", questionH.Create)
	quizGroup.Put("/:id/questions/reorder", questionH.Reorder)
	quizGroup.Put("/:quizId/questions/:id", questionH.Update)
	quizGroup.Delete("/:quizId/questions/:id", questionH.Delete)

	quizGroup.Post("/:id/start", sessionH.Start)

	api.Post("/uploads", auth, vkAuth, uploadH.Upload)

	api.Get("/sessions/lookup", sessionH.Lookup)
	api.Post("/sessions/join", auth, sessionH.Join)
	api.Get("/sessions/:id", auth, sessionH.Get)
	api.Get("/sessions/:id/results", sessionH.Results)

	dash := api.Group("/dashboard", auth, vkAuth)
	dash.Get("/my-quizzes", dashboardH.MyQuizzes)
	dash.Get("/history", dashboardH.History)
	dash.Get("/active-sessions", dashboardH.ActiveSessions)

	app.Static("/uploads", d.Config.UploadsDir)

	app.Use("/ws", func(c *fiber.Ctx) error {
		if fws.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws", wsH.Upgrade())
}
