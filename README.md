# Auth Core Service

A production-ready authentication microservice built with Go, featuring JWT tokens, refresh token rotation, RBAC, and comprehensive security features.

## Features

- **User Authentication**: Register, login, logout with secure password hashing (Argon2id)
- **JWT Tokens**: Short-lived access tokens with configurable expiration
- **Refresh Token Rotation**: Secure refresh token management with automatic rotation
- **Email Verification**: Token-based email verification flow
- **Password Reset**: Secure password reset with time-limited tokens
- **Session Management**: View and revoke active sessions across devices
- **Role-Based Access Control (RBAC)**: Flexible role and permission system
- **Rate Limiting**: Protection against brute-force attacks with exponential backoff
- **Multi-device Support**: Track and manage sessions per device

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client                                   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Fiber HTTP Server                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐   │
│  │  Rate Limit  │  │     CORS     │  │   Request Logger     │   │
│  └──────────────┘  └──────────────┘  └──────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Middleware                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐   │
│  │ JWT Auth     │  │    RBAC      │  │   Rate Limiter       │   │
│  └──────────────┘  └──────────────┘  └──────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Handlers                                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐   │
│  │ AuthHandler  │  │ UserHandler  │  │   SessionHandler     │   │
│  └──────────────┘  └──────────────┘  └──────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                         Services                                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐   │
│  │ AuthService  │  │PasswordSvc  │  │   SessionService     │   │
│  ├──────────────┤  ├──────────────┤  ├──────────────────────┤   │
│  │ EmailVerify  │  │ RateLimitSvc │  │                      │   │
│  └──────────────┘  └──────────────┘  └──────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Repositories                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐   │
│  │ UserRepo     │  │RefreshToken  │  │   EmailTokenRepo     │   │
│  ├──────────────┤  ├──────────────┤  ├──────────────────────┤   │
│  │ RoleRepo     │  │ RateLimitRepo│  │                      │   │
│  └──────────────┘  └──────────────┘  └──────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                       PostgreSQL                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Authentication Flow

```
┌──────────┐                                           ┌──────────┐
│  Client  │                                           │  Server  │
└────┬─────┘                                           └────┬─────┘
     │                                                      │
     │  1. POST /auth/register {email, password}            │
     │─────────────────────────────────────────────────────>│
     │                                                      │
     │  2. {access_token, refresh_token, user}              │
     │<─────────────────────────────────────────────────────│
     │                                                      │
     │  3. POST /auth/login {email, password}               │
     │─────────────────────────────────────────────────────>│
     │                                                      │
     │  4. {access_token, refresh_token, user}              │
     │<─────────────────────────────────────────────────────│
     │                                                      │
     │  5. GET /user/me (Authorization: Bearer <token>)     │
     │─────────────────────────────────────────────────────>│
     │                                                      │
     │  6. {user}                                           │
     │<─────────────────────────────────────────────────────│
     │                                                      │
     │  7. POST /auth/refresh {refresh_token}               │
     │─────────────────────────────────────────────────────>│
     │                                                      │
     │  8. {new_access_token, new_refresh_token}            │
     │<─────────────────────────────────────────────────────│
     │                                                      │
     │  9. POST /auth/logout {refresh_token}                │
     │─────────────────────────────────────────────────────>│
     │                                                      │
     │  10. {success}                                       │
     │<─────────────────────────────────────────────────────│
```

## Tech Stack

- **Language**: Go 1.24
- **Framework**: Fiber v2
- **Database**: PostgreSQL 16
- **Password Hashing**: Argon2id
- **JWT**: golang-jwt/jwt/v5
- **DI**: Google Wire
- **CLI**: Cobra

## Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Docker & Docker Compose (optional)

## Quick Start

### Using Docker

```bash
# Clone the repository
git clone https://github.com/burhon94/auth-core-service.git
cd auth-core-service

# Copy environment file
cp .env.example .env

# Start services
docker-compose up -d

# Run migrations
docker-compose exec app ./auth-core-service migrate up
```

### Manual Setup

