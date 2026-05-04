//go:build wireinject
// +build wireinject

package di

import (
	"database/sql"

	"github.com/burhon94/auth-core-service/config"
	"github.com/burhon94/auth-core-service/internal/feature/auth/handler"
	"github.com/burhon94/auth-core-service/internal/middleware"
	"github.com/google/wire"
)

var RepositorySet = wire.NewSet(
	ProvideUserRepository,
	ProvideRefreshTokenRepository,
	ProvideEmailTokenRepository,
	ProvideRoleRepository,
	ProvideRateLimitRepository,
)

var ServiceSet = wire.NewSet(
	ProvideRateLimitService,
	ProvideAuthService,
	ProvideEmailVerificationService,
	ProvidePasswordResetService,
	ProvideSessionService,
)

var HandlerSet = wire.NewSet(
	ProvideAuthHandler,
	ProvideSessionHandler,
	ProvideUserHandler,
)

var MiddlewareSet = wire.NewSet(
	ProvideAuthMiddleware,
	ProvideRBACMiddleware,
)

var InfraSet = wire.NewSet(
	ProvideArgon2Hasher,
	ProvideJWTManager,
	ProvideValidator,
)

type Container struct {
	AuthHandler    *handler.AuthHandler
	SessionHandler *handler.SessionHandler
	UserHandler    *handler.UserHandler
	AuthMiddleware *middleware.AuthMiddleware
	RBACMiddleware *middleware.RBACMiddleware
}

func InitializeContainer(cfg *config.Config, db *sql.DB) (*Container, error) {
	wire.Build(
		InfraSet,
		RepositorySet,
		ServiceSet,
		HandlerSet,
		MiddlewareSet,
		wire.Struct(new(Container), "*"),
	)
	return nil, nil
}
