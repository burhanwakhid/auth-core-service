package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/internal/feature/auth/request"
	"github.com/burhon94/auth-core-service/internal/feature/auth/response"
	"github.com/burhon94/auth-core-service/pkg/crypto"
	"github.com/burhon94/auth-core-service/pkg/jwt"
	"github.com/burhon94/auth-core-service/pkg/validator"
)

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrEmailNotVerified    = errors.New("email not verified")
	ErrAccountSuspended    = errors.New("account has been suspended")
	ErrAccountDeleted      = errors.New("account has been deleted")
	ErrUserAlreadyExists   = errors.New("user with this email already exists")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrRefreshTokenExpired = errors.New("refresh token has expired")
	ErrRefreshTokenRevoked = errors.New("refresh token has been revoked")
	ErrRateLimitExceeded   = errors.New("too many attempts, please try again later")
)

type AuthService interface {
	Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error)
	Login(ctx context.Context, req *request.LoginRequest, ipAddress, userAgent string) (*response.AuthResponse, error)
	RefreshToken(ctx context.Context, req *request.RefreshTokenRequest) (*response.TokenRefreshResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	GetCurrentUser(ctx context.Context, userID string) (*response.UserResponse, error)
}

type authService struct {
	userRepo         repository.UserRepository
	refreshTokenRepo repository.RefreshTokenRepository
	emailTokenRepo   repository.EmailTokenRepository
	roleRepo         repository.RoleRepository
	rateLimitRepo    repository.RateLimitRepository
	hasher           *crypto.Argon2Hasher
	jwtManager       *jwt.JWTManager
	validator        *validator.Validator
	rateLimitSvc     RateLimitService
}

type AuthServiceConfig struct {
	UserRepo         repository.UserRepository
	RefreshTokenRepo repository.RefreshTokenRepository
	EmailTokenRepo   repository.EmailTokenRepository
	RoleRepo         repository.RoleRepository
	RateLimitRepo    repository.RateLimitRepository
	Hasher           *crypto.Argon2Hasher
	JWTManager       *jwt.JWTManager
	Validator        *validator.Validator
	RateLimitSvc     RateLimitService
}

func NewAuthService(cfg AuthServiceConfig) AuthService {
	return &authService{
		userRepo:         cfg.UserRepo,
		refreshTokenRepo: cfg.RefreshTokenRepo,
		emailTokenRepo:   cfg.EmailTokenRepo,
		roleRepo:         cfg.RoleRepo,
		rateLimitRepo:    cfg.RateLimitRepo,
		hasher:           cfg.Hasher,
		jwtManager:       cfg.JWTManager,
		validator:        cfg.Validator,
		rateLimitSvc:     cfg.RateLimitSvc,
	}
}

func (s *authService) Register(ctx context.Context, req *request.RegisterRequest) (*response.AuthResponse, error) {
	if errs := s.validator.ValidateRegisterInput(validator.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
	}); errs.HasErrors() {
		return nil, fmt.Errorf("validation error: %s", errs.Error())
	}

	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	passwordHash, err := s.hasher.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user, err := s.userRepo.Create(ctx, entity.CreateUserParams{
		Email:        req.Email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	defaultRole, err := s.roleRepo.GetDefaultRole(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get default role: %w", err)
	}

	if err := s.roleRepo.AssignRoleToUser(ctx, user.ID, defaultRole.ID, nil); err != nil {
		return nil, fmt.Errorf("failed to assign role: %w", err)
	}

	roles, err := s.roleRepo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	user.Roles = roles

	permissions, err := s.roleRepo.GetUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	user.Permissions = permissions

	deviceID, err := crypto.GenerateDeviceID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate device id: %w", err)
	}

	accessToken, refreshToken, err := s.generateTokens(ctx, user, deviceID, "", "")
	if err != nil {
		return nil, err
	}

	return response.NewAuthResponse(
		accessToken,
		refreshToken,
		int64(s.jwtManager.GetAccessTTL().Seconds()),
		user,
	), nil
}