```bash
# Clone and enter directory
git clone https://github.com/burhon94/auth-core-service.git
cd auth-core-service

# Install dependencies
go mod download

# Setup PostgreSQL and create database
createdb auth_core_service

# Copy and configure environment
cp .env.example .env
# Edit .env with your database credentials

# Run migrations
go run main.go migrate up

# Start server
go run main.go serve
```

## Configuration

Configuration can be done via `config.yaml` or environment variables:

| Environment Variable | Config Key | Default | Description |
|---------------------|------------|---------|-------------|
| `SERVER_PORT` | `server.port` | 8080 | Server port |
| `APP_ENV` | `server.environment` | development | Environment |
| `DB_HOST` | `database.host` | localhost | Database host |
| `DB_PORT` | `database.port` | 5432 | Database port |
| `DB_USER` | `database.user` | - | Database user |
| `DB_PASSWORD` | `database.password` | - | Database password |
| `DB_NAME` | `database.name` | - | Database name |
| `JWT_ACCESS_SECRET` | `jwt.access_secret` | - | JWT access token secret (min 32 chars) |
| `JWT_REFRESH_SECRET` | `jwt.refresh_secret` | - | JWT refresh token secret (min 32 chars) |

## API Endpoints

### Public Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | User login |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | Logout (revoke refresh token) |
| POST | `/api/v1/auth/verify-email` | Verify email with token |
| POST | `/api/v1/auth/forgot-password` | Request password reset |
| POST | `/api/v1/auth/reset-password` | Reset password with token |

### Protected Endpoints (Require Authentication)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/user/me` | Get current user |
| POST | `/api/v1/user/change-password` | Change password |
| POST | `/api/v1/user/resend-verification` | Resend verification email |
| GET | `/api/v1/sessions/` | List active sessions |
| DELETE | `/api/v1/sessions/:id` | Revoke specific session |
| DELETE | `/api/v1/sessions/` | Revoke all sessions |

### Health Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Service health check |
| GET | `/ready` | Readiness check (includes DB) |

## CLI Commands

```bash
# Start the server
./auth-core-service serve

# Run migrations
./auth-core-service migrate up

# Rollback last migration
./auth-core-service migrate down

# Show migration status
./auth-core-service migrate status
```

## Security Features

### Password Security
- Argon2id hashing with configurable parameters
- Automatic rehashing when parameters change
- Password complexity requirements (min 8 chars, letters + numbers)

### Token Security
- Short-lived access tokens (default 15 minutes)
- Long-lived refresh tokens (default 30 days)
- Refresh token rotation on each use
- Tokens stored as SHA-256 hashes
- Device-based token tracking

### Rate Limiting
- IP-based rate limiting
- Per-endpoint rate limits
- Exponential backoff on failed logins
- Account lockout after max attempts

### Additional Security
- CORS configuration
- Security headers (Helmet)
- Request ID tracking
- Graceful shutdown

## Project Structure

```
auth-core-service/
├── cmd/                    # CLI commands
├── config/                 # Configuration
├── internal/
│   ├── app/restserver/     # HTTP server & routes
│   ├── database/           # Database connection
│   ├── di/                 # Dependency injection
│   ├── feature/auth/
│   │   ├── entity/         # Domain entities
│   │   ├── handler/        # HTTP handlers
│   │   ├── repository/     # Data access layer
│   │   ├── request/        # Request DTOs
│   │   ├── response/       # Response DTOs
│   │   └── service/        # Business logic
│   └── middleware/         # HTTP middleware
├── migrations/             # SQL migrations
├── pkg/
│   ├── crypto/             # Cryptography utilities
│   ├── jwt/                # JWT utilities
│   ├── response/           # Response helpers
│   └── validator/          # Input validation
├── config.yaml             # Configuration file
├── docker-compose.yml      # Docker Compose
├── Dockerfile              # Docker build
└── Makefile                # Build commands
```

## Testing

```bash
# Run all tests
go test ./... -v

# Run with coverage
go test ./... -cover

# Run specific package tests
go test ./pkg/crypto/... -v
go test ./pkg/jwt/... -v
```

## Development

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run

# Build binary
make build

# Build and run
make run
```

## License

MIT License

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request
