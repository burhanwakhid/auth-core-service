package response

import (
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
)

func NewUserResponse(user *entity.User) *UserResponse {
	resp := &UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Status:    string(user.Status),
		Roles:     user.GetRoleNames(),
		CreatedAt: user.CreatedAt,
	}

	if user.EmailVerifiedAt.Valid {
		resp.EmailVerifiedAt = &user.EmailVerifiedAt.Time
	}

	return resp
}

func NewAuthResponse(accessToken, refreshToken string, expiresIn int64, user *entity.User) *AuthResponse {
	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         NewUserResponse(user),
	}
}

func NewTokenRefreshResponse(accessToken, refreshToken string, expiresIn int64) *TokenRefreshResponse {
	return &TokenRefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}
}

func NewSessionResponse(rt *entity.RefreshToken, currentDeviceID string) *SessionResponse {
	return &SessionResponse{
		ID:         rt.ID,
		DeviceID:   rt.DeviceID,
		DeviceName: rt.DeviceName,
		UserAgent:  rt.UserAgent,
		IPAddress:  rt.IPAddress,
		ExpiresAt:  rt.ExpiresAt,
		CreatedAt:  rt.CreatedAt,
		IsCurrent:  rt.DeviceID == currentDeviceID,
	}
}

func NewSessionListResponse(tokens []entity.RefreshToken, currentDeviceID string) *SessionListResponse {
	sessions := make([]SessionResponse, 0, len(tokens))
	activeCount := 0

	for _, rt := range tokens {
		session := NewSessionResponse(&rt, currentDeviceID)
		sessions = append(sessions, *session)

		if time.Now().Before(rt.ExpiresAt) && !rt.RevokedAt.Valid {
			activeCount++
		}
	}

	return &SessionListResponse{
		Sessions:    sessions,
		TotalCount:  len(sessions),
		ActiveCount: activeCount,
	}
}

func NewMessageResponse(message string) *MessageResponse {
	return &MessageResponse{Message: message}
}
