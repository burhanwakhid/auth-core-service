package jwt_test

import (
	"testing"
	"time"

	"github.com/burhon94/auth-core-service/pkg/jwt"
)

func newTestJWTManager() *jwt.JWTManager {
	return jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  "test-access-secret-key-minimum-32-chars",
		RefreshSecret: "test-refresh-secret-key-minimum-32-chars",
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
		Issuer:        "test-issuer",
	})
}

func TestJWTManager_GenerateAccessToken(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID:      "user-123",
		Email:       "test@example.com",
		Roles:       []string{"USER"},
		Permissions: []string{"read:profile"},
		DeviceID:    "device-456",
	}

	token, claims, err := manager.GenerateAccessToken(params)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateAccessToken() returned empty token")
	}

	if claims == nil {
		t.Fatal("GenerateAccessToken() returned nil claims")
	}

	if claims.UserID != params.UserID {
		t.Errorf("Claims.UserID = %v, want %v", claims.UserID, params.UserID)
	}

	if claims.Email != params.Email {
		t.Errorf("Claims.Email = %v, want %v", claims.Email, params.Email)
	}

	if claims.TokenType != string(jwt.AccessToken) {
		t.Errorf("Claims.TokenType = %v, want %v", claims.TokenType, jwt.AccessToken)
	}

	if claims.DeviceID != params.DeviceID {
		t.Errorf("Claims.DeviceID = %v, want %v", claims.DeviceID, params.DeviceID)
	}
}

func TestJWTManager_GenerateRefreshToken(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID:   "user-123",
		Email:    "test@example.com",
		Roles:    []string{"USER"},
		DeviceID: "device-456",
	}

	token, claims, err := manager.GenerateRefreshToken(params)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	if token == "" {
		t.Error("GenerateRefreshToken() returned empty token")
	}

	if claims.TokenType != string(jwt.RefreshToken) {
		t.Errorf("Claims.TokenType = %v, want %v", claims.TokenType, jwt.RefreshToken)
	}
}

func TestJWTManager_ValidateAccessToken(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID:      "user-123",
		Email:       "test@example.com",
		Roles:       []string{"USER", "ADMIN"},
		Permissions: []string{"read:profile", "write:profile"},
		DeviceID:    "device-456",
	}

	token, _, err := manager.GenerateAccessToken(params)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	claims, err := manager.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("ValidateAccessToken() error = %v", err)
	}

	if claims.UserID != params.UserID {
		t.Errorf("Claims.UserID = %v, want %v", claims.UserID, params.UserID)
	}

	if len(claims.Roles) != len(params.Roles) {
		t.Errorf("Claims.Roles length = %d, want %d", len(claims.Roles), len(params.Roles))
	}

	if len(claims.Permissions) != len(params.Permissions) {
		t.Errorf("Claims.Permissions length = %d, want %d", len(claims.Permissions), len(params.Permissions))
	}
}

func TestJWTManager_ValidateRefreshToken(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID:   "user-123",
		Email:    "test@example.com",
		Roles:    []string{"USER"},
		DeviceID: "device-456",
	}

	token, _, err := manager.GenerateRefreshToken(params)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	claims, err := manager.ValidateRefreshToken(token)
	if err != nil {
		t.Fatalf("ValidateRefreshToken() error = %v", err)
	}

	if claims.UserID != params.UserID {
		t.Errorf("Claims.UserID = %v, want %v", claims.UserID, params.UserID)
	}
}

func TestJWTManager_ValidateAccessToken_InvalidToken(t *testing.T) {
	manager := newTestJWTManager()

	tests := []struct {
		name    string
		token   string
		wantErr error
	}{
		{"empty token", "", jwt.ErrInvalidToken},
		{"malformed token", "not.a.valid.token", jwt.ErrInvalidToken},
		{"random string", "randomstring", jwt.ErrInvalidToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := manager.ValidateAccessToken(tt.token)
			if err == nil {
				t.Error("ValidateAccessToken() expected error, got nil")
			}
		})
	}
}

func TestJWTManager_ValidateAccessToken_WrongTokenType(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID: "user-123",
		Email:  "test@example.com",
		Roles:  []string{"USER"},
	}

	refreshToken, _, _ := manager.GenerateRefreshToken(params)

	_, err := manager.ValidateAccessToken(refreshToken)
	if err != jwt.ErrInvalidToken {
		t.Errorf("ValidateAccessToken() with refresh token should return ErrInvalidToken, got %v", err)
	}
}

