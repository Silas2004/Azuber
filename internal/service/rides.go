// Package service enthält die Anwendungsfälle ("Fahrt anbieten", "Platz anfragen" …).
// Ein Service prüft Rechte, ruft die Domain-Regeln auf, speichert über postgres.Store
// und verschickt Benachrichtigungen. Er kennt kein HTTP.
package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/adapter/routes"
	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
)

// Rides: Fahrten anbieten, suchen, absagen, Plätze anfragen/bestätigen und bewerten.
type Rides struct {
	store    *postgres.Store
	routes   routes.Estimator
	notifier *Notifier
	now      func() time.Time
}

func NewRides(store *postgres.Store, est routes.Estimator, n *Notifier) *Rides {
	return &Rides{store: store, routes: est, notifier: n, now: time.Now}
}

// --- Fahrt anbieten ---

// OfferInput sind die Eingaben aus dem Assistenten "Fahrt anbieten".
type OfferInput struct {
	VehicleID         uuid.UUID
	Start             string
	StartDetail       string
	Destination       string
	DestinationDetail string
	Date              string // YYYY-MM-DD, (erster) Tag
	ArrivalTime       string // HH:MM, gewünschte Ankunft
	Seats             int
	Weekdays          []int  // leer = einmalige Fahrt, sonst Serie (1 = Mo … 7 = So)
	Until             string // YYYY-MM-DD, letztes Datum der Serie
}

// normalize entfernt Leerzeichen am Rand und prüft die Textlängen.
func (in *OfferInput) normalize() error {
	for _, s := range []*string{&in.Start, &in.StartDetail, &in.Destination, &in.DestinationDetail} {
		*s = strings.TrimSpace(*s)
	}
	switch {
	case !runesBetween(in.Start, 2, 120):
		return domain.Invalid("start", "Ort: 2 bis 120 Zeichen")
	case !runesBetween(in.Destination, 2, 120):
		return domain.Invalid("destination", "Ort: 2 bis 120 Zeichen")
	case !runesBetween(in.StartDetail, 0, 120), !runesBetween(in.DestinationDetail, 0, 120):
		return domain.Invalid("startDetail", "Treffpunkt höchstens 120 Zeichen")
	}
	return nil
}

func runesBetween(s string, lo, hi int) bool {
	n := utf8.RuneCountInString(s)
	return n >= lo && n <= hi
}

// berlinTime formatiert einen Zeitpunkt für Benachrichtigungen, z. B. "24.12. um 08:15".
func berlinTime(t time.Time) string { return t.In(domain.Berlin).Format("02.01. um 15:04") }

// ensureSeatFree prüft innerhalb der Transaktion (Fahrt ist gesperrt), ob noch ein Platz frei ist.
func ensureSeatFree(ctx context.Context, tx *postgres.Store, ride domain.Ride) error {
	taken, err := tx.CountConfirmed(ctx, ride.ID)
	if err != nil {
		return err
	}
	if taken >= ride.SeatsOffered {
		return domain.ErrRideFull
	}
	return nil
}

// Estimate liefert Distanz und Fahrzeit für den Assistenten "Fahrt anbieten".
func (s *Rides) Estimate(ctx context.Context, start, destination string) (routes.Estimate, error) {
	if strings.TrimSpace(start) == "" || strings.TrimSpace(destination) == "" {
		return routes.Estimate{}, domain.Invalid("start", "Start und Ziel angeben")
	}
	return s.routes.Estimate(ctx, start, destination)
}

