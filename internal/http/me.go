package httpapi

// Profil, Statistik, Push-Tokens und Benachrichtigungen des angemeldeten Nutzers.

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/service"
)

type userDTO struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	PushEnabled bool      `json:"pushEnabled"`
}

func toUser(u domain.User) userDTO {
	return userDTO{ID: u.ID, DisplayName: u.DisplayName, PushEnabled: u.PushEnabled}
}

// statsDTO: Kennzahlen auf dem Profil-Screen.
type statsDTO struct {
	SharedRides      int     `json:"sharedRides"`
	SharedThisMonth  int     `json:"sharedThisMonth"`
	SavedCents       int     `json:"savedCents"`
	CO2SavedKg       float64 `json:"co2SavedKg"`
	CommunityMembers int     `json:"communityMembers"`
}

func toStats(s domain.Stats) statsDTO {
	return statsDTO{
		SharedRides: s.SharedRides, SharedThisMonth: s.SharedThisMonth, SavedCents: s.SavedCents,
		CO2SavedKg: round1(s.CO2SavedKg), CommunityMembers: s.CommunityMembers,
	}
}

// notificationDTO: Eintrag in der Glocke.
type notificationDTO struct {
	ID        uuid.UUID               `json:"id"`
	Kind      domain.NotificationKind `json:"kind"`
	Title     string                  `json:"title"`
	Body      string                  `json:"body"`
	RideID    *uuid.UUID              `json:"rideId"`
	CreatedAt time.Time               `json:"createdAt"`
	Read      bool                    `json:"read"`
}

func toNotification(n domain.Notification) notificationDTO {
	return notificationDTO{
		ID: n.ID, Kind: n.Kind, Title: n.Title, Body: n.Body,
		RideID:    ptr(n.RideID.UUID, n.RideID.Valid),
		CreatedAt: n.CreatedAt, Read: n.ReadAt.Valid,
	}
}

// ---------- Handler ----------

func (h *Handler) getMe(r *http.Request) (any, error) {
	u, err := h.users.Me(r.Context(), me(r))
	return toUser(u), err
}

// patchMe ändert nur die mitgeschickten Felder (fehlt = unverändert).
func (h *Handler) patchMe(r *http.Request) (any, error) {
	in, err := decode[struct {
		DisplayName *string `json:"displayName"`
		PushEnabled *bool   `json:"pushEnabled"`
	}](r)
	if err != nil {
		return nil, err
	}
	u, err := h.users.UpdateProfile(r.Context(), me(r), service.ProfileUpdate(in))
	return toUser(u), err
}

// deleteMe löscht das Konto mit allen Daten (DSGVO Art. 17).
func (h *Handler) deleteMe(r *http.Request) error {
	return h.users.DeleteAccount(r.Context(), me(r))
}

func (h *Handler) stats(r *http.Request) (any, error) {
	s, err := h.users.Stats(r.Context(), me(r))
	return toStats(s), err
}

// addPushToken registriert das Expo-Push-Token des Geräts.
func (h *Handler) addPushToken(r *http.Request) error {
	in, err := decode[struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}](r)
	if err != nil {
		return err
	}
	return h.users.RegisterPushToken(r.Context(), me(r), in.Token, in.Platform)
}

func (h *Handler) removePushToken(r *http.Request) error {
	in, err := decode[struct {
		Token string `json:"token"`
	}](r)
	if err != nil {
		return err
	}
	return h.users.RemovePushToken(r.Context(), me(r), in.Token)
}

// notifications liefert die letzten Benachrichtigungen und die Zahl der ungelesenen.
func (h *Handler) notifications(r *http.Request) (any, error) {
	list, unread, err := h.users.Notifications(r.Context(), me(r))
	return map[string]any{"items": mapSlice(list, toNotification), "unread": unread}, err
}

func (h *Handler) readNotifications(r *http.Request) error {
	return h.users.MarkNotificationsRead(r.Context(), me(r))
}