func TestJWTManager_ValidateRefreshToken_WrongTokenType(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID: "user-123",
		Email:  "test@example.com",
		Roles:  []string{"USER"},
	}

	accessToken, _, _ := manager.GenerateAccessToken(params)

	_, err := manager.ValidateRefreshToken(accessToken)
	if err != jwt.ErrInvalidToken {
		t.Errorf("ValidateRefreshToken() with access token should return ErrInvalidToken, got %v", err)
	}
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	manager := jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  "test-access-secret-key-minimum-32-chars",
		RefreshSecret: "test-refresh-secret-key-minimum-32-chars",
		AccessTTL:     -1 * time.Hour,
		RefreshTTL:    7 * 24 * time.Hour,
		Issuer:        "test-issuer",
	})

	params := jwt.GenerateTokenParams{
		UserID: "user-123",
		Email:  "test@example.com",
		Roles:  []string{"USER"},
	}

	token, _, _ := manager.GenerateAccessToken(params)

	_, err := manager.ValidateAccessToken(token)
	if err != jwt.ErrExpiredToken {
		t.Errorf("ValidateAccessToken() expired token should return ErrExpiredToken, got %v", err)
	}
}

func TestJWTManager_WrongSecret(t *testing.T) {
	manager1 := jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  "secret-key-one-minimum-32-characters",
		RefreshSecret: "refresh-secret-one-minimum-32-chars",
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
		Issuer:        "test-issuer",
	})

	manager2 := jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  "secret-key-two-minimum-32-characters",
		RefreshSecret: "refresh-secret-two-minimum-32-chars",
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
		Issuer:        "test-issuer",
	})

	params := jwt.GenerateTokenParams{
		UserID: "user-123",
		Email:  "test@example.com",
		Roles:  []string{"USER"},
	}

	token, _, _ := manager1.GenerateAccessToken(params)

	_, err := manager2.ValidateAccessToken(token)
	if err != jwt.ErrInvalidToken {
		t.Errorf("ValidateAccessToken() with wrong secret should return ErrInvalidToken, got %v", err)
	}
}

func TestJWTManager_GetTTL(t *testing.T) {
	accessTTL := 15 * time.Minute
	refreshTTL := 7 * 24 * time.Hour

	manager := jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  "test-access-secret-key-minimum-32-chars",
		RefreshSecret: "test-refresh-secret-key-minimum-32-chars",
		AccessTTL:     accessTTL,
		RefreshTTL:    refreshTTL,
		Issuer:        "test-issuer",
	})

	if manager.GetAccessTTL() != accessTTL {
		t.Errorf("GetAccessTTL() = %v, want %v", manager.GetAccessTTL(), accessTTL)
	}

	if manager.GetRefreshTTL() != refreshTTL {
		t.Errorf("GetRefreshTTL() = %v, want %v", manager.GetRefreshTTL(), refreshTTL)
	}
}

func TestJWTManager_ParseUnverified(t *testing.T) {
	manager := newTestJWTManager()

	params := jwt.GenerateTokenParams{
		UserID: "user-123",
		Email:  "test@example.com",
		Roles:  []string{"USER"},
	}

	token, _, _ := manager.GenerateAccessToken(params)

	claims, err := manager.ParseUnverified(token)
	if err != nil {
		t.Fatalf("ParseUnverified() error = %v", err)
	}

	if claims.UserID != params.UserID {
		t.Errorf("Claims.UserID = %v, want %v", claims.UserID, params.UserID)
	}
}

func BenchmarkJWTManager_GenerateAccessToken(b *testing.B) {
	manager := newTestJWTManager()
	params := jwt.GenerateTokenParams{
		UserID:      "user-123",
		Email:       "test@example.com",
		Roles:       []string{"USER"},
		Permissions: []string{"read:profile"},
		DeviceID:    "device-456",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = manager.GenerateAccessToken(params)
	}
}

func BenchmarkJWTManager_ValidateAccessToken(b *testing.B) {
	manager := newTestJWTManager()
	params := jwt.GenerateTokenParams{
		UserID:      "user-123",
		Email:       "test@example.com",
		Roles:       []string{"USER"},
		Permissions: []string{"read:profile"},
		DeviceID:    "device-456",
	}
	token, _, _ := manager.GenerateAccessToken(params)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = manager.ValidateAccessToken(token)
	}
}
