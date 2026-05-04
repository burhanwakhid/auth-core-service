package entity

import "time"

type Session struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	DeviceID   string    `json:"device_id"`
	DeviceName string    `json:"device_name"`
	UserAgent  string    `json:"user_agent"`
	IPAddress  string    `json:"ip_address"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
	IsCurrent  bool      `json:"is_current"`
}

func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

func (s *Session) IsActive() bool {
	return !s.IsExpired()
}

func NewSessionFromRefreshToken(rt *RefreshToken, currentDeviceID string) *Session {
	return &Session{
		ID:         rt.ID,
		UserID:     rt.UserID,
		DeviceID:   rt.DeviceID,
		DeviceName: rt.DeviceName,
		UserAgent:  rt.UserAgent,
		IPAddress:  rt.IPAddress,
		ExpiresAt:  rt.ExpiresAt,
		CreatedAt:  rt.CreatedAt,
		IsCurrent:  rt.DeviceID == currentDeviceID,
	}
}

type SessionList struct {
	Sessions       []Session `json:"sessions"`
	TotalCount     int       `json:"total_count"`
	ActiveCount    int       `json:"active_count"`
	CurrentSession *Session  `json:"current_session,omitempty"`
}

func NewSessionList(sessions []Session, currentDeviceID string) *SessionList {
	list := &SessionList{
		Sessions:   sessions,
		TotalCount: len(sessions),
	}

	for i := range sessions {
		if sessions[i].IsActive() {
			list.ActiveCount++
		}
		if sessions[i].DeviceID == currentDeviceID {
			sessions[i].IsCurrent = true
			list.CurrentSession = &sessions[i]
		}
	}

	return list
}
