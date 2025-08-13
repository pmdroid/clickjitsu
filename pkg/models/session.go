package models

import (
	"encoding/json"
	"time"
)

type SessionStatus string

const (
	StatusCreating   SessionStatus = "creating"
	StatusReady      SessionStatus = "ready"
	StatusRunning    SessionStatus = "running"
	StatusFailed     SessionStatus = "failed"
	StatusTerminated SessionStatus = "terminated"
)

type Session struct {
	ID           string        `json:"id"`
	Namespace    string        `json:"namespace"`
	Prompt       string        `json:"prompt"`
	Status       SessionStatus `json:"status"`
	BrowserUrl   string        `json:"browser_url"`
	ExternalURL  string        `json:"external_url"`
	CreatedAt    time.Time     `json:"created_at"`
	ExpiresAt    time.Time     `json:"expires_at"`
	ErrorMessage string        `json:"error_message,omitempty"`
	Result       string        `json:"result"`
}

type CreateSessionRequest struct {
	Prompt string `json:"prompt"`
	TTL    string `json:"ttl,omitempty"`
}

type UpdateSessionRequest struct {
	Result string `json:"result"`
}

type SessionResponse struct {
	Session *Session `json:"session"`
}

func (s Session) MarshalBinary() ([]byte, error) {
	return json.Marshal(s)
}

func (s *Session) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, s)
}
