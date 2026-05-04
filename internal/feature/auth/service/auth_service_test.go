package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/internal/feature/auth/request"
	"github.com/burhon94/auth-core-service/internal/feature/auth/service"
	"github.com/burhon94/auth-core-service/pkg/crypto"
	"github.com/burhon94/auth-core-service/pkg/jwt"
	"github.com/burhon94/auth-core-service/pkg/validator"
)

type mockUserRepository struct {
	users       map[string]*entity.User
	emailIndex  map[string]*entity.User
	createError error
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:      make(map[string]*entity.User),
		emailIndex: make(map[string]*entity.User),
	}
}

func (m *mockUserRepository) Create(ctx context.Context, params entity.CreateUserParams) (*entity.User, error) {
	if m.createError != nil {
		return nil, m.createError
	}
	user := &entity.User{
		ID:           "user-" + params.Email,
		Email:        params.Email,
		PasswordHash: params.PasswordHash,
		Status:       entity.UserStatusUnverified,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.users[user.ID] = user
	m.emailIndex[params.Email] = user
	return user, nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	if user, ok := m.users[id]; ok {
		return user, nil
	}
	return nil, nil
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	if user, ok := m.emailIndex[email]; ok {
		return user, nil
	}
	return nil, repository.ErrUserNotFound
}

func (m *mockUserRepository) Update(ctx context.Context, params entity.UpdateUserParams) (*entity.User, error) {
	return nil, nil
}

func (m *mockUserRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	if user, ok := m.users[userID]; ok {
		user.PasswordHash = passwordHash
	}
	return nil
}

func (m *mockUserRepository) UpdateEmailVerifiedAt(ctx context.Context, userID string) error {
	if user, ok := m.users[userID]; ok {
		user.Status = entity.UserStatusVerified
	}
	return nil
}

func (m *mockUserRepository) UpdateStatus(ctx context.Context, userID string, status entity.UserStatus) error {
	if user, ok := m.users[userID]; ok {
		user.Status = status
	}
	return nil
}

func (m *mockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	_, exists := m.emailIndex[email]
	return exists, nil
}

type mockRefreshTokenRepository struct {
	tokens map[string]*entity.RefreshToken
}

func newMockRefreshTokenRepository() *mockRefreshTokenRepository {
	return &mockRefreshTokenRepository{
		tokens: make(map[string]*entity.RefreshToken),
	}
}

func (m *mockRefreshTokenRepository) Create(ctx context.Context, params entity.CreateRefreshTokenParams) (*entity.RefreshToken, error) {
	token := &entity.RefreshToken{
		ID:        "rt-" + params.TokenHash[:8],
		UserID:    params.UserID,
		TokenHash: params.TokenHash,
		DeviceID:  params.DeviceID,
		UserAgent: params.UserAgent,
		IPAddress: params.IPAddress,
		ExpiresAt: params.ExpiresAt,
		CreatedAt: time.Now(),
	}
	m.tokens[token.TokenHash] = token
	return token, nil
}

func (m *mockRefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*entity.RefreshToken, error) {
	if token, ok := m.tokens[tokenHash]; ok {
		return token, nil
	}
	return nil, nil
}

func (m *mockRefreshTokenRepository) GetActiveByUserID(ctx context.Context, userID string) ([]entity.RefreshToken, error) {
	var tokens []entity.RefreshToken
	for _, token := range m.tokens {
		if token.UserID == userID && !token.RevokedAt.Valid {
			tokens = append(tokens, *token)
		}
	}
	return tokens, nil
}

func (m *mockRefreshTokenRepository) GetUserSessions(ctx context.Context, userID string) ([]entity.RefreshToken, error) {
	return m.GetActiveByUserID(ctx, userID)
}

func (m *mockRefreshTokenRepository) Revoke(ctx context.Context, id string) error {
	return nil
}

func (m *mockRefreshTokenRepository) RevokeByTokenHash(ctx context.Context, tokenHash string) error {
	delete(m.tokens, tokenHash)
	return nil
}

func (m *mockRefreshTokenRepository) RevokeByDeviceID(ctx context.Context, userID, deviceID string) error {
	return nil
}

func (m *mockRefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID string) (int64, error) {
	var count int64
	for hash, token := range m.tokens {
		if token.UserID == userID {
			delete(m.tokens, hash)
			count++
		}
	}
	return count, nil
}

func (m *mockRefreshTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	return 0, nil
}

type mockEmailTokenRepository struct{}

func (m *mockEmailTokenRepository) Create(ctx context.Context, params entity.CreateEmailTokenParams) (*entity.EmailToken, error) {
	return &entity.EmailToken{ID: "et-1"}, nil
}

func (m *mockEmailTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*entity.EmailToken, error) {
	return nil, nil
}

func (m *mockEmailTokenRepository) GetValidByTokenHash(ctx context.Context, tokenHash string, tokenType entity.EmailTokenType) (*entity.EmailToken, error) {
	return nil, nil
}

func (m *mockEmailTokenRepository) MarkAsUsed(ctx context.Context, id string) error {
	return nil
}

func (m *mockEmailTokenRepository) InvalidatePreviousTokens(ctx context.Context, userID string, tokenType entity.EmailTokenType) error {
	return nil
}

func (m *mockEmailTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	return 0, nil
}

func (m *mockEmailTokenRepository) DeleteByUserID(ctx context.Context, userID string, tokenType entity.EmailTokenType) error {
	return nil
}

type mockRoleRepository struct{}

func (m *mockRoleRepository) GetByID(ctx context.Context, id string) (*entity.Role, error) {
	return nil, nil
}

func (m *mockRoleRepository) GetByName(ctx context.Context, name string) (*entity.Role, error) {
	return &entity.Role{ID: "role-1", Name: name}, nil
}

func (m *mockRoleRepository) GetDefaultRole(ctx context.Context) (*entity.Role, error) {
	return &entity.Role{ID: "role-user", Name: "USER", IsDefault: true}, nil
}

func (m *mockRoleRepository) GetAll(ctx context.Context) ([]entity.Role, error) {
	return nil, nil
}

func (m *mockRoleRepository) GetAllRoles(ctx context.Context) ([]entity.Role, error) {
	return nil, nil
}

func (m *mockRoleRepository) GetUserRoles(ctx context.Context, userID string) ([]entity.Role, error) {
	return []entity.Role{{ID: "role-user", Name: "USER"}}, nil
}

func (m *mockRoleRepository) AssignRoleToUser(ctx context.Context, userID, roleID string, assignedBy *string) error {
	return nil
}

func (m *mockRoleRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	return nil
}

func (m *mockRoleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]entity.Permission, error) {
	return nil, nil
}

