package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// User ist ein Nutzer der App. Persönliche Daten (E-Mail) liegen bewusst nicht hier,
// sondern nur in ExternalLogin.
type User struct {
	ID          uuid.UUID `db:"id"`
	DisplayName string    `db:"display_name"` // leer, bis der Nutzer beim ersten Login einen Namen wählt
	PushEnabled bool      `db:"push_enabled"` // ERM: push_aktiv
}

func (u User) HasDisplayName() bool {
	return u.DisplayName != ""
}

// ExternalLogin verknüpft einen Nutzer mit seinem Konto beim Identity Provider (Microsoft).
type ExternalLogin struct {
	UserID  uuid.UUID `db:"user_id"`
	Issuer  string    `db:"issuer"`  // z. B. https://login.microsoftonline.com/<tenant>/v2.0
	Subject string    `db:"subject"` // stabile ID des Nutzers beim Provider
	Email   string    `db:"email"`   // nur für die Zugangsprüfung (M3), nie im JSON
}

// Identity ist das geprüfte Ergebnis eines ID-Tokens.
type Identity struct {
	Issuer  string
	Subject string
	Email   string
}

// Session ist eine Anmeldung. Gespeichert wird nur der Hash des Tokens.
type Session struct {
	ID         uuid.UUID `db:"id"`
	UserID     uuid.UUID `db:"user_id"`
	CreatedAt  time.Time `db:"created_at"`
	LastUsedAt time.Time `db:"last_used_at"`
}

const (
	SessionIdleTimeout     = 30 * 24 * time.Hour // abgemeldet nach 30 Tagen ohne Nutzung
	SessionAbsoluteTimeout = 90 * 24 * time.Hour // spätestens nach 90 Tagen neu anmelden
)

// IsExpired: Session ist zu lange unbenutzt oder insgesamt zu alt.
func (s Session) IsExpired(now time.Time) bool {
	return now.Sub(s.LastUsedAt) > SessionIdleTimeout ||
		now.Sub(s.CreatedAt) > SessionAbsoluteTimeout
}

const (
	displayNameMin = 3
	displayNameMax = 20
)

// NormalizeDisplayName entfernt Leerzeichen am Rand und prüft Länge und erlaubte Zeichen.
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
