package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/adapter/push"
	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
)

// Notifier speichert Benachrichtigungen (Glocke in der UI) und verschickt sie als Push.
type Notifier struct {
	store *postgres.Store
	push  push.Sender
	log   *slog.Logger
	wg    sync.WaitGroup // laufende Push-Versände, damit Shutdown sie abwarten kann
}

func NewNotifier(store *postgres.Store, sender push.Sender, log *slog.Logger) *Notifier {
	return &Notifier{store: store, push: sender, log: log}
}

type Notice struct {
	Kind   domain.NotificationKind
	Title  string
	Body   string
	RideID uuid.UUID
}

// Notify blockiert nur für das Speichern. Push läuft im Hintergrund und darf fehlschlagen.
func (n *Notifier) Notify(ctx context.Context, to []uuid.UUID, msg Notice) {
	if len(to) == 0 {
		return
	}
	for _, uid := range to {
		err := n.store.CreateNotification(ctx, domain.Notification{
			UserID: uid, Kind: msg.Kind, Title: msg.Title, Body: msg.Body,
			RideID: uuid.NullUUID{UUID: msg.RideID, Valid: msg.RideID != uuid.Nil},
		})
		if err != nil {
			n.log.Error("notification speichern", "err", err, "user", uid)
		}
	}

	bg, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	n.wg.Go(func() {
		defer cancel()
		tokens, err := n.store.PushTokensFor(bg, to)
		if err != nil || len(tokens) == 0 {
			if err != nil {
				n.log.Error("push tokens laden", "err", err)
			}
			return
		}
		msgs := make([]push.Message, len(tokens))
		for i, t := range tokens {
			msgs[i] = push.Message{
				To: t, Title: msg.Title, Body: msg.Body, Sound: "default",
				Data: map[string]string{"kind": string(msg.Kind), "rideId": msg.RideID.String()},
			}
		}
		invalid, err := n.push.Send(bg, msgs)
		if err != nil {
			n.log.Warn("push senden", "err", err)
		}
		if err := n.store.DeletePushTokens(bg, invalid); err != nil {
			n.log.Error("ungültige push tokens löschen", "err", err)
		}
	})
}

// Wait blockiert, bis alle laufenden Push-Versände fertig sind (beim Herunterfahren).
func (n *Notifier) Wait() { n.wg.Wait() }