// Offer legt eine einzelne Fahrt oder eine Serie mit allen Fahrten an. Gibt die IDs zurück.
func (s *Rides) Offer(ctx context.Context, me uuid.UUID, in OfferInput) ([]uuid.UUID, error) {
	if err := in.normalize(); err != nil {
		return nil, err
	}
	vehicle, err := s.store.OwnVehicle(ctx, me, in.VehicleID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrVehicleNotFound
	} else if err != nil {
		return nil, err
	}
	if in.Seats < 1 || in.Seats > vehicle.MaxPassengers() {
		return nil, domain.Invalid("seats", fmt.Sprintf("Freie Plätze: 1 bis %d", vehicle.MaxPassengers()))
	}
	first, err := time.ParseInLocation("2006-01-02", in.Date, domain.Berlin)
	if err != nil {
		return nil, domain.Invalid("date", "Datum im Format JJJJ-MM-TT")
	}
	clock, err := time.Parse("15:04", in.ArrivalTime)
	if err != nil {
		return nil, domain.Invalid("arrivalTime", "Uhrzeit im Format HH:MM")
	}

	// Liste der Tage bestimmen: einmalig oder Serie.
	days := []time.Time{first}
	var weekdays domain.Weekdays
	var until time.Time
	if len(in.Weekdays) > 0 {
		if weekdays, err = domain.WeekdaysFrom(in.Weekdays); err != nil {
			return nil, err
		}
		if until, err = time.ParseInLocation("2006-01-02", in.Until, domain.Berlin); err != nil {
			return nil, domain.Invalid("until", "Enddatum im Format JJJJ-MM-TT")
		}
		if until.Before(first) || until.Sub(first) > domain.MaxSeriesDays*24*time.Hour {
			return nil, domain.Invalid("until", fmt.Sprintf("Serie: höchstens %d Tage", domain.MaxSeriesDays))
		}
		days = domain.SeriesDates(first, until, weekdays)
	}

	est, err := s.routes.Estimate(ctx, in.Start, in.Destination)
	if err != nil {
		return nil, err
	}
	now := s.now()
	type slot struct{ dep, arr time.Time }
	var slots []slot
	for _, d := range days {
		arr := time.Date(d.Year(), d.Month(), d.Day(), clock.Hour(), clock.Minute(), 0, 0, domain.Berlin)
		// Auf volle Minuten abrunden: Google liefert Sekunden, angezeigt wird HH:MM.
		dep := arr.Add(-time.Duration(est.DurationS) * time.Second).Truncate(time.Minute)
		if dep.After(now) {
			slots = append(slots, slot{dep, arr})
		}
	}
	if len(slots) == 0 {
		return nil, domain.Invalid("date", "Die Abfahrt liegt in der Vergangenheit")
	}

	var ids []uuid.UUID
	err = s.store.InTx(ctx, func(tx *postgres.Store) error {
		routeID, err := tx.CreateRoute(ctx, domain.Route{
			Start: in.Start, StartDetail: in.StartDetail,
			Destination: in.Destination, DestinationDetail: in.DestinationDetail,
			DistanceM: est.DistanceM, DurationS: est.DurationS,
		})
		if err != nil {
			return err
		}
		var seriesID uuid.NullUUID
		if weekdays != 0 {
			id, err := tx.CreateSeries(ctx, domain.Series{
				RouteID: routeID, VehicleID: vehicle.ID, ValidFrom: first, ValidUntil: until,
				Weekdays: weekdays, ArrivalTime: in.ArrivalTime, SeatsOffered: in.Seats,
			})
			if err != nil {
				return err
			}
			seriesID = uuid.NullUUID{UUID: id, Valid: true}
		}
		for _, sl := range slots {
			id, err := tx.CreateRide(ctx, domain.Ride{
				RouteID: routeID, VehicleID: vehicle.ID, SeriesID: seriesID,
				DepartureAt: sl.dep, ArrivalAt: sl.arr, SeatsOffered: in.Seats,
			})
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	return ids, err
}

// --- Lesen ---

// SearchInput: Filter der Fahrtsuche.
type SearchInput struct {
	Start, Destination string
	From               time.Time // Default: jetzt
	Days               int       // Fenster ab From, Default 7
	MinSeats           int
}

// Search findet Fahrten anderer Fahrer, nie in der Vergangenheit, höchstens 31 Tage ab From.
func (s *Rides) Search(ctx context.Context, me uuid.UUID, in SearchInput) ([]domain.RideView, error) {
	now := s.now()
	if in.From.IsZero() {
		in.From = now
	}
	if in.Days <= 0 || in.Days > 31 {
		in.Days = 7
	}
	to := in.From.AddDate(0, 0, in.Days)
	if in.From.Before(now) {
		in.From = now
	}
	return s.store.SearchRides(ctx, me, postgres.RideFilter{
		Start: in.Start, Destination: in.Destination,
		From: in.From, To: to, MinSeats: in.MinSeats,
	})
}

func (s *Rides) Get(ctx context.Context, me, id uuid.UUID) (domain.RideView, error) {
	return s.store.RideView(ctx, me, id)
}

type MyRides struct {
	AsDriver    []domain.RideView
	AsPassenger []domain.RideView
}

// Mine liefert eigene Fahrten der letzten 7 Tage und der Zukunft (für "Meine Fahrten" und Bewerten).
func (s *Rides) Mine(ctx context.Context, me uuid.UUID) (MyRides, error) {
	since := s.now().AddDate(0, 0, -7)
	d, err := s.store.RidesAsDriver(ctx, me, since)
	if err != nil {
		return MyRides{}, err
	}
	p, err := s.store.RidesAsPassenger(ctx, me, since)
	return MyRides{AsDriver: d, AsPassenger: p}, err
}

// --- Absagen ---

// Cancel: Fahrer sagt eine Fahrt ab, alle aktiven Mitfahrer werden benachrichtigt.
func (s *Rides) Cancel(ctx context.Context, me, rideID uuid.UUID) error {
	var notify []uuid.UUID
	var ride domain.Ride
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		var err error
		ride, notify, err = s.cancelLocked(ctx, tx, me, rideID)
		return err
	})
	if err == nil {
		s.notifier.Notify(ctx, notify, Notice{
			Kind: domain.NotifyRideCancelled, RideID: rideID,
			Title: "Fahrt abgesagt",
			Body:  "Deine Fahrt am " + berlinTime(ride.DepartureAt) + " Uhr findet nicht statt.",
		})
	}
	return err
}

// CancelSeries sagt alle zukünftigen Fahrten der Serie ab, zu der rideID gehört. Alles oder
// nichts (eine Transaktion), und jeder Mitfahrer bekommt nur eine Nachricht statt einer pro Termin.
func (s *Rides) CancelSeries(ctx context.Context, me, rideID uuid.UUID) error {
	var notify map[uuid.UUID]struct{}
	isSeries := false
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		ride, err := s.lockOwnRide(ctx, tx, me, rideID)
		if err != nil {
			return err
		}
		if !ride.SeriesID.Valid {
			return nil // einzelne Fahrt: normales Cancel nach der Transaktion
		}
		isSeries = true
		notify, _, err = s.cancelSeriesLocked(ctx, tx, me, ride.SeriesID.UUID)
		return err
	})
	if err != nil {
		return err
	}
	if !isSeries {
		return s.Cancel(ctx, me, rideID)
	}
	s.notifySeriesCancelled(ctx, notify, rideID)
	return nil
}

