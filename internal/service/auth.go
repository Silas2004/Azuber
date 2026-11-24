package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
)

// IDTokenVerifier prüft ein ID-Token des Identity Providers (Microsoft, siehe adapter/oidc).
type IDTokenVerifier interface {
	Verify(ctx context.Context, rawIDToken string) (domain.Identity, error)
}

// Auth: Anmeldung über Microsoft und eigene Session-Tokens.
type Auth struct {
	store          *postgres.Store
	verifier       IDTokenVerifier // nil, wenn nur Dev-Login aktiv ist
	allowedDomains []string
	now            func() time.Time
}

func NewAuth(store *postgres.Store, verifier IDTokenVerifier, allowedDomains []string) *Auth {
	return &Auth{store: store, verifier: verifier, allowedDomains: allowedDomains, now: time.Now}
}

// Login prüft das Microsoft-ID-Token und gibt ein neues Session-Token zurück.
func (a *Auth) Login(ctx context.Context, rawIDToken string) (string, domain.User, error) {
	if a.verifier == nil {
		return "", domain.User{}, domain.ErrUnauthorized
	}
	id, err := a.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return "", domain.User{}, err
	}
	return a.loginIdentity(ctx, id)
}

// DevLogin meldet ohne Identity Provider an. Nur aktiv, wenn DEV_LOGIN=true.
func (a *Auth) DevLogin(ctx context.Context, name string) (string, domain.User, error) {
	name, err := domain.NormalizeDisplayName(name)
	if err != nil {
		return "", domain.User{}, err
	}
	token, user, err := a.loginIdentity(ctx, domain.Identity{
		Issuer: "dev", Subject: strings.ToLower(name), Email: strings.ToLower(name) + "@dev.local",
	})
	if err != nil || user.HasDisplayName() {
		return token, user, err
	}
	if err := a.store.SetDisplayName(ctx, user.ID, name); err != nil {
		return "", domain.User{}, err
	}
	user.DisplayName = name
	return token, user, nil
}

// loginIdentity findet oder erstellt den Nutzer zur Identität und legt eine neue Session an.
func (a *Auth) loginIdentity(ctx context.Context, id domain.Identity) (string, domain.User, error) {
	if id.Issuer != "dev" && !a.emailAllowed(id.Email) {
		return "", domain.User{}, domain.ErrAccessDenied
	}
	var user domain.User
	token, hash, err := newToken()
	if err != nil {
		return "", user, err
	}
	err = a.store.InTx(ctx, func(tx *postgres.Store) error {
		login, err := tx.ExternalLogin(ctx, id.Issuer, id.Subject)
		switch {
		case errors.Is(err, domain.ErrNotFound):
			if user, err = tx.CreateUser(ctx); err != nil {
				return err
			}
			if err := tx.CreateExternalLogin(ctx, domain.ExternalLogin{
				UserID: user.ID, Issuer: id.Issuer, Subject: id.Subject, Email: id.Email,
			}); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if err := tx.UpdateLoginEmail(ctx, id.Issuer, id.Subject, id.Email); err != nil {
				return err
			}
			if user, err = tx.UserByID(ctx, login.UserID); err != nil {
				return err
			}
		}
		return tx.CreateSession(ctx, user.ID, hash)
	})
	return token, user, err
}

// emailAllowed: Leere Liste = alle Domains erlaubt.
func (a *Auth) emailAllowed(email string) bool {
	if len(a.allowedDomains) == 0 {
		return true
	}
	for _, d := range a.allowedDomains {
		if strings.HasSuffix(email, "@"+strings.ToLower(d)) {
			return true
		}
	}
	return false
}

// Authenticate prüft ein Session-Token und gibt die User-ID zurück.
func (a *Auth) Authenticate(ctx context.Context, token string) (uuid.UUID, error) {
	sess, err := a.store.SessionByHash(ctx, hashToken(token))
	if errors.Is(err, domain.ErrNotFound) {
		return uuid.Nil, domain.ErrUnauthorized
	}
	if err != nil {
		return uuid.Nil, err
	}
	now := a.now()
	if sess.IsExpired(now) {
		_ = a.store.DeleteSession(ctx, sess.ID)
		return uuid.Nil, domain.ErrUnauthorized
	}
	// Nicht bei jedem Request schreiben, einmal pro Minute reicht für den Idle-Timeout.
	if now.Sub(sess.LastUsedAt) > time.Minute {
		_ = a.store.TouchSession(ctx, sess.ID, now)
	}
	return sess.UserID, nil
}

func (a *Auth) Logout(ctx context.Context, token string) error {
	sess, err := a.store.SessionByHash(ctx, hashToken(token))
	if err != nil {
		return nil // schon abgemeldet
	}
	return a.store.DeleteSession(ctx, sess.ID)
}

// newToken erzeugt ein zufälliges Session-Token (32 Byte) und seinen Hash für die DB.
func newToken() (string, []byte, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	t := base64.RawURLEncoding.EncodeToString(b)
	return t, hashToken(t), nil
}

func hashToken(t string) []byte {
	h := sha256.Sum256([]byte(t))
	return h[:]
}
