// Package routes berechnet Distanz und Fahrzeit über die Google Routes API.
package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Silas2004/Azuber/internal/domain"
)

type Estimate struct {
	DistanceM int
	DurationS int
}

// Estimator berechnet Distanz und Fahrzeit zwischen zwei Adressen.
type Estimator interface {
	Estimate(ctx context.Context, origin, destination string) (Estimate, error)
}

type Google struct {
	key    string
	client *http.Client
}

func NewGoogle(key string) *Google {
	return &Google{key: key, client: &http.Client{Timeout: 8 * time.Second}}
}

// Estimate fragt die schnellste Autoroute ab. Wir lassen uns nur Distanz und Dauer liefern
// (FieldMask), das hält die Antwort klein und die Kosten niedrig.
func (g *Google) Estimate(ctx context.Context, origin, destination string) (Estimate, error) {
	body, _ := json.Marshal(map[string]any{
		"origin":       map[string]string{"address": origin},
		"destination":  map[string]string{"address": destination},
		"travelMode":   "DRIVE",
		"languageCode": "de-DE",
		"regionCode":   "de",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://routes.googleapis.com/directions/v2:computeRoutes", bytes.NewReader(body))
	if err != nil {
		return Estimate{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", g.key)
	req.Header.Set("X-Goog-FieldMask", "routes.distanceMeters,routes.duration")

	res, err := g.client.Do(req)
	if err != nil {
		return Estimate{}, fmt.Errorf("%w: %v", domain.ErrRoutingFailed, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Estimate{}, fmt.Errorf("%w: status %d", domain.ErrRoutingFailed, res.StatusCode)
	}
	var out struct {
		Routes []struct {
			DistanceMeters int    `json:"distanceMeters"`
			Duration       string `json:"duration"` // z. B. "1234s"
		} `json:"routes"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return Estimate{}, fmt.Errorf("%w: %v", domain.ErrRoutingFailed, err)
	}
	if len(out.Routes) == 0 {
		return Estimate{}, fmt.Errorf("%w: keine Route gefunden", domain.ErrRoutingFailed)
	}
	secs, err := strconv.Atoi(strings.TrimSuffix(out.Routes[0].Duration, "s"))
	if err != nil || secs <= 0 || out.Routes[0].DistanceMeters <= 0 {
		return Estimate{}, fmt.Errorf("%w: ungültige Antwort", domain.ErrRoutingFailed)
	}
	return Estimate{DistanceM: out.Routes[0].DistanceMeters, DurationS: secs}, nil
}

// Fixed liefert feste Werte, wenn kein API-Key gesetzt ist (nur für lokale Entwicklung).
type Fixed struct{ Log *slog.Logger }

func (f Fixed) Estimate(context.Context, string, string) (Estimate, error) {
	f.Log.Warn("GOOGLE_ROUTES_API_KEY fehlt, nutze feste Beispielwerte (12 km / 25 min)")
	return Estimate{DistanceM: 12000, DurationS: 25 * 60}, nil
}