func (m *mockRoleRepository) GetUserPermissions(ctx context.Context, userID string) ([]entity.Permission, error) {
	return []entity.Permission{{ID: "perm-1", Name: "read:profile"}}, nil
}

type mockRateLimitRepository struct{}

func (m *mockRateLimitRepository) RecordAttempt(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (*entity.LoginAttempt, error) {
	return &entity.LoginAttempt{AttemptCount: 1}, nil
}

func (m *mockRateLimitRepository) GetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (*entity.LoginAttempt, error) {
	return nil, nil
}

func (m *mockRateLimitRepository) ResetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error {
	return nil
}

func (m *mockRateLimitRepository) IsBlocked(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (bool, *time.Time, error) {
	return false, nil, nil
}

func (m *mockRateLimitRepository) BlockUntil(ctx context.Context, id string, until time.Time) error {
	return nil
}

func (m *mockRateLimitRepository) IncrementAttempt(ctx context.Context, id string) (*entity.LoginAttempt, error) {
	return &entity.LoginAttempt{AttemptCount: 1}, nil
}

func (m *mockRateLimitRepository) CleanupOld(ctx context.Context, before time.Time) (int64, error) {
	return 0, nil
}

func (m *mockRateLimitRepository) CleanupOldAttempts(ctx context.Context, olderThan time.Duration) (int64, error) {
	return 0, nil
}

func newTestAuthService() (service.AuthService, *mockUserRepository, *mockRefreshTokenRepository) {
	userRepo := newMockUserRepository()
	refreshTokenRepo := newMockRefreshTokenRepository()
	emailTokenRepo := &mockEmailTokenRepository{}
	roleRepo := &mockRoleRepository{}
	rateLimitRepo := &mockRateLimitRepository{}

	hasher := crypto.NewArgon2Hasher(nil)
	jwtManager := jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  "test-access-secret-key-minimum-32-chars",
		RefreshSecret: "test-refresh-secret-key-minimum-32-chars",
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
		Issuer:        "test-issuer",
	})
	v := validator.NewValidator(8)

	svc := service.NewAuthService(service.AuthServiceConfig{
		UserRepo:         userRepo,
		RefreshTokenRepo: refreshTokenRepo,
		EmailTokenRepo:   emailTokenRepo,
		RoleRepo:         roleRepo,
		RateLimitRepo:    rateLimitRepo,
		Hasher:           hasher,
		JWTManager:       jwtManager,
		Validator:        v,
		RateLimitSvc:     nil,
	})

	return svc, userRepo, refreshTokenRepo
}

func TestAuthService_Register_Success(t *testing.T) {
	svc, _, _ := newTestAuthService()

	req := &request.RegisterRequest{
		Email:    "test@example.com",
		Password: "Password123",
	}

	result, err := svc.Register(context.Background(), req)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if result == nil {
		t.Fatal("Register() returned nil result")
	}

	if result.AccessToken == "" {
		t.Error("Register() returned empty access token")
	}

	if result.RefreshToken == "" {
		t.Error("Register() returned empty refresh token")
	}

	if result.User == nil {
		t.Fatal("Register() returned nil user")
	}

	if result.User.Email != req.Email {
		t.Errorf("Register() user email = %v, want %v", result.User.Email, req.Email)
	}
}

