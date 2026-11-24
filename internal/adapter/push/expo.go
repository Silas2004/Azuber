// Package push verschickt Push-Nachrichten über den Expo Push Service (APNs + FCM in einem).
package push

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Message struct {
	To    string            `json:"to"`
	Title string            `json:"title"`
	Body  string            `json:"body"`
	Data  map[string]string `json:"data,omitempty"`
	Sound string            `json:"sound,omitempty"`
}

// Sender verschickt Push-Nachrichten und meldet ungültige Tokens zurück (zum Löschen).
type Sender interface {
	Send(ctx context.Context, msgs []Message) (invalid []string, err error)
}

type Expo struct {
	accessToken string
	client      *http.Client
}

func NewExpo(accessToken string) *Expo {
	return &Expo{accessToken: accessToken, client: &http.Client{Timeout: 10 * time.Second}}
}

// IsExpoToken prüft grob das Format, bevor wir ein Token speichern.
func IsExpoToken(t string) bool {
	return (strings.HasPrefix(t, "ExponentPushToken[") || strings.HasPrefix(t, "ExpoPushToken[")) &&
		strings.HasSuffix(t, "]") && len(t) < 200
}

const batchSize = 100 // Expo Request Limit

// Send verschickt in Paketen zu je 100 Nachrichten.
func (e *Expo) Send(ctx context.Context, msgs []Message) ([]string, error) {
	var invalid []string
	for start := 0; start < len(msgs); start += batchSize {
		batch := msgs[start:min(start+batchSize, len(msgs))]
		bad, err := e.send(ctx, batch)
		invalid = append(invalid, bad...)
		if err != nil {
			return invalid, err
		}
	}
	return invalid, nil
}

func (e *Expo) send(ctx context.Context, batch []Message) ([]string, error) {
	body, err := json.Marshal(batch)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://exp.host/--/api/v2/push/send", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if e.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+e.accessToken)
	}
	res, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("expo push: status %d", res.StatusCode)
	}
	var out struct {
		Data []struct {
			Status  string `json:"status"`
			Details struct {
				Error string `json:"error"`
			} `json:"details"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, err
	}
	var invalid []string
	for i, t := range out.Data {
		if i < len(batch) && t.Status == "error" && t.Details.Error == "DeviceNotRegistered" {
			invalid = append(invalid, batch[i].To)
		}
	}
	return invalid, nil
}
