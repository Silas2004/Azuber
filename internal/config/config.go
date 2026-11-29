package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/Silas2004/Azuber/internal/domain"
)

type Config struct {
	Port        string
	DatabaseURL string

	MicrosoftClientID   string
	MicrosoftTenantID   string
	AllowedTenantIDs    []string // nur bei Multi-Tenant: erlaubte Microsoft-Tenants (Claim "tid")
	AllowedEmailDomains []string

	GoogleRoutesAPIKey string
	ExpoAccessToken    string

	CORSOrigins    []string
	DevLogin       bool
	ClientIPHeader string

	FuelPrices domain.FuelPrices
}

func Load() (Config, error) {
	c := Config{
		Port:                env("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		MicrosoftClientID:   os.Getenv("MICROSOFT_CLIENT_ID"),
		MicrosoftTenantID:   env("MICROSOFT_TENANT_ID", "organizations"),
		AllowedTenantIDs:    list(os.Getenv("MICROSOFT_ALLOWED_TENANT_IDS")),
		AllowedEmailDomains: list(os.Getenv("ALLOWED_EMAIL_DOMAINS")),
		GoogleRoutesAPIKey:  os.Getenv("GOOGLE_ROUTES_API_KEY"),
		ExpoAccessToken:     os.Getenv("EXPO_ACCESS_TOKEN"),
		CORSOrigins:         list(env("CORS_ORIGINS", "http://localhost:8081")),
		DevLogin:            os.Getenv("DEV_LOGIN") == "true",
		FuelPrices:          domain.FuelPrices{},
	}
	// Andere Header könnte der Client selbst setzen und so das Rate Limit umgehen.
	switch c.ClientIPHeader = os.Getenv("CLIENT_IP_HEADER"); c.ClientIPHeader {
	case "", "CF-Connecting-IP", "X-Real-IP":
	default:
		return c, errors.New("CLIENT_IP_HEADER: nur CF-Connecting-IP (Cloudflare) oder X-Real-IP (nginx)")
	}

	for f, def := range domain.DefaultFuelPrices {
		key := "FUEL_PRICE_" + strings.ToUpper(string(f))
		p, err := strconv.ParseFloat(env(key, strconv.FormatFloat(def, 'f', -1, 64)), 64)
		if err != nil {
			return c, errors.New(key + " ist keine Zahl")
		}
		c.FuelPrices[f] = p
	}

	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL fehlt")
	}
	if c.MicrosoftClientID == "" && !c.DevLogin {
		return c, errors.New("MICROSOFT_CLIENT_ID fehlt (oder DEV_LOGIN=true für lokale Tests)")
	}
	// Mit Dev-Login kann sich jeder unter beliebigem Namen anmelden.
	if c.MicrosoftClientID != "" && c.DevLogin {
		return c, errors.New("DEV_LOGIN=true ist zusammen mit MICROSOFT_CLIENT_ID nicht erlaubt")
	}
	// Bei Multi-Tenant ist die E-Mail fälschbar, darum muss auch der Tenant geprüft werden.
	if c.MultiTenant() && len(c.AllowedEmailDomains) > 0 && len(c.AllowedTenantIDs) == 0 {
		return c, errors.New("ALLOWED_EMAIL_DOMAINS braucht bei MICROSOFT_TENANT_ID=" + c.MicrosoftTenantID +
			" auch MICROSOFT_ALLOWED_TENANT_IDS (oder MICROSOFT_TENANT_ID auf die Schul-Tenant-ID setzen)")
	}
	return c, nil
}

func (c Config) MultiTenant() bool {
	return c.MicrosoftTenantID == "common" || c.MicrosoftTenantID == "organizations"
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func list(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
