package entity

import (
	"database/sql"
	"time"
)

type AttemptIdentifierType string

const (
	AttemptIdentifierIP    AttemptIdentifierType = "IP"
	AttemptIdentifierEmail AttemptIdentifierType = "EMAIL"
)

type LoginAttempt struct {
	ID             string                `json:"id"`
	Identifier     string                `json:"identifier"`
	IdentifierType AttemptIdentifierType `json:"identifier_type"`
	AttemptCount   int                   `json:"attempt_count"`
	LastAttemptAt  time.Time             `json:"last_attempt_at"`
	BlockedUntil   sql.NullTime          `json:"blocked_until,omitempty"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
}

func (l *LoginAttempt) IsBlocked() bool {
	if !l.BlockedUntil.Valid {
		return false
	}
	return time.Now().Before(l.BlockedUntil.Time)
}

func (l *LoginAttempt) BlockTimeRemaining() time.Duration {
	if !l.IsBlocked() {
		return 0
	}
	return time.Until(l.BlockedUntil.Time)
}

func (l *LoginAttempt) ShouldResetAttempts(windowDuration time.Duration) bool {
	return time.Since(l.LastAttemptAt) > windowDuration
}

func CalculateBackoffDuration(attemptCount int, baseDuration time.Duration, maxDuration time.Duration) time.Duration {
	if attemptCount <= 0 {
		return 0
	}

	multiplier := 1 << (attemptCount - 1)
	duration := baseDuration * time.Duration(multiplier)

	if duration > maxDuration {
		return maxDuration
	}
	return duration
}
