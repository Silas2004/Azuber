package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/Silas2004/Azuber/internal/domain"
)

// Config kommt komplett aus Umgebungsvariablen (siehe .env.example).
type Config struct {
	Port        string
	DatabaseURL string

	MicrosoftClientID   string
	MicrosoftTenantID   string
	AllowedTenantIDs    []string // nur bei Multi-Tenant: erlaubte Microsoft-Tenants (Claim "tid")
	AllowedEmailDomains []string

	GoogleRoutesAPIKey string
	ExpoAccessToken    string

	CORSOrigins []string
	DevLogin    bool
	// ClientIPHeader: Header, in den der Proxy die echte Client-IP schreibt (fürs Rate Limit).
	// Leer = direkt erreichbar, dann zählt die IP der Verbindung.
	ClientIPHeader string

	FuelPrices domain.FuelPrices
}

// Load liest die Konfiguration und prüft Pflichtwerte.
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
	// Nur Header, die der Proxy immer überschreibt. Andere (z. B. X-Forwarded-For) kann der
	// Client selbst mitschicken und so das Rate Limit umgehen.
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
	// Schutz gegen versehentliches DEV_LOGIN in Produktion: Mit Dev-Login kann sich jeder
	// unter beliebigem Namen anmelden. Beides zusammen ist immer ein Konfigurationsfehler.
	if c.MicrosoftClientID != "" && c.DevLogin {
		return c, errors.New("DEV_LOGIN=true ist zusammen mit MICROSOFT_CLIENT_ID nicht erlaubt")
	}
	// Bei Multi-Tenant ist das E-Mail-Claim nicht verifiziert: Ein fremder Tenant kann sich jede
	// Adresse eintragen. Die Domain-Prüfung allein schützt dann nicht, der Tenant muss mitgeprüft werden.
	if c.MultiTenant() && len(c.AllowedEmailDomains) > 0 && len(c.AllowedTenantIDs) == 0 {
		return c, errors.New("ALLOWED_EMAIL_DOMAINS braucht bei MICROSOFT_TENANT_ID=" + c.MicrosoftTenantID +
			" auch MICROSOFT_ALLOWED_TENANT_IDS (oder MICROSOFT_TENANT_ID auf die Schul-Tenant-ID setzen)")
	}
	return c, nil
}

// MultiTenant: Anmeldung mit Konten aus beliebigen Microsoft-Tenants.
func (c Config) MultiTenant() bool {
	return c.MicrosoftTenantID == "common" || c.MicrosoftTenantID == "organizations"
}

// env liefert die Variable key oder def, wenn sie leer ist.
func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// list zerlegt eine kommagetrennte Liste und ignoriert leere Einträge.
func list(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
