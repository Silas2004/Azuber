package routes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Suggester liefert Adressvorschläge für ein Eingabefeld (Autovervollständigung).
type Suggester interface {
	Suggest(ctx context.Context, input string) ([]string, error)
}

// Paderborn als Mittelpunkt: Vorschläge aus der Nähe kommen zuerst, statt irgendeines
// gleichnamigen Wegs in Deutschland.
const (
	biasLat    = 51.7189
	biasLng    = 8.7575
	biasRadius = 50000.0 // Meter, Maximum der API
)

// Suggest nutzt Places Autocomplete (New). Der Key braucht dafür zusätzlich "Places API (New)".
func (g *Google) Suggest(ctx context.Context, input string) ([]string, error) {
	body, _ := json.Marshal(map[string]any{
		"input":               input,
		"languageCode":        "de",
		"includedRegionCodes": []string{"de"},
		"locationBias": map[string]any{
			"circle": map[string]any{
				"center": map[string]float64{"latitude": biasLat, "longitude": biasLng},
				"radius": biasRadius,
			},
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://places.googleapis.com/v1/places:autocomplete", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", g.key)
	req.Header.Set("X-Goog-FieldMask", "suggestions.placePrediction.text.text")

	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("places: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("places: status %d", res.StatusCode)
	}
	var out struct {
		Suggestions []struct {
			PlacePrediction struct {
				Text struct {
					Text string `json:"text"`
				} `json:"text"`
			} `json:"placePrediction"`
		} `json:"suggestions"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("places: %w", err)
	}
	list := make([]string, 0, len(out.Suggestions))
	for _, s := range out.Suggestions {
		// ", Deutschland" bringt nichts (wir suchen nur in DE) und stört die Teiltext-Suche
		// nach Fahrten: "Paderborn, Deutschland" fände sonst "Paderborn-Elsen, Deutschland" nicht.
		if t := strings.TrimSuffix(s.PlacePrediction.Text.Text, ", Deutschland"); t != "" {
			list = append(list, t)
		}
	}
	return list, nil
}

// Suggest ohne API-Key: keine Vorschläge, das Feld bleibt ein normales Textfeld.
func (Fixed) Suggest(context.Context, string) ([]string, error) { return []string{}, nil }
