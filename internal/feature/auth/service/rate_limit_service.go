package service

import (
	"context"
	"fmt"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
)

type RateLimitService interface {
	CheckRateLimit(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error
	RecordFailedAttempt(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error
	ResetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error
	IsBlocked(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (bool, *time.Time, error)
}

type rateLimitService struct {
	repo            repository.RateLimitRepository
	maxAttempts     int
	lockoutDuration time.Duration
	windowDuration  time.Duration
}

type RateLimitServiceConfig struct {
	Repo            repository.RateLimitRepository
	MaxAttempts     int
	LockoutDuration time.Duration
	WindowDuration  time.Duration
}

func NewRateLimitService(cfg RateLimitServiceConfig) RateLimitService {
	if cfg.MaxAttempts == 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.LockoutDuration == 0 {
		cfg.LockoutDuration = 15 * time.Minute
	}
	if cfg.WindowDuration == 0 {
		cfg.WindowDuration = 15 * time.Minute
	}

	return &rateLimitService{
		repo:            cfg.Repo,
		maxAttempts:     cfg.MaxAttempts,
		lockoutDuration: cfg.LockoutDuration,
		windowDuration:  cfg.WindowDuration,
	}
}

func (s *rateLimitService) CheckRateLimit(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error {
	blocked, blockedUntil, err := s.IsBlocked(ctx, identifier, identifierType)
	if err != nil {
		return fmt.Errorf("failed to check rate limit: %w", err)
	}

	if blocked {
		return fmt.Errorf("%w: blocked until %s", ErrRateLimitExceeded, blockedUntil.Format(time.RFC3339))
	}

	return nil
}

func (s *rateLimitService) RecordFailedAttempt(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error {
	attempt, err := s.repo.GetAttempts(ctx, identifier, identifierType)
	if err != nil {
		return fmt.Errorf("failed to get attempts: %w", err)
	}

	if attempt != nil && attempt.ShouldResetAttempts(s.windowDuration) {
		_ = s.repo.ResetAttempts(ctx, identifier, identifierType)
	}

	attempt, err = s.repo.RecordAttempt(ctx, identifier, identifierType)
	if err != nil {
		return fmt.Errorf("failed to record attempt: %w", err)
	}

	if attempt.AttemptCount >= s.maxAttempts {
		backoffDuration := entity.CalculateBackoffDuration(
			attempt.AttemptCount-s.maxAttempts+1,
			s.lockoutDuration,
			24*time.Hour,
		)

		blockedUntil := time.Now().Add(backoffDuration)
		if err := s.repo.BlockUntil(ctx, attempt.ID, blockedUntil); err != nil {
			return fmt.Errorf("failed to block: %w", err)
		}
	}

	return nil
}

func (s *rateLimitService) ResetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error {
	return s.repo.ResetAttempts(ctx, identifier, identifierType)
}

func (s *rateLimitService) IsBlocked(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (bool, *time.Time, error) {
	return s.repo.IsBlocked(ctx, identifier, identifierType)
}

var _ RateLimitService = (*rateLimitService)(nil)
