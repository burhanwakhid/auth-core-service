package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/pkg/crypto"
)

var (
	ErrInvalidVerificationToken = errors.New("invalid or expired verification token")
	ErrEmailAlreadyVerified     = errors.New("email is already verified")
)

type EmailVerificationService interface {
	GenerateVerificationToken(ctx context.Context, userID string) (string, error)
	VerifyEmail(ctx context.Context, token string) error
	ResendVerificationEmail(ctx context.Context, userID string) (string, error)
}

type emailVerificationService struct {
	userRepo       repository.UserRepository
	emailTokenRepo repository.EmailTokenRepository
	tokenExpiry    time.Duration
}

type EmailVerificationServiceConfig struct {
	UserRepo       repository.UserRepository
	EmailTokenRepo repository.EmailTokenRepository
	TokenExpiry    time.Duration
}

func NewEmailVerificationService(cfg EmailVerificationServiceConfig) EmailVerificationService {
	if cfg.TokenExpiry == 0 {
		cfg.TokenExpiry = 30 * time.Minute
	}
	return &emailVerificationService{
		userRepo:       cfg.UserRepo,
		emailTokenRepo: cfg.EmailTokenRepo,
		tokenExpiry:    cfg.TokenExpiry,
	}
}

func (s *emailVerificationService) GenerateVerificationToken(ctx context.Context, userID string) (string, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get user: %w", err)
	}

	if user.Status == entity.UserStatusVerified {
		return "", ErrEmailAlreadyVerified
	}

	_ = s.emailTokenRepo.InvalidatePreviousTokens(ctx, userID, entity.EmailTokenTypeVerify)

	rawToken, tokenHash, err := crypto.GenerateEmailToken()
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	_, err = s.emailTokenRepo.Create(ctx, entity.CreateEmailTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		Type:      entity.EmailTokenTypeVerify,
		ExpiresAt: time.Now().Add(s.tokenExpiry),
	})
	if err != nil {
		return "", fmt.Errorf("failed to store token: %w", err)
	}

	return rawToken, nil
}

func (s *emailVerificationService) VerifyEmail(ctx context.Context, token string) error {
	tokenHash := crypto.HashToken(token)

	emailToken, err := s.emailTokenRepo.GetValidByTokenHash(ctx, tokenHash, entity.EmailTokenTypeVerify)
	if err != nil {
		if errors.Is(err, repository.ErrEmailTokenNotFound) ||
			errors.Is(err, repository.ErrEmailTokenUsed) ||
			errors.Is(err, repository.ErrEmailTokenExpired) {
			return ErrInvalidVerificationToken
		}
		return fmt.Errorf("failed to get token: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, emailToken.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user.Status == entity.UserStatusVerified {
		_ = s.emailTokenRepo.MarkAsUsed(ctx, emailToken.ID)
		return ErrEmailAlreadyVerified
	}

	if err := s.emailTokenRepo.MarkAsUsed(ctx, emailToken.ID); err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	if err := s.userRepo.UpdateEmailVerifiedAt(ctx, emailToken.UserID); err != nil {
		return fmt.Errorf("failed to verify email: %w", err)
	}

	return nil
}

func (s *emailVerificationService) ResendVerificationEmail(ctx context.Context, userID string) (string, error) {
	return s.GenerateVerificationToken(ctx, userID)
}

var _ EmailVerificationService = (*emailVerificationService)(nil)
