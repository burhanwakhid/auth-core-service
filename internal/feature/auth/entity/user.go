package entity

import (
	"database/sql"
	"time"
)

type UserStatus string

const (
	UserStatusUnverified UserStatus = "UNVERIFIED"
	UserStatusVerified   UserStatus = "VERIFIED"
	UserStatusSuspended  UserStatus = "SUSPENDED"
	UserStatusDeleted    UserStatus = "DELETED"
)

type User struct {
	ID                string       `json:"id"`
	Email             string       `json:"email"`
	PasswordHash      string       `json:"-"`
	PasswordUpdatedAt time.Time    `json:"password_updated_at"`
	EmailVerifiedAt   sql.NullTime `json:"email_verified_at"`
	Status            UserStatus   `json:"status"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
	Roles             []Role       `json:"roles,omitempty"`
	Permissions       []Permission `json:"permissions,omitempty"`
}

func (u *User) IsVerified() bool {
	return u.Status == UserStatusVerified
}

func (u *User) IsActive() bool {
	return u.Status == UserStatusVerified || u.Status == UserStatusUnverified
}

func (u *User) IsSuspended() bool {
	return u.Status == UserStatusSuspended
}

func (u *User) IsDeleted() bool {
	return u.Status == UserStatusDeleted
}

func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

func (u *User) HasPermission(permissionName string) bool {
	for _, permission := range u.Permissions {
		if permission.Name == permissionName {
			return true
		}
	}
	return false
}

func (u *User) GetRoleNames() []string {
	names := make([]string, len(u.Roles))
	for i, role := range u.Roles {
		names[i] = role.Name
	}
	return names
}

func (u *User) GetPermissionNames() []string {
	names := make([]string, len(u.Permissions))
	for i, permission := range u.Permissions {
		names[i] = permission.Name
	}
	return names
}

type CreateUserParams struct {
	Email        string
	PasswordHash string
}

type UpdateUserParams struct {
	ID     string
	Email  *string
	Status *UserStatus
}
