package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/internal/feature/auth/request"
	"github.com/burhon94/auth-core-service/pkg/crypto"
	"github.com/burhon94/auth-core-service/pkg/validator"
)

var (
	ErrInvalidResetToken = errors.New("invalid or expired reset token")
	ErrSamePassword      = errors.New("new password cannot be same as current password")
)

type PasswordResetService interface {
	ForgotPassword(ctx context.Context, req *request.ForgotPasswordRequest) (string, error)
	ResetPassword(ctx context.Context, req *request.ResetPasswordRequest) error
	ChangePassword(ctx context.Context, userID string, req *request.ChangePasswordRequest) error
}

type passwordResetService struct {
	userRepo         repository.UserRepository
	emailTokenRepo   repository.EmailTokenRepository
	refreshTokenRepo repository.RefreshTokenRepository
	hasher           *crypto.Argon2Hasher
	validator        *validator.Validator
	tokenExpiry      time.Duration
}

type PasswordResetServiceConfig struct {
	UserRepo         repository.UserRepository
	EmailTokenRepo   repository.EmailTokenRepository
	RefreshTokenRepo repository.RefreshTokenRepository
	Hasher           *crypto.Argon2Hasher
	Validator        *validator.Validator
	TokenExpiry      time.Duration
}

func NewPasswordResetService(cfg PasswordResetServiceConfig) PasswordResetService {
	if cfg.TokenExpiry == 0 {
		cfg.TokenExpiry = 15 * time.Minute
	}
	return &passwordResetService{
		userRepo:         cfg.UserRepo,
		emailTokenRepo:   cfg.EmailTokenRepo,
		refreshTokenRepo: cfg.RefreshTokenRepo,
		hasher:           cfg.Hasher,
		validator:        cfg.Validator,
		tokenExpiry:      cfg.TokenExpiry,
	}
}

func (s *passwordResetService) ForgotPassword(ctx context.Context, req *request.ForgotPasswordRequest) (string, error) {
	if err := s.validator.ValidateEmail(req.Email); err != nil {
		return "", nil
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("failed to get user: %w", err)
	}

	if !user.IsActive() {
		return "", nil
	}

	_ = s.emailTokenRepo.InvalidatePreviousTokens(ctx, user.ID, entity.EmailTokenTypeReset)

	rawToken, tokenHash, err := crypto.GenerateResetToken()
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	_, err = s.emailTokenRepo.Create(ctx, entity.CreateEmailTokenParams{
		UserID:    user.ID,
		TokenHash: tokenHash,
		Type:      entity.EmailTokenTypeReset,
		ExpiresAt: time.Now().Add(s.tokenExpiry),
	})
	if err != nil {
		return "", fmt.Errorf("failed to store token: %w", err)
	}

	return rawToken, nil
}

func (s *passwordResetService) ResetPassword(ctx context.Context, req *request.ResetPasswordRequest) error {
	if errs := s.validator.ValidateResetPasswordInput(validator.ResetPasswordInput{
		Token:       req.Token,
		NewPassword: req.NewPassword,
	}); errs.HasErrors() {
		return fmt.Errorf("validation error: %s", errs.Error())
	}

	tokenHash := crypto.HashToken(req.Token)

	emailToken, err := s.emailTokenRepo.GetValidByTokenHash(ctx, tokenHash, entity.EmailTokenTypeReset)
	if err != nil {
		if errors.Is(err, repository.ErrEmailTokenNotFound) ||
			errors.Is(err, repository.ErrEmailTokenUsed) ||
			errors.Is(err, repository.ErrEmailTokenExpired) {
			return ErrInvalidResetToken
		}
		return fmt.Errorf("failed to get token: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, emailToken.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	match, _ := s.hasher.VerifyPassword(req.NewPassword, user.PasswordHash)
	if match {
		return ErrSamePassword
	}

	passwordHash, err := s.hasher.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.emailTokenRepo.MarkAsUsed(ctx, emailToken.ID); err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	if err := s.userRepo.UpdatePassword(ctx, emailToken.UserID, passwordHash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	_, _ = s.refreshTokenRepo.RevokeAllByUserID(ctx, emailToken.UserID)

	return nil
}

func (s *passwordResetService) ChangePassword(ctx context.Context, userID string, req *request.ChangePasswordRequest) error {
	if err := s.validator.ValidatePassword(req.NewPassword); err != nil {
		return fmt.Errorf("validation error: %s", err.Error())
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	match, err := s.hasher.VerifyPassword(req.CurrentPassword, user.PasswordHash)
	if err != nil || !match {
		return ErrInvalidCredentials
	}

	match, _ = s.hasher.VerifyPassword(req.NewPassword, user.PasswordHash)
	if match {
		return ErrSamePassword
	}

	passwordHash, err := s.hasher.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.userRepo.UpdatePassword(ctx, userID, passwordHash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

var _ PasswordResetService = (*passwordResetService)(nil)
