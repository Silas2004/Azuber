// Package domain enthält die Fachlogik ohne Datenbank oder HTTP: Typen (Fahrt, Auto, Nutzer …),
// Regeln (Validierung, Statuswechsel) und Berechnungen (Spritgeld, CO₂, Statistik).
// Es hängt von keinem anderen Paket des Projekts ab.
package domain

import (
	"database/sql"
	"time"
	_ "time/tzdata" // Zeitzonen-Daten einbetten, damit Europe/Berlin auch in schlanken Containern geht

	"github.com/google/uuid"
)

// Berlin ist die Zeitzone, in der Datum und Uhrzeit aus der App gemeint sind.
var Berlin = mustLoad("Europe/Berlin")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Route ist eine Strecke von Start nach Ziel. Distanz und Dauer kommen von der Routen-API.
type Route struct {
	Start             string `db:"start"`
	StartDetail       string `db:"start_detail"` // Treffpunkt, z. B. "Eingang Riemekepark"
	Destination       string `db:"destination"`
	DestinationDetail string `db:"destination_detail"`
	DistanceM         int    `db:"distance_m"`
	DurationS         int    `db:"duration_s"`
}

// Weekdays ist eine Bitmaske der Wochentage einer Serie: Bit 0 = Montag … Bit 6 = Sonntag.
type Weekdays uint8

// WeekdaysFrom wandelt die Liste aus der App (1 = Mo … 7 = So) in eine Bitmaske um.
func WeekdaysFrom(days []int) (Weekdays, error) {
	var w Weekdays
	for _, d := range days {
		if d < 1 || d > 7 {
			return 0, Invalid("weekdays", "Wochentage 1 (Mo) bis 7 (So)")
		}
		w |= 1 << (d - 1)
	}
	return w, nil
}

// Has prüft, ob der Wochentag enthalten ist. Go zählt ab Sonntag = 0, wir ab Montag.
func (w Weekdays) Has(d time.Weekday) bool {
	idx := (int(d) + 6) % 7
	return w&(1<<idx) != 0
}

// Series ist eine regelmäßige Fahrt (z. B. Mo–Fr zur Schule). Beim Anlegen werden
// daraus sofort alle einzelnen Fahrten erzeugt.
type Series struct {
	ID           uuid.UUID `db:"id"`
	RouteID      uuid.UUID `db:"route_id"`
	VehicleID    uuid.UUID `db:"vehicle_id"`
	ValidFrom    time.Time `db:"valid_from"`
	ValidUntil   time.Time `db:"valid_until"`
	Weekdays     Weekdays  `db:"weekdays"`
	ArrivalTime  string    `db:"arrival_time"` // "HH:MM"
	SeatsOffered int       `db:"seats_offered"`
	DurationS    int       `db:"duration_s"` // Fahrzeit der Strecke, nur beim Laden gesetzt
	DriverID     uuid.UUID `db:"driver_id"`  // Besitzer des Autos, nur beim Laden gesetzt
}

// SeriesView ist eine eigene Serie für die Übersicht "Regelmäßige Fahrten".
type SeriesView struct {
	ID                uuid.UUID `db:"id"`
	Start             string    `db:"start"`
	StartDetail       string    `db:"start_detail"`
	Destination       string    `db:"destination"`
	DestinationDetail string    `db:"destination_detail"`
	DurationS         int       `db:"duration_s"`
	Weekdays          Weekdays  `db:"weekdays"`
	ArrivalTime       string    `db:"arrival_time"` // "HH:MM"
	SeatsOffered      int       `db:"seats_offered"`
	ValidFrom         time.Time `db:"valid_from"`
	ValidUntil        time.Time `db:"valid_until"`
	VehicleID         uuid.UUID `db:"vehicle_id"`
	VehicleColor      string    `db:"vehicle_color"`
	UpcomingRides     int       `db:"upcoming_rides"` // noch geplante, zukünftige Termine
	NextDeparture     time.Time `db:"next_departure"`
}

// Days liefert die Wochentage als Liste (1 = Mo … 7 = So), Gegenstück zu WeekdaysFrom.
func (w Weekdays) Days() []int {
	out := []int{}
	for i := 0; i < 7; i++ {
		if w&(1<<i) != 0 {
			out = append(out, i+1)
		}
	}
	return out
}

// DateIn macht aus einem Datum aus der Datenbank (Mitternacht UTC) denselben Kalendertag in loc.
func DateIn(d time.Time, loc *time.Location) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}

// MaxSeriesDays begrenzt eine Serie, damit nicht tausende Fahrten auf einmal entstehen.
const MaxSeriesDays = 120

