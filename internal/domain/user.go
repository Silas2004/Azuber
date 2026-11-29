package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID `db:"id"`
	DisplayName string    `db:"display_name"`
	PushEnabled bool      `db:"push_enabled"`
}

func (u User) HasDisplayName() bool {
	return u.DisplayName != ""
}

type ExternalLogin struct {
	UserID  uuid.UUID `db:"user_id"`
	Issuer  string    `db:"issuer"`
	Subject string    `db:"subject"`
	Email   string    `db:"email"` // nie in API-Antworten
}

type Identity struct {
	Issuer  string
	Subject string
	Email   string
}

type Session struct {
	ID         uuid.UUID `db:"id"`
	UserID     uuid.UUID `db:"user_id"`
	CreatedAt  time.Time `db:"created_at"`
	LastUsedAt time.Time `db:"last_used_at"`
}

const (
	SessionIdleTimeout     = 30 * 24 * time.Hour
	SessionAbsoluteTimeout = 90 * 24 * time.Hour
)

func (s Session) IsExpired(now time.Time) bool {
	return now.Sub(s.LastUsedAt) > SessionIdleTimeout ||
		now.Sub(s.CreatedAt) > SessionAbsoluteTimeout
}

const (
	displayNameMin = 3
	displayNameMax = 20
)

func NormalizeDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n < displayNameMin || n > displayNameMax {
		return "", ErrInvalidDisplayName
	}
	for _, r := range name {
		if !isAllowedNameRune(r) {
			return "", ErrInvalidDisplayName
		}
	}
	return name, nil
}

func isAllowedNameRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	case strings.ContainsRune("äöüÄÖÜß_.", r):
		return true
	}
	return false
}
