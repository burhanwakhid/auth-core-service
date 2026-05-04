package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/internal/feature/auth/response"
)

var (
	ErrSessionNotFound            = errors.New("session not found")
	ErrCannotRevokeCurrentSession = errors.New("cannot revoke current session from this endpoint")
)

type SessionService interface {
	GetActiveSessions(ctx context.Context, userID, currentDeviceID string) (*response.SessionListResponse, error)
	RevokeSession(ctx context.Context, userID, sessionID, currentDeviceID string) error
	RevokeAllSessions(ctx context.Context, userID, exceptDeviceID string) (int64, error)
	RevokeAllSessionsIncludingCurrent(ctx context.Context, userID string) (int64, error)
}

type sessionService struct {
	refreshTokenRepo repository.RefreshTokenRepository
}

func NewSessionService(refreshTokenRepo repository.RefreshTokenRepository) SessionService {
	return &sessionService{
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (s *sessionService) GetActiveSessions(ctx context.Context, userID, currentDeviceID string) (*response.SessionListResponse, error) {
	tokens, err := s.refreshTokenRepo.GetUserSessions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get sessions: %w", err)
	}

	return response.NewSessionListResponse(tokens, currentDeviceID), nil
}

func (s *sessionService) RevokeSession(ctx context.Context, userID, sessionID, currentDeviceID string) error {
	tokens, err := s.refreshTokenRepo.GetActiveByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get sessions: %w", err)
	}

	var targetToken *struct {
		ID       string
		DeviceID string
	}

	for _, token := range tokens {
		if token.ID == sessionID {
			targetToken = &struct {
				ID       string
				DeviceID string
			}{
				ID:       token.ID,
				DeviceID: token.DeviceID,
			}
			break
		}
	}

	if targetToken == nil {
		return ErrSessionNotFound
	}

	if err := s.refreshTokenRepo.Revoke(ctx, sessionID); err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			return ErrSessionNotFound
		}
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	return nil
}

func (s *sessionService) RevokeAllSessions(ctx context.Context, userID, exceptDeviceID string) (int64, error) {
	tokens, err := s.refreshTokenRepo.GetActiveByUserID(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to get sessions: %w", err)
	}

	var revokedCount int64
	for _, token := range tokens {
		if token.DeviceID == exceptDeviceID {
			continue
		}

		if err := s.refreshTokenRepo.Revoke(ctx, token.ID); err != nil {
			continue
		}
		revokedCount++
	}

	return revokedCount, nil
}

func (s *sessionService) RevokeAllSessionsIncludingCurrent(ctx context.Context, userID string) (int64, error) {
	return s.refreshTokenRepo.RevokeAllByUserID(ctx, userID)
}

var _ SessionService = (*sessionService)(nil)
