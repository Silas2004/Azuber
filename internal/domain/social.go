package domain

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// Rating ist die Bewertung eines Fahrers durch einen Mitfahrer (eine pro Fahrt und Mitfahrer).
type Rating struct {
	RideID  uuid.UUID `db:"ride_id"`
	RaterID uuid.UUID `db:"rater_id"` // wer bewertet (Mitfahrer)
	RateeID uuid.UUID `db:"ratee_id"` // wer bewertet wird (Fahrer)
	Stars   int       `db:"stars"`    // 1 bis 5
	Comment string    `db:"comment"`
}

// NotificationKind sagt der App, um welche Art Benachrichtigung es sich handelt (z. B. für Icons).
type NotificationKind string

const (
	NotifySeatRequested NotificationKind = "seat_requested" // an Fahrer: neue Anfrage
	NotifySeatConfirmed NotificationKind = "seat_confirmed" // an Mitfahrer: Platz bestätigt
	NotifySeatDeclined  NotificationKind = "seat_declined"  // an Mitfahrer: Anfrage abgelehnt
	NotifySeatCancelled NotificationKind = "seat_cancelled" // an Fahrer: Mitfahrer springt ab
	NotifyRideCancelled NotificationKind = "ride_cancelled" // an Mitfahrer: Fahrt abgesagt
	NotifyRideChanged   NotificationKind = "ride_changed"   // an Mitfahrer: Uhrzeit einer Fahrt geändert
)

// Notification ist ein Eintrag in der Glocke der App. Zusätzlich geht ggf. ein Push raus.
type Notification struct {
	ID        uuid.UUID        `db:"id"`
	UserID    uuid.UUID        `db:"user_id"`
	Kind      NotificationKind `db:"kind"`
	Title     string           `db:"title"`
	Body      string           `db:"body"`
	RideID    uuid.NullUUID    `db:"ride_id"` // Fahrt, die beim Antippen geöffnet wird
	CreatedAt time.Time        `db:"created_at"`
	ReadAt    sql.NullTime     `db:"read_at"` // NULL = ungelesen
}

// Stats sind die Kennzahlen auf dem Profil-Screen.
type Stats struct {
	SharedRides      int     // geteilte Fahrten insgesamt
	SharedThisMonth  int     // davon im aktuellen Monat
	SavedCents       int     // gespartes Spritgeld
	CO2SavedKg       float64 // eingespartes CO₂
	CommunityMembers int     // registrierte Nutzer mit Namen
}

// PastRide ist eine abgeschlossene Fahrt mit allem, was ComputeStats braucht.
type PastRide struct {
	ArrivalAt    time.Time `db:"arrival_at"`
	DistanceM    int       `db:"distance_m"`
	Consumption  float64   `db:"consumption"`
	FuelType     FuelType  `db:"fuel_type"`
	SeatsOffered int       `db:"seats_offered"`
	Passengers   int       `db:"passengers"` // als Fahrer: bestätigte Mitfahrer, als Mitfahrer: 1
	AsDriver     bool      `db:"as_driver"`
}

// ComputeStats berechnet die Profil-Kennzahlen aus vergangenen Fahrten.
//
//   - Fahrer sparen den Anteil, den die Mitfahrer übernehmen, und das CO₂ der Autos,
//     die die Mitfahrer sonst selbst gefahren wären.
//   - Mitfahrer sparen die Differenz zwischen alleine fahren und ihrem Anteil,
//     und das CO₂ ihres eigenen Autos.
//
// Fahrten ohne Mitfahrer zählen nicht als "geteilt".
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
