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
	ErrEmailTokenNotFound = errors.New("email token not found")
	ErrEmailTokenUsed     = errors.New("email token has already been used")
	ErrEmailTokenExpired  = errors.New("email token has expired")
)

type EmailTokenRepository interface {
	Create(ctx context.Context, params entity.CreateEmailTokenParams) (*entity.EmailToken, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*entity.EmailToken, error)
	GetValidByTokenHash(ctx context.Context, tokenHash string, tokenType entity.EmailTokenType) (*entity.EmailToken, error)
	MarkAsUsed(ctx context.Context, tokenID string) error
	DeleteByUserID(ctx context.Context, userID string, tokenType entity.EmailTokenType) error
	DeleteExpired(ctx context.Context) (int64, error)
	InvalidatePreviousTokens(ctx context.Context, userID string, tokenType entity.EmailTokenType) error
}

type emailTokenRepository struct {
	db *sql.DB
}

func NewEmailTokenRepository(db *sql.DB) EmailTokenRepository {
	return &emailTokenRepository{db: db}
}

func (r *emailTokenRepository) Create(ctx context.Context, params entity.CreateEmailTokenParams) (*entity.EmailToken, error) {
	query := `
		INSERT INTO email_tokens (user_id, token_hash, type, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, token_hash, type, expires_at, used_at, created_at
	`

	token := &entity.EmailToken{}
	err := r.db.QueryRowContext(ctx, query,
		params.UserID,
		params.TokenHash,
		params.Type,
		params.ExpiresAt,
	).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.Type,
		&token.ExpiresAt,
		&token.UsedAt,
		&token.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create email token: %w", err)
	}

	return token, nil
}

func (r *emailTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*entity.EmailToken, error) {
	query := `
		SELECT id, user_id, token_hash, type, expires_at, used_at, created_at
		FROM email_tokens
		WHERE token_hash = $1
	`

	token := &entity.EmailToken{}
	err := r.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.Type,
		&token.ExpiresAt,
		&token.UsedAt,
		&token.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEmailTokenNotFound
		}
		return nil, fmt.Errorf("failed to get email token: %w", err)
	}

	return token, nil
}

func (r *emailTokenRepository) GetValidByTokenHash(ctx context.Context, tokenHash string, tokenType entity.EmailTokenType) (*entity.EmailToken, error) {
	query := `
		SELECT id, user_id, token_hash, type, expires_at, used_at, created_at
		FROM email_tokens
		WHERE token_hash = $1 AND type = $2
	`

	token := &entity.EmailToken{}
	err := r.db.QueryRowContext(ctx, query, tokenHash, tokenType).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.Type,
		&token.ExpiresAt,
		&token.UsedAt,
		&token.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEmailTokenNotFound
		}
		return nil, fmt.Errorf("failed to get email token: %w", err)
	}

	if token.IsUsed() {
		return token, ErrEmailTokenUsed
	}

	if token.IsExpired() {
		return token, ErrEmailTokenExpired
	}

	return token, nil
}

func (r *emailTokenRepository) MarkAsUsed(ctx context.Context, tokenID string) error {
	query := `
		UPDATE email_tokens
		SET used_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND used_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, tokenID)
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrEmailTokenNotFound
	}

	return nil
}

func (r *emailTokenRepository) DeleteByUserID(ctx context.Context, userID string, tokenType entity.EmailTokenType) error {
	query := `DELETE FROM email_tokens WHERE user_id = $1 AND type = $2`

	_, err := r.db.ExecContext(ctx, query, userID, tokenType)
	if err != nil {
		return fmt.Errorf("failed to delete email tokens: %w", err)
	}

	return nil
}

func (r *emailTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM email_tokens WHERE expires_at < $1`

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

func (r *emailTokenRepository) InvalidatePreviousTokens(ctx context.Context, userID string, tokenType entity.EmailTokenType) error {
	query := `
		UPDATE email_tokens
		SET used_at = CURRENT_TIMESTAMP
		WHERE user_id = $1 AND type = $2 AND used_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, userID, tokenType)
	if err != nil {
		return fmt.Errorf("failed to invalidate previous tokens: %w", err)
	}

	return nil
}

var _ EmailTokenRepository = (*emailTokenRepository)(nil)
