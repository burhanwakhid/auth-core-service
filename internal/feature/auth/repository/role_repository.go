package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/burhon94/auth-core-service/internal/feature/auth/entity"
)

var (
	ErrRoleNotFound = errors.New("role not found")
)

type RoleRepository interface {
	GetByID(ctx context.Context, id string) (*entity.Role, error)
	GetByName(ctx context.Context, name string) (*entity.Role, error)
	GetDefaultRole(ctx context.Context) (*entity.Role, error)
	GetUserRoles(ctx context.Context, userID string) ([]entity.Role, error)
	GetUserPermissions(ctx context.Context, userID string) ([]entity.Permission, error)
	AssignRoleToUser(ctx context.Context, userID, roleID string, assignedBy *string) error
	RemoveRoleFromUser(ctx context.Context, userID, roleID string) error
	GetRolePermissions(ctx context.Context, roleID string) ([]entity.Permission, error)
	GetAllRoles(ctx context.Context) ([]entity.Role, error)
}

type roleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (*entity.Role, error) {
	query := `
		SELECT id, name, description, is_default, created_at, updated_at
		FROM roles
		WHERE id = $1
	`

	role := &entity.Role{}
	var description sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&role.ID,
		&role.Name,
		&description,
		&role.IsDefault,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role by id: %w", err)
	}

	if description.Valid {
		role.Description = description.String
	}

	return role, nil
}

func (r *roleRepository) GetByName(ctx context.Context, name string) (*entity.Role, error) {
	query := `
		SELECT id, name, description, is_default, created_at, updated_at
		FROM roles
		WHERE name = $1
	`

	role := &entity.Role{}
	var description sql.NullString

	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&role.ID,
		&role.Name,
		&description,
		&role.IsDefault,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get role by name: %w", err)
	}

	if description.Valid {
		role.Description = description.String
	}

	return role, nil
}

func (r *roleRepository) GetDefaultRole(ctx context.Context) (*entity.Role, error) {
	query := `
		SELECT id, name, description, is_default, created_at, updated_at
		FROM roles
		WHERE is_default = true
		LIMIT 1
	`

	role := &entity.Role{}
	var description sql.NullString

	err := r.db.QueryRowContext(ctx, query).Scan(
		&role.ID,
		&role.Name,
		&description,
		&role.IsDefault,
		&role.CreatedAt,
		&role.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("failed to get default role: %w", err)
	}

	if description.Valid {
		role.Description = description.String
	}

	return role, nil
}

func (r *roleRepository) GetUserRoles(ctx context.Context, userID string) ([]entity.Role, error) {
	query := `
		SELECT r.id, r.name, r.description, r.is_default, r.created_at, r.updated_at
		FROM roles r
		INNER JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.name
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}
	defer rows.Close()

	var roles []entity.Role
	for rows.Next() {
		var role entity.Role
		var description sql.NullString

		err := rows.Scan(
			&role.ID,
			&role.Name,
			&description,
			&role.IsDefault,
			&role.CreatedAt,
			&role.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}

		if description.Valid {
			role.Description = description.String
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating roles: %w", err)
	}

	return roles, nil
}

func (r *roleRepository) GetUserPermissions(ctx context.Context, userID string) ([]entity.Permission, error) {
	query := `
		SELECT DISTINCT p.id, p.name, p.description, p.resource, p.action, p.created_at
		FROM permissions p
		INNER JOIN role_permissions rp ON p.id = rp.permission_id
		INNER JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY p.resource, p.action
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}
	defer rows.Close()

	var permissions []entity.Permission
	for rows.Next() {
		var perm entity.Permission
		var description sql.NullString

		err := rows.Scan(
			&perm.ID,
			&perm.Name,
			&description,
			&perm.Resource,
			&perm.Action,
			&perm.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}

		if description.Valid {
			perm.Description = description.String
		}

		permissions = append(permissions, perm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating permissions: %w", err)
	}

	return permissions, nil
}

func (r *roleRepository) AssignRoleToUser(ctx context.Context, userID, roleID string, assignedBy *string) error {
	query := `
		INSERT INTO user_roles (user_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, role_id) DO NOTHING
	`

	_, err := r.db.ExecContext(ctx, query, userID, roleID, assignedBy)
	if err != nil {
		return fmt.Errorf("failed to assign role to user: %w", err)
	}

	return nil
}

func (r *roleRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	query := `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`

	_, err := r.db.ExecContext(ctx, query, userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to remove role from user: %w", err)
	}

	return nil
}

func (r *roleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]entity.Permission, error) {
	query := `
		SELECT p.id, p.name, p.description, p.resource, p.action, p.created_at
		FROM permissions p
		INNER JOIN role_permissions rp ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.resource, p.action
	`

	rows, err := r.db.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get role permissions: %w", err)
	}
	defer rows.Close()

	var permissions []entity.Permission
	for rows.Next() {
		var perm entity.Permission
		var description sql.NullString

		err := rows.Scan(
			&perm.ID,
			&perm.Name,
			&description,
			&perm.Resource,
			&perm.Action,
			&perm.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}

		if description.Valid {
			perm.Description = description.String
		}

		permissions = append(permissions, perm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating permissions: %w", err)
	}

	return permissions, nil
}

func (r *roleRepository) GetAllRoles(ctx context.Context) ([]entity.Role, error) {
	query := `
		SELECT id, name, description, is_default, created_at, updated_at
		FROM roles
		ORDER BY name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all roles: %w", err)
	}
	defer rows.Close()

	var roles []entity.Role
	for rows.Next() {
		var role entity.Role
		var description sql.NullString

		err := rows.Scan(
			&role.ID,
			&role.Name,
			&description,
			&role.IsDefault,
			&role.CreatedAt,
			&role.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}

		if description.Valid {
			role.Description = description.String
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating roles: %w", err)
	}

	return roles, nil
}

var _ RoleRepository = (*roleRepository)(nil)
