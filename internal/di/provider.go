package di

import (
	"database/sql"
	"time"

	"github.com/burhon94/auth-core-service/config"
	"github.com/burhon94/auth-core-service/internal/feature/auth/handler"
	"github.com/burhon94/auth-core-service/internal/feature/auth/repository"
	"github.com/burhon94/auth-core-service/internal/feature/auth/service"
	"github.com/burhon94/auth-core-service/internal/middleware"
	"github.com/burhon94/auth-core-service/pkg/crypto"
	"github.com/burhon94/auth-core-service/pkg/jwt"
	"github.com/burhon94/auth-core-service/pkg/validator"
)

func ProvideArgon2Hasher(cfg *config.Config) *crypto.Argon2Hasher {
	return crypto.NewArgon2Hasher(&crypto.Argon2Params{
		Memory:      cfg.Auth.Argon2Memory,
		Iterations:  cfg.Auth.Argon2Iterations,
		Parallelism: cfg.Auth.Argon2Parallelism,
		SaltLength:  cfg.Auth.Argon2SaltLength,
		KeyLength:   cfg.Auth.Argon2KeyLength,
	})
}

func ProvideJWTManager(cfg *config.Config) *jwt.JWTManager {
	return jwt.NewJWTManager(jwt.JWTConfig{
		AccessSecret:  cfg.JWT.AccessSecret,
		RefreshSecret: cfg.JWT.RefreshSecret,
		AccessTTL:     cfg.JWT.AccessTokenDuration,
		RefreshTTL:    cfg.JWT.RefreshTokenDuration,
		Issuer:        cfg.JWT.Issuer,
	})
}

func ProvideValidator(cfg *config.Config) *validator.Validator {
	return validator.NewValidator(cfg.Auth.PasswordMinLength)
}

func ProvideUserRepository(db *sql.DB) repository.UserRepository {
	return repository.NewUserRepository(db)
}

func ProvideRefreshTokenRepository(db *sql.DB) repository.RefreshTokenRepository {
	return repository.NewRefreshTokenRepository(db)
}

func ProvideEmailTokenRepository(db *sql.DB) repository.EmailTokenRepository {
	return repository.NewEmailTokenRepository(db)
}

func ProvideRoleRepository(db *sql.DB) repository.RoleRepository {
	return repository.NewRoleRepository(db)
}

func ProvideRateLimitRepository(db *sql.DB) repository.RateLimitRepository {
	return repository.NewRateLimitRepository(db)
}

func ProvideRateLimitService(
	repo repository.RateLimitRepository,
	cfg *config.Config,
) service.RateLimitService {
	return service.NewRateLimitService(service.RateLimitServiceConfig{
		Repo:            repo,
		MaxAttempts:     cfg.Auth.MaxLoginAttempts,
		LockoutDuration: cfg.Auth.LockoutDuration,
		WindowDuration:  15 * time.Minute,
	})
}

func ProvideAuthService(
	userRepo repository.UserRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	emailTokenRepo repository.EmailTokenRepository,
	roleRepo repository.RoleRepository,
	rateLimitRepo repository.RateLimitRepository,
	hasher *crypto.Argon2Hasher,
	jwtManager *jwt.JWTManager,
	validatorInst *validator.Validator,
	rateLimitSvc service.RateLimitService,
) service.AuthService {
	return service.NewAuthService(service.AuthServiceConfig{
		UserRepo:         userRepo,
		RefreshTokenRepo: refreshTokenRepo,
		EmailTokenRepo:   emailTokenRepo,
		RoleRepo:         roleRepo,
		RateLimitRepo:    rateLimitRepo,
		Hasher:           hasher,
		JWTManager:       jwtManager,
		Validator:        validatorInst,
		RateLimitSvc:     rateLimitSvc,
	})
}

func ProvideEmailVerificationService(
	userRepo repository.UserRepository,
	emailTokenRepo repository.EmailTokenRepository,
	cfg *config.Config,
) service.EmailVerificationService {
	return service.NewEmailVerificationService(service.EmailVerificationServiceConfig{
		UserRepo:       userRepo,
		EmailTokenRepo: emailTokenRepo,
		TokenExpiry:    cfg.Auth.EmailTokenExpiry,
	})
}

func ProvidePasswordResetService(
	userRepo repository.UserRepository,
	emailTokenRepo repository.EmailTokenRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	hasher *crypto.Argon2Hasher,
	validatorInst *validator.Validator,
	cfg *config.Config,
) service.PasswordResetService {
	return service.NewPasswordResetService(service.PasswordResetServiceConfig{
		UserRepo:         userRepo,
		EmailTokenRepo:   emailTokenRepo,
		RefreshTokenRepo: refreshTokenRepo,
		Hasher:           hasher,
		Validator:        validatorInst,
		TokenExpiry:      cfg.Auth.ResetTokenExpiry,
	})
}

func ProvideSessionService(
	refreshTokenRepo repository.RefreshTokenRepository,
) service.SessionService {
	return service.NewSessionService(refreshTokenRepo)
}

func ProvideAuthHandler(
	authSvc service.AuthService,
	emailVerifSvc service.EmailVerificationService,
	passwordResetSvc service.PasswordResetService,
) *handler.AuthHandler {
	return handler.NewAuthHandler(handler.AuthHandlerConfig{
		AuthService:              authSvc,
		EmailVerificationService: emailVerifSvc,
		PasswordResetService:     passwordResetSvc,
	})
}

func ProvideSessionHandler(
	sessionSvc service.SessionService,
) *handler.SessionHandler {
	return handler.NewSessionHandler(sessionSvc)
}

func ProvideUserHandler(
	authSvc service.AuthService,
	passwordResetSvc service.PasswordResetService,
	emailVerifSvc service.EmailVerificationService,
) *handler.UserHandler {
	return handler.NewUserHandler(handler.UserHandlerConfig{
		AuthService:              authSvc,
		PasswordResetService:     passwordResetSvc,
		EmailVerificationService: emailVerifSvc,
	})
}

func ProvideAuthMiddleware(jwtManager *jwt.JWTManager) *middleware.AuthMiddleware {
	return middleware.NewAuthMiddleware(jwtManager)
}

func ProvideRBACMiddleware() *middleware.RBACMiddleware {
	return middleware.NewRBACMiddleware()
}
