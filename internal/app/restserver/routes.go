package restserver

import (
	"github.com/burhon94/auth-core-service/internal/di"
	"github.com/burhon94/auth-core-service/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, container *di.Container) {
	api := app.Group("/api/v1")

	registerAuthRoutes(api, container)
	registerUserRoutes(api, container)
	registerSessionRoutes(api, container)
}

func registerAuthRoutes(api fiber.Router, container *di.Container) {
	auth := api.Group("/auth")

	auth.Post("/register", middleware.RegisterRateLimit(), container.AuthHandler.Register)
	auth.Post("/login", middleware.LoginRateLimit(), container.AuthHandler.Login)
	auth.Post("/refresh", container.AuthHandler.RefreshToken)
	auth.Post("/logout", container.AuthHandler.Logout)

	auth.Post("/verify-email", container.AuthHandler.VerifyEmail)
	auth.Get("/verify-email", container.AuthHandler.VerifyEmail)

	auth.Post("/forgot-password", middleware.PasswordResetRateLimit(), container.AuthHandler.ForgotPassword)
	auth.Post("/reset-password", container.AuthHandler.ResetPassword)
}

func registerUserRoutes(api fiber.Router, container *di.Container) {
	user := api.Group("/user")

	user.Use(container.AuthMiddleware.Authenticate())

	user.Get("/me", container.UserHandler.GetCurrentUser)
	user.Post("/change-password", container.UserHandler.ChangePassword)
	user.Post("/resend-verification", container.UserHandler.ResendVerificationEmail)
}

func registerSessionRoutes(api fiber.Router, container *di.Container) {
	sessions := api.Group("/sessions")

	sessions.Use(container.AuthMiddleware.Authenticate())

	sessions.Get("/", container.SessionHandler.GetActiveSessions)
	sessions.Delete("/:id", container.SessionHandler.RevokeSession)
	sessions.Delete("/", container.SessionHandler.RevokeAllSessions)
}
