package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenRevoked  = errors.New("refresh token has been revoked")
	ErrRefreshTokenExpired  = errors.New("refresh token has expired")
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, params entity.CreateRefreshTokenParams) (*entity.RefreshToken, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*entity.RefreshToken, error)
	GetActiveByUserID(ctx context.Context, userID string) ([]entity.RefreshToken, error)
	Revoke(ctx context.Context, tokenID string) error
	RevokeByTokenHash(ctx context.Context, tokenHash string) error
	RevokeAllByUserID(ctx context.Context, userID string) (int64, error)
	RevokeByDeviceID(ctx context.Context, userID, deviceID string) error
	DeleteExpired(ctx context.Context) (int64, error)
	GetUserSessions(ctx context.Context, userID string) ([]entity.RefreshToken, error)
}

type refreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(ctx context.Context, params entity.CreateRefreshTokenParams) (*entity.RefreshToken, error) {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, device_id, device_name, user_agent, ip_address, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, token_hash, device_id, device_name, user_agent, ip_address, expires_at, revoked_at, created_at
	`

	token := &entity.RefreshToken{}
	var ipAddress sql.NullString

	err := r.db.QueryRowContext(ctx, query,
		params.UserID,
		params.TokenHash,
		params.DeviceID,
		params.DeviceName,
		params.UserAgent,
		params.IPAddress,
		params.ExpiresAt,
	).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.DeviceID,
		&token.DeviceName,
		&token.UserAgent,
		&ipAddress,
		&token.ExpiresAt,
		&token.RevokedAt,
		&token.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	if ipAddress.Valid {
		token.IPAddress = ipAddress.String
	}

	return token, nil
}

func (r *refreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*entity.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, device_id, device_name, user_agent, ip_address, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`

	token := &entity.RefreshToken{}
	var ipAddress sql.NullString

	err := r.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.DeviceID,
		&token.DeviceName,
		&token.UserAgent,
		&ipAddress,
		&token.ExpiresAt,
		&token.RevokedAt,
		&token.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	if ipAddress.Valid {
		token.IPAddress = ipAddress.String
	}

	if token.IsRevoked() {
		return token, ErrRefreshTokenRevoked
	}

	if token.IsExpired() {
		return token, ErrRefreshTokenExpired
	}

	return token, nil
}

func (r *refreshTokenRepository) GetActiveByUserID(ctx context.Context, userID string) ([]entity.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, device_id, device_name, user_agent, ip_address, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to get active tokens: %w", err)
	}
	defer rows.Close()

	var tokens []entity.RefreshToken
	for rows.Next() {
		var token entity.RefreshToken
		var ipAddress sql.NullString

		err := rows.Scan(
			&token.ID,
			&token.UserID,
			&token.TokenHash,
			&token.DeviceID,
			&token.DeviceName,
			&token.UserAgent,
			&ipAddress,
			&token.ExpiresAt,
			&token.RevokedAt,
			&token.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan refresh token: %w", err)
		}

		if ipAddress.Valid {
			token.IPAddress = ipAddress.String
		}

		tokens = append(tokens, token)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating refresh tokens: %w", err)
	}

	return tokens, nil
}

func (r *refreshTokenRepository) Revoke(ctx context.Context, tokenID string) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND revoked_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, tokenID)
	if err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrRefreshTokenNotFound
	}

	return nil
}

func (r *refreshTokenRepository) RevokeByTokenHash(ctx context.Context, tokenHash string) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = CURRENT_TIMESTAMP
		WHERE token_hash = $1 AND revoked_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("failed to revoke token by hash: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrRefreshTokenNotFound
	}

	return nil
}

func (r *refreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID string) (int64, error) {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND revoked_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to revoke all tokens: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rows, nil
}

func (r *refreshTokenRepository) RevokeByDeviceID(ctx context.Context, userID, deviceID string) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND device_id = $2 AND revoked_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, userID, deviceID)
	if err != nil {
		return fmt.Errorf("failed to revoke token by device: %w", err)
	}

	return nil
}

func (r *refreshTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM refresh_tokens WHERE expires_at < $1`

	result, err := r.db.ExecContext(ctx, query, time.Now())
	if err != nil {
		return 0, fmt.Errorf("failed to delete expired tokens: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rows, nil
}

func (r *refreshTokenRepository) GetUserSessions(ctx context.Context, userID string) ([]entity.RefreshToken, error) {
	return r.GetActiveByUserID(ctx, userID)
}

var _ RefreshTokenRepository = (*refreshTokenRepository)(nil)
