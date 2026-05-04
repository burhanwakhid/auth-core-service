package handler

import (
	"errors"
	"strings"

	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/internal/feature/auth/request"
	"github.com/burhon94/auth-core-service/internal/feature/auth/service"
	"github.com/burhon94/auth-core-service/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	authService              service.AuthService
	passwordResetService     service.PasswordResetService
	emailVerificationService service.EmailVerificationService
}

type UserHandlerConfig struct {
	AuthService              service.AuthService
	PasswordResetService     service.PasswordResetService
	EmailVerificationService service.EmailVerificationService
}

func NewUserHandler(cfg UserHandlerConfig) *UserHandler {
	return &UserHandler{
		authService:              cfg.AuthService,
		passwordResetService:     cfg.PasswordResetService,
		emailVerificationService: cfg.EmailVerificationService,
	}
}

func (h *UserHandler) GetCurrentUser(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	result, err := h.authService.GetCurrentUser(c.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return response.NotFound(c, "User not found")
		}
		return response.InternalError(c)
	}

	return response.Success(c, result)
}

func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req request.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.CurrentPassword == "" {
		return response.BadRequest(c, "Current password is required")
	}

	if req.NewPassword == "" {
		return response.BadRequest(c, "New password is required")
	}

	err := h.passwordResetService.ChangePassword(c.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return response.BadRequest(c, "Current password is incorrect")
		}
		if errors.Is(err, service.ErrSamePassword) {
			return response.BadRequest(c, "New password cannot be the same as current password")
		}
		if strings.Contains(err.Error(), "validation error") {
			return response.BadRequest(c, strings.TrimPrefix(err.Error(), "validation error: "))
		}
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Password changed successfully", nil)
}

func (h *UserHandler) ResendVerificationEmail(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	_, err := h.emailVerificationService.ResendVerificationEmail(c.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyVerified) {
			return response.Conflict(c, "Email is already verified")
		}
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Verification email sent successfully", nil)
}
