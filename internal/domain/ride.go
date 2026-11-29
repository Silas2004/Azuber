// Package domain enthält die Fachlogik ohne Datenbank und HTTP.
package domain

import (
	"database/sql"
	"time"
	_ "time/tzdata" // Zeitzonen einbetten, damit Europe/Berlin auch im Container geht

	"github.com/google/uuid"
)

var Berlin = mustLoad("Europe/Berlin")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

type Route struct {
	Start             string `db:"start"`
	StartDetail       string `db:"start_detail"`
	Destination       string `db:"destination"`
	DestinationDetail string `db:"destination_detail"`
	DistanceM         int    `db:"distance_m"`
	DurationS         int    `db:"duration_s"`
}

// Weekdays ist eine Bitmaske: Bit 0 = Montag … Bit 6 = Sonntag.
type Weekdays uint8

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

// Go zählt ab Sonntag, wir ab Montag.
func (w Weekdays) Has(d time.Weekday) bool {
	idx := (int(d) + 6) % 7
	return w&(1<<idx) != 0
}

type Series struct {
	ID           uuid.UUID `db:"id"`
	RouteID      uuid.UUID `db:"route_id"`
	VehicleID    uuid.UUID `db:"vehicle_id"`
	ValidFrom    time.Time `db:"valid_from"`
	ValidUntil   time.Time `db:"valid_until"`
	Weekdays     Weekdays  `db:"weekdays"`
	ArrivalTime  string    `db:"arrival_time"`
	SeatsOffered int       `db:"seats_offered"`
	DurationS    int       `db:"duration_s"`
	DriverID     uuid.UUID `db:"driver_id"`
}

type SeriesView struct {
	ID                uuid.UUID `db:"id"`
	Start             string    `db:"start"`
	StartDetail       string    `db:"start_detail"`
	Destination       string    `db:"destination"`
	DestinationDetail string    `db:"destination_detail"`
	DurationS         int       `db:"duration_s"`
	Weekdays          Weekdays  `db:"weekdays"`
	ArrivalTime       string    `db:"arrival_time"`
	SeatsOffered      int       `db:"seats_offered"`
	ValidFrom         time.Time `db:"valid_from"`
	ValidUntil        time.Time `db:"valid_until"`
	VehicleID         uuid.UUID `db:"vehicle_id"`
	VehicleColor      string    `db:"vehicle_color"`
	UpcomingRides     int       `db:"upcoming_rides"`
	NextDeparture     time.Time `db:"next_departure"`
}

func (w Weekdays) Days() []int {
	out := []int{}
	for i := 0; i < 7; i++ {
		if w&(1<<i) != 0 {
			out = append(out, i+1)
		}
	}
	return out
}

// DateIn macht aus einem Datum der Datenbank (UTC) denselben Kalendertag in loc.
func DateIn(d time.Time, loc *time.Location) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}

const MaxSeriesDays = 120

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

type Ride struct {
	ID           uuid.UUID     `db:"id"`
	RouteID      uuid.UUID     `db:"route_id"`
	VehicleID    uuid.UUID     `db:"vehicle_id"`
	SeriesID     uuid.NullUUID `db:"series_id"`
	DepartureAt  time.Time     `db:"departure_at"`
	ArrivalAt    time.Time     `db:"arrival_at"`
	SeatsOffered int           `db:"seats_offered"`
	Status       RideStatus    `db:"status"`
	DriverID     uuid.UUID     `db:"driver_id"`
}

type RideView struct {
	ID                uuid.UUID       `db:"id"`
	SeriesID          uuid.NullUUID   `db:"series_id"`
	Status            RideStatus      `db:"status"`
	DepartureAt       time.Time       `db:"departure_at"`
	ArrivalAt         time.Time       `db:"arrival_at"`
	SeatsOffered      int             `db:"seats_offered"`
	SeatsTaken        int             `db:"seats_taken"`
	Start             string          `db:"start"`
	StartDetail       string          `db:"start_detail"`
	Destination       string          `db:"destination"`
	DestinationDetail string          `db:"destination_detail"`
	DistanceM         int             `db:"distance_m"`
	DurationS         int             `db:"duration_s"`
	DriverID          uuid.UUID       `db:"driver_id"`
	DriverName        string          `db:"driver_name"`
	DriverRating      sql.NullFloat64 `db:"driver_rating"`
	DriverTrips       int             `db:"driver_trips"`
	VehicleColor      string          `db:"vehicle_color"`
	FuelType          FuelType        `db:"fuel_type"`
	Consumption       float64         `db:"consumption"`
	MyStatus          sql.NullString  `db:"my_status"`
}

func (r RideView) FreeSeats() int {
	if f := r.SeatsOffered - r.SeatsTaken; f > 0 {
		return f
	}
	return 0
}

func (r RideView) My() ParticipationStatus { return ParticipationStatus(r.MyStatus.String) }

// Geteilt wird durch alle Plätze inkl. Fahrer, so steht der Preis beim Anbieten fest.
func (r RideView) PricePerPersonCents(prices FuelPrices) int {
	total := TripCostCents(r.DistanceM, r.Consumption, prices.For(r.FuelType))
	return SplitCents(total, r.SeatsOffered+1)
}

// angefragt → bestaetigt oder abgelehnt, jederzeit → storniert
type ParticipationStatus string

const (
	PartRequested ParticipationStatus = "angefragt"
	PartConfirmed ParticipationStatus = "bestaetigt"
	PartDeclined  ParticipationStatus = "abgelehnt"
	PartCancelled ParticipationStatus = "storniert"
)

func (s ParticipationStatus) Active() bool {
	return s == PartRequested || s == PartConfirmed
}

type Participation struct {
	UserID      uuid.UUID           `db:"user_id"`
	Status      ParticipationStatus `db:"status"`
	UpdatedAt   time.Time           `db:"updated_at"`
	DisplayName string              `db:"display_name"`
}
