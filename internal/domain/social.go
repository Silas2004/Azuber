package domain

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Rating struct {
	RideID  uuid.UUID `db:"ride_id"`
	RaterID uuid.UUID `db:"rater_id"`
	RateeID uuid.UUID `db:"ratee_id"`
	Stars   int       `db:"stars"`
	Comment string    `db:"comment"`
}

type NotificationKind string

const (
	NotifySeatRequested NotificationKind = "seat_requested"
	NotifySeatConfirmed NotificationKind = "seat_confirmed"
	NotifySeatDeclined  NotificationKind = "seat_declined"
	NotifySeatCancelled NotificationKind = "seat_cancelled"
	NotifyRideCancelled NotificationKind = "ride_cancelled"
	NotifyRideChanged   NotificationKind = "ride_changed"
)

type Notification struct {
	ID        uuid.UUID        `db:"id"`
	UserID    uuid.UUID        `db:"user_id"`
	Kind      NotificationKind `db:"kind"`
	Title     string           `db:"title"`
	Body      string           `db:"body"`
	RideID    uuid.NullUUID    `db:"ride_id"`
	CreatedAt time.Time        `db:"created_at"`
	ReadAt    sql.NullTime     `db:"read_at"`
}

type Stats struct {
	SharedRides      int
	SharedThisMonth  int
	SavedCents       int
	CO2SavedKg       float64
	CommunityMembers int
}

type PastRide struct {
	ArrivalAt    time.Time `db:"arrival_at"`
	DistanceM    int       `db:"distance_m"`
	Consumption  float64   `db:"consumption"`
	FuelType     FuelType  `db:"fuel_type"`
	SeatsOffered int       `db:"seats_offered"`
	Passengers   int       `db:"passengers"`
	AsDriver     bool      `db:"as_driver"`
}

// ComputeStats zählt nur Fahrten mit Mitfahrern.
// Fahrer sparen die Anteile der Mitfahrer, Mitfahrer die Differenz zum Alleinfahren.
func ComputeStats(rides []PastRide, prices FuelPrices, now time.Time) Stats {
	var s Stats
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	for _, r := range rides {
		if r.Passengers == 0 {
			continue
		}
		s.SharedRides++
		if !r.ArrivalAt.Before(monthStart) {
			s.SharedThisMonth++
		}
		total := TripCostCents(r.DistanceM, r.Consumption, prices.For(r.FuelType))
		share := SplitCents(total, r.SeatsOffered+1)
		if r.AsDriver {
			s.SavedCents += share * r.Passengers
			s.CO2SavedKg += CO2SavedKg(r.DistanceM) * float64(r.Passengers)
		} else {
			s.SavedCents += max(total-share, 0)
			s.CO2SavedKg += CO2SavedKg(r.DistanceM)
		}
	}
	return s
}