func TestAuthService_Register_DuplicateEmail(t *testing.T) {
	svc, userRepo, _ := newTestAuthService()

	userRepo.emailIndex["test@example.com"] = &entity.User{
		ID:    "existing-user",
		Email: "test@example.com",
	}

	req := &request.RegisterRequest{
		Email:    "test@example.com",
		Password: "Password123",
	}

	_, err := svc.Register(context.Background(), req)
	if err == nil {
		t.Error("Register() expected error for duplicate email")
	}

	if err != service.ErrUserAlreadyExists {
		t.Errorf("Register() error = %v, want ErrUserAlreadyExists", err)
	}
}

func TestAuthService_Register_InvalidEmail(t *testing.T) {
	svc, _, _ := newTestAuthService()

	req := &request.RegisterRequest{
		Email:    "invalid-email",
		Password: "Password123",
	}

	_, err := svc.Register(context.Background(), req)
	if err == nil {
		t.Error("Register() expected error for invalid email")
	}
}

func TestAuthService_Register_WeakPassword(t *testing.T) {
	svc, _, _ := newTestAuthService()

	req := &request.RegisterRequest{
		Email:    "test@example.com",
		Password: "weak",
	}

	_, err := svc.Register(context.Background(), req)
	if err == nil {
		t.Error("Register() expected error for weak password")
	}
}

func TestAuthService_Login_Success(t *testing.T) {
	svc, userRepo, _ := newTestAuthService()

	hasher := crypto.NewArgon2Hasher(nil)
	passwordHash, _ := hasher.HashPassword("Password123")

	userRepo.users["user-test@example.com"] = &entity.User{
		ID:           "user-test@example.com",
		Email:        "test@example.com",
		PasswordHash: passwordHash,
		Status:       entity.UserStatusVerified,
	}
	userRepo.emailIndex["test@example.com"] = userRepo.users["user-test@example.com"]

	req := &request.LoginRequest{
		Email:    "test@example.com",
		Password: "Password123",
	}

	result, err := svc.Login(context.Background(), req, "127.0.0.1", "Test-Agent")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if result == nil {
		t.Fatal("Login() returned nil result")
	}

	if result.AccessToken == "" {
		t.Error("Login() returned empty access token")
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	svc, userRepo, _ := newTestAuthService()

	hasher := crypto.NewArgon2Hasher(nil)
	passwordHash, _ := hasher.HashPassword("CorrectPassword123")

	userRepo.users["user-test@example.com"] = &entity.User{
		ID:           "user-test@example.com",
		Email:        "test@example.com",
		PasswordHash: passwordHash,
		Status:       entity.UserStatusVerified,
	}
	userRepo.emailIndex["test@example.com"] = userRepo.users["user-test@example.com"]

	req := &request.LoginRequest{
		Email:    "test@example.com",
		Password: "WrongPassword123",
	}

	_, err := svc.Login(context.Background(), req, "127.0.0.1", "Test-Agent")
	if err != service.ErrInvalidCredentials {
		t.Errorf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	svc, _, _ := newTestAuthService()

	req := &request.LoginRequest{
		Email:    "notfound@example.com",
		Password: "Password123",
	}

	_, err := svc.Login(context.Background(), req, "127.0.0.1", "Test-Agent")
	if err != service.ErrInvalidCredentials {
		t.Errorf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestAuthService_Login_SuspendedAccount(t *testing.T) {
	svc, userRepo, _ := newTestAuthService()

	hasher := crypto.NewArgon2Hasher(nil)
	passwordHash, _ := hasher.HashPassword("Password123")

	userRepo.users["user-test@example.com"] = &entity.User{
		ID:           "user-test@example.com",
		Email:        "test@example.com",
		PasswordHash: passwordHash,
		Status:       entity.UserStatusSuspended,
	}
	userRepo.emailIndex["test@example.com"] = userRepo.users["user-test@example.com"]

	req := &request.LoginRequest{
		Email:    "test@example.com",
		Password: "Password123",
	}

	_, err := svc.Login(context.Background(), req, "127.0.0.1", "Test-Agent")
	if err != service.ErrAccountSuspended {
		t.Errorf("Login() error = %v, want ErrAccountSuspended", err)
	}
}

func TestAuthService_Logout(t *testing.T) {
	svc, _, _ := newTestAuthService()

	err := svc.Logout(context.Background(), "some-refresh-token")
	if err != nil {
		t.Errorf("Logout() error = %v", err)
	}

	err = svc.Logout(context.Background(), "")
	if err != nil {
		t.Errorf("Logout() with empty token error = %v", err)
	}
}