// SeriesDates liefert alle Tage zwischen from und until (inklusive), die auf w fallen.
func SeriesDates(from, until time.Time, w Weekdays) []time.Time {
	var out []time.Time
	for d := from; !d.After(until); d = d.AddDate(0, 0, 1) {
		if w.Has(d.Weekday()) {
			out = append(out, d)
		}
	}
	return out
}

type RideStatus string

const (
	RidePlanned   RideStatus = "geplant"
	RideCancelled RideStatus = "abgesagt"
)

// Ride ist eine einzelne Fahrt, so wie sie in der Tabelle steht (plus Fahrer über das Auto).
type Ride struct {
	ID           uuid.UUID     `db:"id"`
	RouteID      uuid.UUID     `db:"route_id"`
	VehicleID    uuid.UUID     `db:"vehicle_id"`
	SeriesID     uuid.NullUUID `db:"series_id"` // NULL = einmalige Fahrt
	DepartureAt  time.Time     `db:"departure_at"`
	ArrivalAt    time.Time     `db:"arrival_at"`
	SeatsOffered int           `db:"seats_offered"`
	Status       RideStatus    `db:"status"`
	DriverID     uuid.UUID     `db:"driver_id"`
}

// RideView ist eine Fahrt mit allem, was die App anzeigt (Strecke, Fahrer, Auto, eigene Teilnahme).
// Wird immer aus Sicht eines bestimmten Nutzers geladen, daher MyStatus.
type RideView struct {
	ID                uuid.UUID       `db:"id"`
	SeriesID          uuid.NullUUID   `db:"series_id"`
	Status            RideStatus      `db:"status"`
	DepartureAt       time.Time       `db:"departure_at"`
	ArrivalAt         time.Time       `db:"arrival_at"`
	SeatsOffered      int             `db:"seats_offered"`
	SeatsTaken        int             `db:"seats_taken"` // bestätigte Mitfahrer
	Start             string          `db:"start"`
	StartDetail       string          `db:"start_detail"`
	Destination       string          `db:"destination"`
	DestinationDetail string          `db:"destination_detail"`
	DistanceM         int             `db:"distance_m"`
	DurationS         int             `db:"duration_s"`
	DriverID          uuid.UUID       `db:"driver_id"`
	DriverName        string          `db:"driver_name"`
	DriverRating      sql.NullFloat64 `db:"driver_rating"` // NULL = noch nie bewertet
	DriverTrips       int             `db:"driver_trips"`  // vergangene Fahrten mit Mitfahrern
	VehicleColor      string          `db:"vehicle_color"`
	FuelType          FuelType        `db:"fuel_type"`
	Consumption       float64         `db:"consumption"`
	MyStatus          sql.NullString  `db:"my_status"` // Teilnahme des anfragenden Nutzers
}

// FreeSeats: noch freie Plätze, nie negativ.
func (r RideView) FreeSeats() int {
	if f := r.SeatsOffered - r.SeatsTaken; f > 0 {
		return f
	}
	return 0
}

// My liefert die Teilnahme des anfragenden Nutzers ("" wenn keine).
func (r RideView) My() ParticipationStatus { return ParticipationStatus(r.MyStatus.String) }

// PricePerPersonCents: Spritgeld pro Person. Geteilt wird durch alle Plätze inkl. Fahrer,
// damit der Preis beim Anbieten feststeht und nicht von der Zahl der Mitfahrer abhängt.
func (r RideView) PricePerPersonCents(prices FuelPrices) int {
	total := TripCostCents(r.DistanceM, r.Consumption, prices.For(r.FuelType))
	return SplitCents(total, r.SeatsOffered+1)
}

// ParticipationStatus: Ablauf angefragt → bestaetigt | abgelehnt, jederzeit → storniert.
type ParticipationStatus string

const (
	PartRequested ParticipationStatus = "angefragt"
	PartConfirmed ParticipationStatus = "bestaetigt"
	PartDeclined  ParticipationStatus = "abgelehnt"
	PartCancelled ParticipationStatus = "storniert"
)

// Active: Der Nutzer ist (noch) an der Fahrt beteiligt.
func (s ParticipationStatus) Active() bool {
	return s == PartRequested || s == PartConfirmed
}

// Participation ist die Teilnahme eines Mitfahrers an einer Fahrt.
type Participation struct {
	UserID      uuid.UUID           `db:"user_id"`
	Status      ParticipationStatus `db:"status"`
	UpdatedAt   time.Time           `db:"updated_at"` // ERM: zeitpunkt
	DisplayName string              `db:"display_name"`
}
