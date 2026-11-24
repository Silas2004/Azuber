// Package oidc prüft Microsoft-ID-Tokens (Entra ID) gegen die JWKS des Providers.
package oidc

import (
	"context"
	"fmt"
	"slices"
	"strings"

	gooidc "github.com/coreos/go-oidc/v3/oidc"

	"github.com/Silas2004/Azuber/internal/domain"
)

func issuerURL(tenant string) string {
	return "https://login.microsoftonline.com/" + tenant + "/v2.0"
}

// Microsoft prüft Signatur, Ablauf und Audience des ID-Tokens.
type Microsoft struct {
	verifier       *gooidc.IDTokenVerifier
	multiTenant    bool     // "common"/"organizations": Issuer hängt vom Tenant des Tokens ab
	allowedTenants []string // leer = alle Tenants
}

// NewMicrosoft: allowedTenants begrenzt bei Multi-Tenant, aus welchen Tenants Konten kommen dürfen.
func NewMicrosoft(ctx context.Context, tenant, clientID string, allowedTenants []string) (*Microsoft, error) {
	multi := tenant == "common" || tenant == "organizations"
	if multi {
		ctx = gooidc.InsecureIssuerURLContext(ctx, issuerURL("{tenantid}"))
	}
	provider, err := gooidc.NewProvider(ctx, issuerURL(tenant))
	if err != nil {
		return nil, fmt.Errorf("oidc discovery: %w", err)
	}
	return &Microsoft{
		// Bei Multi-Tenant prüfen wir den Issuer selbst (siehe Verify).
		verifier:       provider.Verifier(&gooidc.Config{ClientID: clientID, SkipIssuerCheck: multi}),
		multiTenant:    multi,
		allowedTenants: allowedTenants,
	}, nil
}

type claims struct {
	TenantID          string `json:"tid"`
	Email             string `json:"email"`
	PreferredUsername string `json:"preferred_username"`
}

// Verify prüft das Token und liefert Issuer, Subject und E-Mail.
func (m *Microsoft) Verify(ctx context.Context, rawIDToken string) (domain.Identity, error) {
	tok, err := m.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return unauthorized(err)
	}
	var c claims
	if err := tok.Claims(&c); err != nil {
		return unauthorized(err)
	}
	if m.multiTenant && tok.Issuer != issuerURL(c.TenantID) {
		return unauthorized(fmt.Errorf("unexpected issuer %q", tok.Issuer))
	}
	if len(m.allowedTenants) > 0 && !slices.Contains(m.allowedTenants, c.TenantID) {
		return domain.Identity{}, fmt.Errorf("%w: tenant %q", domain.ErrAccessDenied, c.TenantID)
	}
	email := c.Email
	if email == "" {
		email = c.PreferredUsername // bei Entra-Konten meist die UPN = Mailadresse
	}
	return domain.Identity{
		Issuer:  tok.Issuer,
		Subject: tok.Subject,
		Email:   strings.ToLower(strings.TrimSpace(email)),
	}, nil
}

func unauthorized(err error) (domain.Identity, error) {
	return domain.Identity{}, fmt.Errorf("%w: %v", domain.ErrUnauthorized, err)
}
