package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/adapter/push"
	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
)

// Users: Profil, Push-Tokens, Statistik und Benachrichtigungen des angemeldeten Nutzers.
type Users struct {
	store    *postgres.Store
	prices   domain.FuelPrices
	notifier *Notifier
}

func NewUsers(store *postgres.Store, prices domain.FuelPrices, n *Notifier) *Users {
	return &Users{store: store, prices: prices, notifier: n}
}

func (s *Users) Me(ctx context.Context, me uuid.UUID) (domain.User, error) {
	return s.store.UserByID(ctx, me)
}

// ProfileUpdate: nil = Feld nicht ändern.
type ProfileUpdate struct {
	DisplayName *string
	PushEnabled *bool
}

// UpdateProfile ändert Name und/oder Push-Einstellung in einer Transaktion.
func (s *Users) UpdateProfile(ctx context.Context, me uuid.UUID, in ProfileUpdate) (domain.User, error) {
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		if in.DisplayName != nil {
			name, err := domain.NormalizeDisplayName(*in.DisplayName)
			if err != nil {
				return err
			}
			if err := tx.SetDisplayName(ctx, me, name); err != nil {
				return err
			}
		}
		if in.PushEnabled != nil {
			return tx.SetPushEnabled(ctx, me, *in.PushEnabled)
		}
		return nil
	})
	if err != nil {
		return domain.User{}, err
	}
	return s.store.UserByID(ctx, me)
}

// DeleteAccount löscht das Konto mit allen Daten (DSGVO Art. 17). Wer bei einer noch
// geplanten Fahrt betroffen ist, wird vorher benachrichtigt: Mitfahrer, wenn ihr Fahrer
// das Konto löscht, und Fahrer, wenn ein Mitfahrer wegfällt.
func (s *Users) DeleteAccount(ctx context.Context, me uuid.UUID) error {
	var name string
	var passengers, drivers []uuid.UUID
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		u, err := tx.UserByID(ctx, me)
		if err != nil {
			return err
		}
		name = u.DisplayName
		if passengers, err = tx.UpcomingPassengersOf(ctx, me); err != nil {
			return err
		}
		if drivers, err = tx.UpcomingDriversOf(ctx, me); err != nil {
			return err
		}
		return tx.DeleteUser(ctx, me)
	})
	if err != nil {
		return err
	}
	if name == "" {
		name = "Ein Nutzer"
	}
	// Ohne RideID: Die Fahrten des gelöschten Nutzers gibt es nicht mehr.
	s.notifier.Notify(ctx, passengers, Notice{
		Kind: domain.NotifyRideCancelled, Title: "Fahrten abgesagt",
		Body: name + " hat das Konto gelöscht. Die geplanten Fahrten finden nicht statt.",
	})
	s.notifier.Notify(ctx, drivers, Notice{
		Kind: domain.NotifySeatCancelled, Title: "Mitfahrer abgemeldet",
		Body: name + " hat das Konto gelöscht und fährt nicht mehr mit.",
	})
	return nil
}

// RegisterPushToken speichert das Expo-Token eines Geräts.
func (s *Users) RegisterPushToken(ctx context.Context, me uuid.UUID, token, platform string) error {
	if !push.IsExpoToken(token) {
		return domain.Invalid("token", "Kein gültiger Expo-Push-Token")
	}
	if platform != "ios" && platform != "android" && platform != "web" {
		return domain.Invalid("platform", "ios, android oder web")
	}
	return s.store.SavePushToken(ctx, me, token, platform)
}

func (s *Users) RemovePushToken(ctx context.Context, me uuid.UUID, token string) error {
	return s.store.DeletePushToken(ctx, me, token)
}

// Stats berechnet die Profil-Kennzahlen aus allen vergangenen Fahrten.
func (s *Users) Stats(ctx context.Context, me uuid.UUID) (domain.Stats, error) {
	rides, err := s.store.PastRidesFor(ctx, me)
	if err != nil {
		return domain.Stats{}, err
	}
	st := domain.ComputeStats(rides, s.prices, time.Now().In(domain.Berlin))
	st.CommunityMembers, err = s.store.CountUsers(ctx)
	return st, err
}

// Notifications: die letzten 50 und die Zahl der ungelesenen.
func (s *Users) Notifications(ctx context.Context, me uuid.UUID) ([]domain.Notification, int, error) {
	list, err := s.store.Notifications(ctx, me, 50)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.store.UnreadNotifications(ctx, me)
	return list, unread, err
}

func (s *Users) MarkNotificationsRead(ctx context.Context, me uuid.UUID) error {
	return s.store.MarkNotificationsRead(ctx, me)
}
