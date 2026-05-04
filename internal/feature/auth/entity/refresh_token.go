package entity

import (
	"database/sql"
	"time"
)

type RefreshToken struct {
	ID         string       `json:"id"`
	UserID     string       `json:"user_id"`
	TokenHash  string       `json:"-"`
	DeviceID   string       `json:"device_id,omitempty"`
	DeviceName string       `json:"device_name,omitempty"`
	UserAgent  string       `json:"user_agent,omitempty"`
	IPAddress  string       `json:"ip_address,omitempty"`
	ExpiresAt  time.Time    `json:"expires_at"`
	RevokedAt  sql.NullTime `json:"revoked_at,omitempty"`
	CreatedAt  time.Time    `json:"created_at"`
}

func (r *RefreshToken) IsExpired() bool {
	return time.Now().After(r.ExpiresAt)
}

func (r *RefreshToken) IsRevoked() bool {
	return r.RevokedAt.Valid
}

func (r *RefreshToken) IsValid() bool {
	return !r.IsExpired() && !r.IsRevoked()
}

type CreateRefreshTokenParams struct {
	UserID     string
	TokenHash  string
	DeviceID   string
	DeviceName string
	UserAgent  string
	IPAddress  string
	ExpiresAt  time.Time
}
