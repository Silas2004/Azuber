package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// userCols: Spalten, die in domain.User landen.
const userCols = `id, display_name, push_enabled`

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var u domain.User
	err := s.get(ctx, &u, `SELECT `+userCols+` FROM users WHERE id = $1`, id)
	return u, err
}

// CreateUser legt einen Nutzer ohne Namen an, den wählt er nach dem ersten Login.
func (s *Store) CreateUser(ctx context.Context) (domain.User, error) {
	var u domain.User
	err := s.get(ctx, &u, `INSERT INTO users DEFAULT VALUES RETURNING `+userCols)
	return u, err
}

// SetDisplayName: Name ist case-insensitive eindeutig (Index users_display_name_uq).
func (s *Store) SetDisplayName(ctx context.Context, id uuid.UUID, name string) error {
	err := s.execOne(ctx, `UPDATE users SET display_name = $2 WHERE id = $1`, id, name)
	if isUniqueViolation(err) {
		return domain.ErrDisplayNameTaken
	}
	return err
}

func (s *Store) SetPushEnabled(ctx context.Context, id uuid.UUID, enabled bool) error {
	return s.execOne(ctx, `UPDATE users SET push_enabled = $2 WHERE id = $1`, id, enabled)
}

// CountUsers zählt nur Nutzer, die die Registrierung abgeschlossen haben.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.get(ctx, &n, `SELECT count(*) FROM users WHERE display_name <> ''`)
	return n, err
}

// DeleteUser löscht den Nutzer mit allen Daten. Autos, Fahrten, Teilnahmen, Bewertungen,
// Sessions usw. hängen per ON DELETE CASCADE dran. Die Strecken (enthalten Adressen) werden
// danach extra gelöscht, weil sie nur über die Fahrten mit dem Nutzer verbunden sind.
// Muss in einer Transaktion laufen.
func (s *Store) DeleteUser(ctx context.Context, id uuid.UUID) error {
	var routeIDs []string
	if err := s.sel(ctx, &routeIDs, `
		SELECT r.route_id::text FROM rides r JOIN vehicles v ON v.id = r.vehicle_id WHERE v.owner_id = $1
		UNION
		SELECT se.route_id::text FROM series se JOIN vehicles v ON v.id = se.vehicle_id WHERE v.owner_id = $1`,
		id); err != nil {
		return err
	}
	if err := s.execOne(ctx, `DELETE FROM users WHERE id = $1`, id); err != nil {
		return err
	}
	if len(routeIDs) == 0 {
		return nil
	}
	_, err := s.exec(ctx, `DELETE FROM routes WHERE id = ANY($1::uuid[])`, routeIDs)
	return err
}

// --- External Logins ---

func (s *Store) ExternalLogin(ctx context.Context, issuer, subject string) (domain.ExternalLogin, error) {
	var l domain.ExternalLogin
	err := s.get(ctx, &l,
		`SELECT user_id, issuer, subject, email FROM external_logins WHERE issuer = $1 AND subject = $2`,
		issuer, subject)
	return l, err
}

func (s *Store) CreateExternalLogin(ctx context.Context, l domain.ExternalLogin) error {
	_, err := s.exec(ctx,
		`INSERT INTO external_logins (user_id, issuer, subject, email) VALUES ($1, $2, $3, $4)`,
		l.UserID, l.Issuer, l.Subject, l.Email)
	return err
}

// UpdateLoginEmail hält die E-Mail aktuell, falls sie sich beim Provider geändert hat.
func (s *Store) UpdateLoginEmail(ctx context.Context, issuer, subject, email string) error {
	_, err := s.exec(ctx,
		`UPDATE external_logins SET email = $3 WHERE issuer = $1 AND subject = $2 AND email <> $3`,
		issuer, subject, email)
	return err
}

// --- Sessions ---

// CreateSession speichert nur den Hash des Tokens, nie das Token selbst.
func (s *Store) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash []byte) error {
	_, err := s.exec(ctx, `INSERT INTO sessions (user_id, token_hash) VALUES ($1, $2)`, userID, tokenHash)
	return err
}

func (s *Store) SessionByHash(ctx context.Context, hash []byte) (domain.Session, error) {
	var sess domain.Session
	err := s.get(ctx, &sess,
		`SELECT id, user_id, created_at, last_used_at FROM sessions WHERE token_hash = $1`, hash)
	return sess, err
}

func (s *Store) TouchSession(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := s.exec(ctx, `UPDATE sessions SET last_used_at = $2 WHERE id = $1`, id, at)
	return err
}

func (s *Store) DeleteSession(ctx context.Context, id uuid.UUID) error {
	_, err := s.exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	return err
}

// DeleteExpiredSessions räumt abgelaufene Sessions auf (läuft periodisch aus main).
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	return s.exec(ctx,
		`DELETE FROM sessions WHERE last_used_at < $1 OR created_at < $2`,
		now.Add(-domain.SessionIdleTimeout), now.Add(-domain.SessionAbsoluteTimeout))
}

// --- Push Tokens ---

// SavePushToken: Ein Gerät gehört immer dem zuletzt angemeldeten Nutzer.
func (s *Store) SavePushToken(ctx context.Context, userID uuid.UUID, token, platform string) error {
	_, err := s.exec(ctx, `
		INSERT INTO push_tokens (token, user_id, platform) VALUES ($1, $2, $3)
		ON CONFLICT (token) DO UPDATE SET user_id = EXCLUDED.user_id, platform = EXCLUDED.platform`,
		token, userID, platform)
	return err
}

func (s *Store) DeletePushToken(ctx context.Context, userID uuid.UUID, token string) error {
	_, err := s.exec(ctx, `DELETE FROM push_tokens WHERE token = $1 AND user_id = $2`, token, userID)
	return err
}

// DeletePushTokens entfernt Tokens, die Expo als ungültig gemeldet hat.
func (s *Store) DeletePushTokens(ctx context.Context, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}
	_, err := s.exec(ctx, `DELETE FROM push_tokens WHERE token = ANY($1)`, tokens)
	return err
}

// PushTokensFor liefert die Tokens aller Nutzer, die Push aktiviert haben.
func (s *Store) PushTokensFor(ctx context.Context, userIDs []uuid.UUID) ([]string, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var tokens []string
	err := s.sel(ctx, &tokens, `
		SELECT t.token FROM push_tokens t JOIN users u ON u.id = t.user_id
		WHERE u.push_enabled AND t.user_id = ANY($1)`, uuidStrings(userIDs))
	return tokens, err
}

// uuidStrings: pgx kann []uuid.UUID nicht direkt als Array übergeben, []string schon.
func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}
