package entity

import (
	"database/sql"
	"time"
)

type EmailTokenType string

const (
	EmailTokenTypeVerify EmailTokenType = "VERIFY"
	EmailTokenTypeReset  EmailTokenType = "RESET"
)

type EmailToken struct {
	ID        string         `json:"id"`
	UserID    string         `json:"user_id"`
	TokenHash string         `json:"-"`
	Type      EmailTokenType `json:"type"`
	ExpiresAt time.Time      `json:"expires_at"`
	UsedAt    sql.NullTime   `json:"used_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

func (e *EmailToken) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

func (e *EmailToken) IsUsed() bool {
	return e.UsedAt.Valid
}

func (e *EmailToken) IsValid() bool {
	return !e.IsExpired() && !e.IsUsed()
}

func (e *EmailToken) IsVerifyToken() bool {
	return e.Type == EmailTokenTypeVerify
}

func (e *EmailToken) IsResetToken() bool {
	return e.Type == EmailTokenTypeReset
}

type CreateEmailTokenParams struct {
	UserID    string
	TokenHash string
	Type      EmailTokenType
	ExpiresAt time.Time
}
