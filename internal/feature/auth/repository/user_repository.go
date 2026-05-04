package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user with this email already exists")
)

type UserRepository interface {
	Create(ctx context.Context, params entity.CreateUserParams) (*entity.User, error)
	GetByID(ctx context.Context, id string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, params entity.UpdateUserParams) (*entity.User, error)
	UpdatePassword(ctx context.Context, userID, passwordHash string) error
	UpdateEmailVerifiedAt(ctx context.Context, userID string) error
	UpdateStatus(ctx context.Context, userID string, status entity.UserStatus) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, params entity.CreateUserParams) (*entity.User, error) {
	query := `
		INSERT INTO users (email, password_hash, status)
		VALUES (LOWER($1), $2, $3)
		RETURNING id, email, password_hash, password_updated_at, email_verified_at, status, created_at, updated_at
	`

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, params.Email, params.PasswordHash, entity.UserStatusUnverified).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.PasswordUpdatedAt,
		&user.EmailVerifiedAt,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	query := `
		SELECT id, email, password_hash, password_updated_at, email_verified_at, status, created_at, updated_at
		FROM users
		WHERE id = $1 AND status != $2
	`

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, id, entity.UserStatusDeleted).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.PasswordUpdatedAt,
		&user.EmailVerifiedAt,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `
		SELECT id, email, password_hash, password_updated_at, email_verified_at, status, created_at, updated_at
		FROM users
		WHERE LOWER(email) = LOWER($1) AND status != $2
	`

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, email, entity.UserStatusDeleted).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.PasswordUpdatedAt,
		&user.EmailVerifiedAt,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

func (r *userRepository) Update(ctx context.Context, params entity.UpdateUserParams) (*entity.User, error) {
	query := `
		UPDATE users
		SET email = COALESCE(LOWER($2), email),
			status = COALESCE($3, status),
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status != $4
		RETURNING id, email, password_hash, password_updated_at, email_verified_at, status, created_at, updated_at
	`

	var emailPtr *string
	if params.Email != nil {
		emailPtr = params.Email
	}

	var statusPtr *entity.UserStatus
	if params.Status != nil {
		statusPtr = params.Status
	}

	user := &entity.User{}
	err := r.db.QueryRowContext(ctx, query, params.ID, emailPtr, statusPtr, entity.UserStatusDeleted).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.PasswordUpdatedAt,
		&user.EmailVerifiedAt,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		if isUniqueViolation(err) {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

func (r *userRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $2,
			password_updated_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status != $3
	`

	result, err := r.db.ExecContext(ctx, query, userID, passwordHash, entity.UserStatusDeleted)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *userRepository) UpdateEmailVerifiedAt(ctx context.Context, userID string) error {
	query := `
		UPDATE users
		SET email_verified_at = CURRENT_TIMESTAMP,
			status = $2,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status = $3
	`

	result, err := r.db.ExecContext(ctx, query, userID, entity.UserStatusVerified, entity.UserStatusUnverified)
	if err != nil {
		return fmt.Errorf("failed to update email verified at: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *userRepository) UpdateStatus(ctx context.Context, userID string, status entity.UserStatus) error {
	query := `
		UPDATE users
		SET status = $2,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, userID, status)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER($1) AND status != $2)`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, email, entity.UserStatusDeleted).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check email existence: %w", err)
	}

	return exists, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && (contains(err.Error(), "unique") || contains(err.Error(), "duplicate"))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

var _ UserRepository = (*userRepository)(nil)