func (s *authService) Login(ctx context.Context, req *request.LoginRequest, ipAddress, userAgent string) (*response.AuthResponse, error) {
	if errs := s.validator.ValidateLoginInput(validator.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	}); errs.HasErrors() {
		return nil, fmt.Errorf("validation error: %s", errs.Error())
	}

	if s.rateLimitSvc != nil {
		blocked, _, err := s.rateLimitSvc.IsBlocked(ctx, ipAddress, entity.AttemptIdentifierIP)
		if err != nil {
			return nil, fmt.Errorf("failed to check rate limit: %w", err)
		}
		if blocked {
			return nil, ErrRateLimitExceeded
		}

		blocked, _, err = s.rateLimitSvc.IsBlocked(ctx, req.Email, entity.AttemptIdentifierEmail)
		if err != nil {
			return nil, fmt.Errorf("failed to check rate limit: %w", err)
		}
		if blocked {
			return nil, ErrRateLimitExceeded
		}
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			s.recordFailedAttempt(ctx, ipAddress, req.Email)
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	match, err := s.hasher.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !match {
		s.recordFailedAttempt(ctx, ipAddress, req.Email)
		return nil, ErrInvalidCredentials
	}

	switch user.Status {
	case entity.UserStatusSuspended:
		return nil, ErrAccountSuspended
	case entity.UserStatusDeleted:
		return nil, ErrAccountDeleted
	}

	if s.rateLimitSvc != nil {
		_ = s.rateLimitSvc.ResetAttempts(ctx, ipAddress, entity.AttemptIdentifierIP)
		_ = s.rateLimitSvc.ResetAttempts(ctx, req.Email, entity.AttemptIdentifierEmail)
	}

	roles, err := s.roleRepo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	user.Roles = roles

	permissions, err := s.roleRepo.GetUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	user.Permissions = permissions

	deviceID := req.DeviceID
	if deviceID == "" {
		deviceID, err = crypto.GenerateDeviceID()
		if err != nil {
			return nil, fmt.Errorf("failed to generate device id: %w", err)
		}
	}

	_ = s.refreshTokenRepo.RevokeByDeviceID(ctx, user.ID, deviceID)

	accessToken, refreshToken, err := s.generateTokens(ctx, user, deviceID, ipAddress, userAgent)
	if err != nil {
		return nil, err
	}

	return response.NewAuthResponse(
		accessToken,
		refreshToken,
		int64(s.jwtManager.GetAccessTTL().Seconds()),
		user,
	), nil
}

func (s *authService) RefreshToken(ctx context.Context, req *request.RefreshTokenRequest) (*response.TokenRefreshResponse, error) {
	if req.RefreshToken == "" {
		return nil, ErrInvalidRefreshToken
	}

	tokenHash := crypto.HashToken(req.RefreshToken)

	storedToken, err := s.refreshTokenRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			return nil, ErrInvalidRefreshToken
		}
		if errors.Is(err, repository.ErrRefreshTokenRevoked) {
			return nil, ErrRefreshTokenRevoked
		}
		if errors.Is(err, repository.ErrRefreshTokenExpired) {
			return nil, ErrRefreshTokenExpired
		}
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if !user.IsActive() {
		return nil, ErrAccountSuspended
	}

	roles, err := s.roleRepo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	user.Roles = roles

	permissions, err := s.roleRepo.GetUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	user.Permissions = permissions

	_ = s.refreshTokenRepo.RevokeByTokenHash(ctx, tokenHash)

	accessToken, newRefreshToken, err := s.generateTokens(
		ctx, user, storedToken.DeviceID, storedToken.IPAddress, storedToken.UserAgent,
	)
	if err != nil {
		return nil, err
	}

	return response.NewTokenRefreshResponse(
		accessToken,
		newRefreshToken,
		int64(s.jwtManager.GetAccessTTL().Seconds()),
	), nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}

	tokenHash := crypto.HashToken(refreshToken)
	err := s.refreshTokenRepo.RevokeByTokenHash(ctx, tokenHash)
	if err != nil && !errors.Is(err, repository.ErrRefreshTokenNotFound) {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	return nil
}

func (s *authService) GetCurrentUser(ctx context.Context, userID string) (*response.UserResponse, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, repository.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	roles, err := s.roleRepo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	user.Roles = roles

	return response.NewUserResponse(user), nil
}

func (s *authService) generateTokens(ctx context.Context, user *entity.User, deviceID, ipAddress, userAgent string) (string, string, error) {
	tokenParams := jwt.GenerateTokenParams{
		UserID:      user.ID,
		Email:       user.Email,
		Roles:       user.GetRoleNames(),
		Permissions: user.GetPermissionNames(),
		DeviceID:    deviceID,
	}

	accessToken, _, err := s.jwtManager.GenerateAccessToken(tokenParams)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	rawRefreshToken, refreshTokenHash, err := crypto.GenerateRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	_, err = s.refreshTokenRepo.Create(ctx, entity.CreateRefreshTokenParams{
		UserID:     user.ID,
		TokenHash:  refreshTokenHash,
		DeviceID:   deviceID,
		DeviceName: "",
		UserAgent:  userAgent,
		IPAddress:  ipAddress,
		ExpiresAt:  time.Now().Add(s.jwtManager.GetRefreshTTL()),
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to store refresh token: %w", err)
	}

	return accessToken, rawRefreshToken, nil
}

func (s *authService) recordFailedAttempt(ctx context.Context, ipAddress, email string) {
	if s.rateLimitSvc == nil {
		return
	}
	_ = s.rateLimitSvc.RecordFailedAttempt(ctx, ipAddress, entity.AttemptIdentifierIP)
	_ = s.rateLimitSvc.RecordFailedAttempt(ctx, email, entity.AttemptIdentifierEmail)
}

var _ AuthService = (*authService)(nil)
