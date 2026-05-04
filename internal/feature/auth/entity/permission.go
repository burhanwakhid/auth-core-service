package entity

import "time"

type Permission struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	CreatedAt   time.Time `json:"created_at"`
}

const (
	PermUserRead   = "USER_READ"
	PermUserWrite  = "USER_WRITE"
	PermUserDelete = "USER_DELETE"

	PermAdminAccess     = "ADMIN_ACCESS"
	PermAdminUserRead   = "ADMIN_USER_READ"
	PermAdminUserWrite  = "ADMIN_USER_WRITE"
	PermAdminUserDelete = "ADMIN_USER_DELETE"
	PermAdminRoleManage = "ADMIN_ROLE_MANAGE"

	PermSessionRead   = "SESSION_READ"
	PermSessionRevoke = "SESSION_REVOKE"
)

type RolePermission struct {
	RoleID       string    `json:"role_id"`
	PermissionID string    `json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
}

func (p *Permission) FullName() string {
	return p.Resource + "_" + p.Action
}
