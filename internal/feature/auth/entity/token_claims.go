package entity

import "time"

type TokenClaims struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	Roles       []string  `json:"roles"`
	Permissions []string  `json:"permissions,omitempty"`
	DeviceID    string    `json:"device_id,omitempty"`
	TokenType   string    `json:"token_type"`
	IssuedAt    time.Time `json:"iat"`
	ExpiresAt   time.Time `json:"exp"`
	Issuer      string    `json:"iss"`
}

func (t *TokenClaims) HasRole(role string) bool {
	for _, r := range t.Roles {
		if r == role {
			return true
		}
	}
	return false
}

func (t *TokenClaims) HasPermission(permission string) bool {
	for _, p := range t.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

func (t *TokenClaims) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		if t.HasRole(role) {
			return true
		}
	}
	return false
}

func (t *TokenClaims) HasAnyPermission(permissions ...string) bool {
	for _, permission := range permissions {
		if t.HasPermission(permission) {
			return true
		}
	}
	return false
}

func (t *TokenClaims) HasAllRoles(roles ...string) bool {
	for _, role := range roles {
		if !t.HasRole(role) {
			return false
		}
	}
	return true
}

func (t *TokenClaims) HasAllPermissions(permissions ...string) bool {
	for _, permission := range permissions {
		if !t.HasPermission(permission) {
			return false
		}
	}
	return true
}

func (t *TokenClaims) IsAdmin() bool {
	return t.HasRole(RoleAdmin)
}

func (t *TokenClaims) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}
