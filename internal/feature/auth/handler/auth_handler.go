package handler

import (
	"errors"
	"strings"

	"github.com/burhon94/auth-core-service/internal/feature/auth/request"
	"github.com/burhon94/auth-core-service/internal/feature/auth/service"
	"github.com/burhon94/auth-core-service/pkg/response"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService              service.AuthService
	emailVerificationService service.EmailVerificationService
	passwordResetService     service.PasswordResetService
}

type AuthHandlerConfig struct {
	AuthService              service.AuthService
	EmailVerificationService service.EmailVerificationService
	PasswordResetService     service.PasswordResetService
}

func NewAuthHandler(cfg AuthHandlerConfig) *AuthHandler {
	return &AuthHandler{
		authService:              cfg.AuthService,
		emailVerificationService: cfg.EmailVerificationService,
		passwordResetService:     cfg.PasswordResetService,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req request.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	result, err := h.authService.Register(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			return response.Conflict(c, "User with this email already exists")
		}
		if strings.Contains(err.Error(), "validation error") {
			return response.BadRequest(c, strings.TrimPrefix(err.Error(), "validation error: "))
		}
		return response.InternalError(c)
	}

	return response.CreatedWithMessage(c, "Registration successful", result)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req request.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	ipAddress := c.IP()
	userAgent := c.Get("User-Agent")

	result, err := h.authService.Login(c.Context(), &req, ipAddress, userAgent)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return response.Unauthorized(c, "Invalid email or password")
		}
		if errors.Is(err, service.ErrEmailNotVerified) {
			return response.ErrorWithCode(c, fiber.StatusForbidden, "Please verify your email before logging in", "EMAIL_NOT_VERIFIED")
		}
		if errors.Is(err, service.ErrAccountSuspended) {
			return response.ErrorWithCode(c, fiber.StatusForbidden, "Your account has been suspended", "ACCOUNT_SUSPENDED")
		}
		if errors.Is(err, service.ErrAccountDeleted) {
			return response.ErrorWithCode(c, fiber.StatusForbidden, "Account not found", "ACCOUNT_DELETED")
		}
		if errors.Is(err, service.ErrRateLimitExceeded) {
			return response.TooManyRequests(c, "Too many failed login attempts. Please try again later.")
		}
		if strings.Contains(err.Error(), "validation error") {
			return response.BadRequest(c, strings.TrimPrefix(err.Error(), "validation error: "))
		}
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Login successful", result)
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req request.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.RefreshToken == "" {
		authHeader := c.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			req.RefreshToken = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	if req.RefreshToken == "" {
		return response.BadRequest(c, "Refresh token is required")
	}

	result, err := h.authService.RefreshToken(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			return response.Unauthorized(c, "Invalid refresh token")
		}
		if errors.Is(err, service.ErrRefreshTokenExpired) {
			return response.Unauthorized(c, "Refresh token has expired")
		}
		if errors.Is(err, service.ErrRefreshTokenRevoked) {
			return response.Unauthorized(c, "Refresh token has been revoked")
		}
		if errors.Is(err, service.ErrAccountSuspended) {
			return response.ErrorWithCode(c, fiber.StatusForbidden, "Your account has been suspended", "ACCOUNT_SUSPENDED")
		}
		return response.InternalError(c)
	}

	return response.Success(c, result)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req request.LogoutRequest
	_ = c.BodyParser(&req)

	refreshToken := req.RefreshToken
	if refreshToken == "" {
		authHeader := c.Get("X-Refresh-Token")
		if authHeader != "" {
			refreshToken = authHeader
		}
	}

	if err := h.authService.Logout(c.Context(), refreshToken); err != nil {
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Logged out successfully", nil)
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	var req request.VerifyEmailRequest

	token := c.Query("token")
	if token != "" {
		req.Token = token
	} else {
		if err := c.BodyParser(&req); err != nil {
			return response.BadRequest(c, "Invalid request body")
		}
	}

	if req.Token == "" {
		return response.BadRequest(c, "Verification token is required")
	}

	err := h.emailVerificationService.VerifyEmail(c.Context(), req.Token)
	if err != nil {
		if errors.Is(err, service.ErrInvalidVerificationToken) {
			return response.BadRequest(c, "Invalid or expired verification token")
		}
		if errors.Is(err, service.ErrEmailAlreadyVerified) {
			return response.Conflict(c, "Email is already verified")
		}
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Email verified successfully", nil)
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var req request.ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Email == "" {
		return response.BadRequest(c, "Email is required")
	}

	_, _ = h.passwordResetService.ForgotPassword(c.Context(), &req)

	return response.SuccessWithMessage(c, "If an account with that email exists, a password reset link will be sent", nil)
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req request.ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "Invalid request body")
	}

	if req.Token == "" {
		return response.BadRequest(c, "Reset token is required")
	}

	err := h.passwordResetService.ResetPassword(c.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidResetToken) {
			return response.BadRequest(c, "Invalid or expired reset token")
		}
		if errors.Is(err, service.ErrSamePassword) {
			return response.BadRequest(c, "New password cannot be the same as current password")
		}
		if strings.Contains(err.Error(), "validation error") {
			return response.BadRequest(c, strings.TrimPrefix(err.Error(), "validation error: "))
		}
		return response.InternalError(c)
	}

	return response.SuccessWithMessage(c, "Password reset successful", nil)
}
