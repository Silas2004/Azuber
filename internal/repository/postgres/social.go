package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// --- Bewertungen ---

// CreateRating speichert eine Bewertung. Der Primärschlüssel (ride_id, rater_id)
// verhindert doppelte Bewertungen, das wird zu ErrAlreadyRated.
func (s *Store) CreateRating(ctx context.Context, r domain.Rating) error {
	_, err := s.exec(ctx, `
		INSERT INTO ratings (ride_id, rater_id, ratee_id, stars, comment) VALUES ($1, $2, $3, $4, $5)`,
		r.RideID, r.RaterID, r.RateeID, r.Stars, r.Comment)
	if isUniqueViolation(err) {
		return domain.ErrAlreadyRated
	}
	return err
}

// --- Benachrichtigungen ---

func (s *Store) CreateNotification(ctx context.Context, n domain.Notification) error {
	_, err := s.exec(ctx, `
		INSERT INTO notifications (user_id, kind, title, body, ride_id) VALUES ($1, $2, $3, $4, $5)`,
		n.UserID, n.Kind, n.Title, n.Body, n.RideID)
	return err
}

// Notifications liefert die neuesten Benachrichtigungen zuerst.
func (s *Store) Notifications(ctx context.Context, userID uuid.UUID, limit int) ([]domain.Notification, error) {
	out := []domain.Notification{}
	err := s.sel(ctx, &out, `
		SELECT id, user_id, kind, title, body, ride_id, created_at, read_at
		FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	return out, err
}

// UnreadNotifications zählt für das Badge an der Glocke.
func (s *Store) UnreadNotifications(ctx context.Context, userID uuid.UUID) (int, error) {
	var n int
	err := s.get(ctx, &n, `SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID)
	return n, err
}

func (s *Store) MarkNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	_, err := s.exec(ctx, `UPDATE notifications SET read_at = now() WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}

// DeleteNotificationsBefore räumt alte Benachrichtigungen auf (läuft periodisch aus main).
func (s *Store) DeleteNotificationsBefore(ctx context.Context, before time.Time) (int64, error) {
	return s.exec(ctx, `DELETE FROM notifications WHERE created_at < $1`, before)
}