// cancelLocked sperrt die Fahrt, prüft den Fahrer und sagt sie ab. Gibt die zu
// benachrichtigenden Mitfahrer zurück (leer, wenn die Fahrt schon abgesagt war).
func (s *Rides) cancelLocked(ctx context.Context, tx *postgres.Store, me, rideID uuid.UUID) (domain.Ride, []uuid.UUID, error) {
	ride, err := s.lockOwnRide(ctx, tx, me, rideID)
	if err != nil || ride.Status == domain.RideCancelled {
		return ride, nil, err
	}
	if !ride.DepartureAt.After(s.now()) {
		return ride, nil, domain.ErrRideNotOpen
	}
	notify, err := tx.ActiveParticipantIDs(ctx, rideID)
	if err != nil {
		return ride, nil, err
	}
	return ride, notify, tx.SetRideStatus(ctx, rideID, domain.RideCancelled)
}

// lockOwnRide sperrt die Fahrt und prüft, dass me der Fahrer ist.
func (s *Rides) lockOwnRide(ctx context.Context, tx *postgres.Store, me, rideID uuid.UUID) (domain.Ride, error) {
	ride, err := tx.LockRide(ctx, rideID)
	if err != nil {
		return ride, err
	}
	if ride.DriverID != me {
		return ride, domain.ErrForbidden
	}
	return ride, nil
}

// --- Teilnahme ---

// RequestSeat: Mitfahrer fragt einen Platz an. Der Fahrer bestätigt danach.
func (s *Rides) RequestSeat(ctx context.Context, me, rideID uuid.UUID) error {
	var driver uuid.UUID
	var name string
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		ride, err := tx.LockRide(ctx, rideID)
		if err != nil {
			return err
		}
		driver = ride.DriverID
		switch {
		case ride.DriverID == me:
			return domain.ErrOwnRide
		case ride.Status != domain.RidePlanned || !ride.DepartureAt.After(s.now()):
			return domain.ErrRideNotOpen
		}
		p, err := tx.Participation(ctx, rideID, me)
		if err == nil && (p.Status.Active() || p.Status == domain.PartDeclined) {
			return domain.ErrAlreadyRequested
		} else if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if err := ensureSeatFree(ctx, tx, ride); err != nil {
			return err
		}
		u, err := tx.UserByID(ctx, me)
		if err != nil {
			return err
		}
		name = u.DisplayName
		return tx.UpsertParticipation(ctx, rideID, me, domain.PartRequested)
	})
	if err == nil {
		s.notifier.Notify(ctx, []uuid.UUID{driver}, Notice{
			Kind: domain.NotifySeatRequested, RideID: rideID,
			Title: "Neue Mitfahranfrage", Body: name + " möchte bei dir mitfahren.",
		})
	}
	return err
}

