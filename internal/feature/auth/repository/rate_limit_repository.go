package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
)

type RateLimitRepository interface {
	GetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (*entity.LoginAttempt, error)
	RecordAttempt(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (*entity.LoginAttempt, error)
	IncrementAttempt(ctx context.Context, id string) (*entity.LoginAttempt, error)
	BlockUntil(ctx context.Context, id string, until time.Time) error
	ResetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error
	IsBlocked(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (bool, *time.Time, error)
	CleanupOldAttempts(ctx context.Context, olderThan time.Duration) (int64, error)
}

type rateLimitRepository struct {
	db *sql.DB
}

func NewRateLimitRepository(db *sql.DB) RateLimitRepository {
	return &rateLimitRepository{db: db}
}

func (r *rateLimitRepository) GetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (*entity.LoginAttempt, error) {
	query := `
		SELECT id, identifier, identifier_type, attempt_count, last_attempt_at, blocked_until, created_at, updated_at
		FROM login_attempts
		WHERE identifier = $1 AND identifier_type = $2
	`

	attempt := &entity.LoginAttempt{}
	err := r.db.QueryRowContext(ctx, query, identifier, identifierType).Scan(
		&attempt.ID,
		&attempt.Identifier,
		&attempt.IdentifierType,
		&attempt.AttemptCount,
		&attempt.LastAttemptAt,
		&attempt.BlockedUntil,
		&attempt.CreatedAt,
		&attempt.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get login attempts: %w", err)
	}

	return attempt, nil
}

func (r *rateLimitRepository) RecordAttempt(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (*entity.LoginAttempt, error) {
	query := `
		INSERT INTO login_attempts (identifier, identifier_type, attempt_count, last_attempt_at)
		VALUES ($1, $2, 1, CURRENT_TIMESTAMP)
		ON CONFLICT (identifier, identifier_type)
		DO UPDATE SET
			attempt_count = login_attempts.attempt_count + 1,
			last_attempt_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, identifier, identifier_type, attempt_count, last_attempt_at, blocked_until, created_at, updated_at
	`

	attempt := &entity.LoginAttempt{}
	err := r.db.QueryRowContext(ctx, query, identifier, identifierType).Scan(
		&attempt.ID,
		&attempt.Identifier,
		&attempt.IdentifierType,
		&attempt.AttemptCount,
		&attempt.LastAttemptAt,
		&attempt.BlockedUntil,
		&attempt.CreatedAt,
		&attempt.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to record login attempt: %w", err)
	}

	return attempt, nil
}

func (r *rateLimitRepository) IncrementAttempt(ctx context.Context, id string) (*entity.LoginAttempt, error) {
	query := `
		UPDATE login_attempts
		SET attempt_count = attempt_count + 1,
			last_attempt_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING id, identifier, identifier_type, attempt_count, last_attempt_at, blocked_until, created_at, updated_at
	`

	attempt := &entity.LoginAttempt{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&attempt.ID,
		&attempt.Identifier,
		&attempt.IdentifierType,
		&attempt.AttemptCount,
		&attempt.LastAttemptAt,
		&attempt.BlockedUntil,
		&attempt.CreatedAt,
		&attempt.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to increment login attempt: %w", err)
	}

	return attempt, nil
}

func (r *rateLimitRepository) BlockUntil(ctx context.Context, id string, until time.Time) error {
	query := `
		UPDATE login_attempts
		SET blocked_until = $2,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query, id, until)
	if err != nil {
		return fmt.Errorf("failed to set block until: %w", err)
	}

	return nil
}

func (r *rateLimitRepository) ResetAttempts(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) error {
	query := `
		UPDATE login_attempts
		SET attempt_count = 0,
			blocked_until = NULL,
			updated_at = CURRENT_TIMESTAMP
		WHERE identifier = $1 AND identifier_type = $2
	`

	_, err := r.db.ExecContext(ctx, query, identifier, identifierType)
	if err != nil {
		return fmt.Errorf("failed to reset login attempts: %w", err)
	}

	return nil
}

func (r *rateLimitRepository) IsBlocked(ctx context.Context, identifier string, identifierType entity.AttemptIdentifierType) (bool, *time.Time, error) {
	query := `
		SELECT blocked_until
		FROM login_attempts
		WHERE identifier = $1 AND identifier_type = $2 AND blocked_until > CURRENT_TIMESTAMP
	`

	var blockedUntil sql.NullTime
	err := r.db.QueryRowContext(ctx, query, identifier, identifierType).Scan(&blockedUntil)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil, nil
		}
		return false, nil, fmt.Errorf("failed to check if blocked: %w", err)
	}

	if blockedUntil.Valid {
		return true, &blockedUntil.Time, nil
	}

	return false, nil, nil
}

func (r *rateLimitRepository) CleanupOldAttempts(ctx context.Context, olderThan time.Duration) (int64, error) {
	query := `
		DELETE FROM login_attempts
		WHERE last_attempt_at < $1 AND (blocked_until IS NULL OR blocked_until < CURRENT_TIMESTAMP)
	`

	cutoff := time.Now().Add(-olderThan)
	result, err := r.db.ExecContext(ctx, query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old attempts: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rows, nil
}

var _ RateLimitRepository = (*rateLimitRepository)(nil)