// LeaveRide: Mitfahrer storniert seine Anfrage bzw. seinen Platz, nur vor der Abfahrt.
func (s *Rides) LeaveRide(ctx context.Context, me, rideID uuid.UUID) error {
	var driver uuid.UUID
	var name string
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		ride, err := tx.LockRide(ctx, rideID)
		if err != nil {
			return err
		}
		if !ride.DepartureAt.After(s.now()) {
			return domain.ErrRideNotOpen
		}
		driver = ride.DriverID
		p, err := tx.Participation(ctx, rideID, me)
		if err != nil {
			return err
		}
		if !p.Status.Active() {
			return domain.ErrNotFound
		}
		name = p.DisplayName
		return tx.UpsertParticipation(ctx, rideID, me, domain.PartCancelled)
	})
	if err == nil {
		s.notifier.Notify(ctx, []uuid.UUID{driver}, Notice{
			Kind: domain.NotifySeatCancelled, RideID: rideID,
			Title: "Mitfahrt storniert", Body: name + " fährt doch nicht mit.",
		})
	}
	return err
}

// Decide: Fahrer bestätigt oder lehnt eine Anfrage ab, nur vor der Abfahrt. Sonst könnte er
// bestätigte Mitfahrer nachträglich ablehnen und so ihre Bewertung verhindern.
func (s *Rides) Decide(ctx context.Context, me, rideID, passenger uuid.UUID, accept bool) error {
	var ride domain.Ride
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		var err error
		if ride, err = s.lockOwnRide(ctx, tx, me, rideID); err != nil {
			return err
		}
		if !ride.DepartureAt.After(s.now()) {
			return domain.ErrRideNotOpen
		}
		p, err := tx.Participation(ctx, rideID, passenger)
		if err != nil {
			return err
		}
		if p.Status != domain.PartRequested && !(p.Status == domain.PartConfirmed && !accept) {
			return domain.Invalid("status", "Diese Anfrage ist nicht mehr offen")
		}
		if !accept {
			return tx.UpsertParticipation(ctx, rideID, passenger, domain.PartDeclined)
		}
		if ride.Status != domain.RidePlanned {
			return domain.ErrRideNotOpen
		}
		if err := ensureSeatFree(ctx, tx, ride); err != nil {
			return err
		}
		return tx.UpsertParticipation(ctx, rideID, passenger, domain.PartConfirmed)
	})
	if err != nil {
		return err
	}
	when := berlinTime(ride.DepartureAt)
	n := Notice{
		Kind: domain.NotifySeatDeclined, RideID: rideID,
		Title: "Anfrage abgelehnt", Body: "Für die Fahrt am " + when + " Uhr hat es leider nicht geklappt.",
	}
	if accept {
		n.Kind, n.Title, n.Body = domain.NotifySeatConfirmed, "Platz bestätigt", "Du fährst am "+when+" Uhr mit. Gute Fahrt!"
	}
	s.notifier.Notify(ctx, []uuid.UUID{passenger}, n)
	return nil
}

// Participants sieht nur der Fahrer vollständig, Mitfahrer sehen die bestätigten.
func (s *Rides) Participants(ctx context.Context, me, rideID uuid.UUID) ([]domain.Participation, error) {
	ride, err := s.store.RideView(ctx, me, rideID)
	if err != nil {
		return nil, err
	}
	all, err := s.store.Participants(ctx, rideID)
	if err != nil || ride.DriverID == me {
		return all, err
	}
	if !ride.My().Active() {
		return nil, domain.ErrForbidden
	}
	return slices.DeleteFunc(all, func(p domain.Participation) bool { return p.Status != domain.PartConfirmed }), nil
}

// --- Bewertung ---

// Rate: nur bestätigte Mitfahrer, nur nach Ankunft, nur einmal pro Fahrt.
func (s *Rides) Rate(ctx context.Context, me, rideID uuid.UUID, stars int, comment string) error {
	if stars < 1 || stars > 5 {
		return domain.Invalid("stars", "1 bis 5 Sterne")
	}
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > 500 {
		return domain.Invalid("comment", "Höchstens 500 Zeichen")
	}
	ride, err := s.store.RideView(ctx, me, rideID)
	if err != nil {
		return err
	}
	if ride.My() != domain.PartConfirmed || ride.Status != domain.RidePlanned ||
		ride.ArrivalAt.After(s.now()) {
		return domain.ErrNotRateable
	}
	return s.store.CreateRating(ctx, domain.Rating{
		RideID: rideID, RaterID: me, RateeID: ride.DriverID, Stars: stars, Comment: comment,
	})
}
