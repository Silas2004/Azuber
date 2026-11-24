package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// CreateRoute legt eine Strecke an und gibt ihre ID zurück.
func (s *Store) CreateRoute(ctx context.Context, r domain.Route) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.get(ctx, &id, `
		INSERT INTO routes (start, start_detail, destination, destination_detail, distance_m, duration_s)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		r.Start, r.StartDetail, r.Destination, r.DestinationDetail, r.DistanceM, r.DurationS)
	return id, err
}

// CreateSeries legt nur den Serien-Eintrag an, die Fahrten erzeugt der Service.
func (s *Store) CreateSeries(ctx context.Context, se domain.Series) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.get(ctx, &id, `
		INSERT INTO series (route_id, vehicle_id, valid_from, valid_until, weekdays, arrival_time, seats_offered)
		VALUES ($1, $2, $3, $4, $5, $6::time, $7) RETURNING id`,
		se.RouteID, se.VehicleID, se.ValidFrom, se.ValidUntil, int(se.Weekdays), se.ArrivalTime, se.SeatsOffered)
	return id, err
}

func (s *Store) CreateRide(ctx context.Context, r domain.Ride) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.get(ctx, &id, `
		INSERT INTO rides (route_id, vehicle_id, series_id, departure_at, arrival_at, seats_offered)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		r.RouteID, r.VehicleID, r.SeriesID, r.DepartureAt, r.ArrivalAt, r.SeatsOffered)
	return id, err
}

// LockRide lädt eine Fahrt und sperrt die Zeile bis zum Ende der Transaktion (FOR UPDATE).
// So können zwei Mitfahrer nicht gleichzeitig den letzten Platz bekommen.
func (s *Store) LockRide(ctx context.Context, id uuid.UUID) (domain.Ride, error) {
	var r domain.Ride
	err := s.get(ctx, &r, `
		SELECT r.id, r.route_id, r.vehicle_id, r.series_id, r.departure_at, r.arrival_at,
		       r.seats_offered, r.status, v.owner_id AS driver_id
		FROM rides r JOIN vehicles v ON v.id = r.vehicle_id
		WHERE r.id = $1 FOR UPDATE OF r`, id)
	return r, err
}

func (s *Store) SetRideStatus(ctx context.Context, id uuid.UUID, st domain.RideStatus) error {
	return s.execOne(ctx, `UPDATE rides SET status = $2 WHERE id = $1`, id, st)
}

// FutureSeriesRides: IDs der noch nicht losgefahrenen, geplanten Fahrten einer Serie.
func (s *Store) FutureSeriesRides(ctx context.Context, seriesID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := s.sel(ctx, &ids, `SELECT id FROM rides
		WHERE series_id = $1 AND status = 'geplant' AND departure_at > now() ORDER BY departure_at`, seriesID)
	return ids, err
}

// SeriesFor: eigene Serien, die noch mindestens einen geplanten Termin in der Zukunft haben.
func (s *Store) SeriesFor(ctx context.Context, me uuid.UUID) ([]domain.SeriesView, error) {
	out := []domain.SeriesView{}
	err := s.sel(ctx, &out, `
		SELECT se.id, rt.start, rt.start_detail, rt.destination, rt.destination_detail, rt.duration_s,
		       se.weekdays, to_char(se.arrival_time, 'HH24:MI') AS arrival_time, se.seats_offered,
		       se.valid_from, se.valid_until, se.vehicle_id, v.color AS vehicle_color,
		       up.n AS upcoming_rides, up.next AS next_departure
		FROM series se
		JOIN routes rt  ON rt.id = se.route_id
		JOIN vehicles v ON v.id = se.vehicle_id
		CROSS JOIN LATERAL (
			SELECT count(*) AS n, min(r.departure_at) AS next FROM rides r
			WHERE r.series_id = se.id AND r.status = 'geplant' AND r.departure_at > now()
		) up
		WHERE v.owner_id = $1 AND up.n > 0
		ORDER BY up.next`, me)
	return out, err
}

// LockSeries lädt eine Serie samt Fahrzeit und Fahrer und sperrt sie bis zum Ende der Transaktion.
func (s *Store) LockSeries(ctx context.Context, id uuid.UUID) (domain.Series, error) {
	var se domain.Series
	err := s.get(ctx, &se, `
		SELECT se.id, se.route_id, se.vehicle_id, se.valid_from, se.valid_until, se.weekdays,
		       to_char(se.arrival_time, 'HH24:MI') AS arrival_time, se.seats_offered,
		       rt.duration_s, v.owner_id AS driver_id
		FROM series se
		JOIN routes rt  ON rt.id = se.route_id
		JOIN vehicles v ON v.id = se.vehicle_id
		WHERE se.id = $1 FOR UPDATE OF se`, id)
	return se, err
}

// UpdateSeries speichert die änderbaren Felder einer Serie.
func (s *Store) UpdateSeries(ctx context.Context, se domain.Series) error {
	return s.execOne(ctx, `
		UPDATE series SET valid_until = $2, weekdays = $3, arrival_time = $4::time, seats_offered = $5
		WHERE id = $1`,
		se.ID, se.ValidUntil, int(se.Weekdays), se.ArrivalTime, se.SeatsOffered)
}

// SeriesRidesSince: alle Fahrten der Serie (jeder Status), die ab since ankommen, gesperrt.
func (s *Store) SeriesRidesSince(ctx context.Context, seriesID uuid.UUID, since time.Time) ([]domain.Ride, error) {
	out := []domain.Ride{}
	err := s.sel(ctx, &out, `
		SELECT r.id, r.route_id, r.vehicle_id, r.series_id, r.departure_at, r.arrival_at,
		       r.seats_offered, r.status, v.owner_id AS driver_id
		FROM rides r JOIN vehicles v ON v.id = r.vehicle_id
		WHERE r.series_id = $1 AND r.arrival_at >= $2
		ORDER BY r.departure_at FOR UPDATE OF r`, seriesID, since)
	return out, err
}

// SetRideSchedule ändert Zeiten und Plätze einer Fahrt.
func (s *Store) SetRideSchedule(ctx context.Context, id uuid.UUID, dep, arr time.Time, seats int) error {
	return s.execOne(ctx, `UPDATE rides SET departure_at = $2, arrival_at = $3, seats_offered = $4 WHERE id = $1`,
		id, dep, arr, seats)
}

// rideViewSQL liefert eine Fahrt mit allem, was die App anzeigt. $1 ist immer der anfragende Nutzer.
//
// Gefiltert wird direkt auf den Tabellen (r, rt, v, mine, taken), nicht auf einer umschließenden
// Subquery: So kann Postgres Indizes nutzen und berechnet Rating/Trips nur für Treffer.
const rideViewSQL = `
SELECT r.id, r.series_id, r.status, r.departure_at, r.arrival_at, r.seats_offered,
       taken.n AS seats_taken,
       rt.start, rt.start_detail, rt.destination, rt.destination_detail, rt.distance_m, rt.duration_s,
       u.id AS driver_id, u.display_name AS driver_name,
       (SELECT avg(ra.stars)::float8 FROM ratings ra WHERE ra.ratee_id = u.id) AS driver_rating,
       (SELECT count(*) FROM rides r2 JOIN vehicles v2 ON v2.id = r2.vehicle_id
         WHERE v2.owner_id = u.id AND r2.status = 'geplant' AND r2.arrival_at < now()
           AND EXISTS (SELECT 1 FROM participations p2 WHERE p2.ride_id = r2.id AND p2.status = 'bestaetigt')
       ) AS driver_trips,
       v.color AS vehicle_color, v.fuel_type, v.consumption,
       mine.status AS my_status
FROM rides r
JOIN routes rt  ON rt.id = r.route_id
JOIN vehicles v ON v.id = r.vehicle_id
JOIN users u    ON u.id = v.owner_id
LEFT JOIN participations mine ON mine.ride_id = r.id AND mine.user_id = $1
CROSS JOIN LATERAL (
    SELECT count(*) AS n FROM participations p WHERE p.ride_id = r.id AND p.status = 'bestaetigt'
) taken
`

// RideView lädt eine Fahrt aus Sicht von me.
func (s *Store) RideView(ctx context.Context, me, id uuid.UUID) (domain.RideView, error) {
	var rv domain.RideView
	err := s.get(ctx, &rv, rideViewSQL+`WHERE r.id = $2`, me, id)
	return rv, err
}

// RideFilter: leere Felder bzw. 0 bedeuten "nicht filtern".
type RideFilter struct {
	Start       string // Teiltext von Start oder Treffpunkt
	Destination string // Teiltext vom Ziel
	From, To    time.Time
	MinSeats    int
}

// SearchRides findet geplante Fahrten anderer Fahrer im Zeitfenster [From, To), höchstens 50.
// Die WHERE-Bedingungen werden je nach gesetztem Filter zusammengebaut.
func (s *Store) SearchRides(ctx context.Context, me uuid.UUID, f RideFilter) ([]domain.RideView, error) {
	where := []string{"r.status = 'geplant'", "v.owner_id <> $1", "r.departure_at >= $2", "r.departure_at < $3"}
	args := []any{me, f.From, f.To}
	// add hängt einen Parameter an und setzt seine Nummer ($4, $5, …) in cond ein.
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if strings.TrimSpace(f.Start) != "" {
		add("(rt.start ILIKE $%[1]d OR rt.start_detail ILIKE $%[1]d)", likePattern(f.Start))
	}
	if strings.TrimSpace(f.Destination) != "" {
		add("rt.destination ILIKE $%d", likePattern(f.Destination))
	}
	if f.MinSeats > 0 {
		add("r.seats_offered - taken.n >= $%d", f.MinSeats)
	}
	return s.rideViews(ctx, "WHERE "+strings.Join(where, " AND ")+" ORDER BY r.departure_at LIMIT 50", args...)
}

// RidesAsDriver: eigene Fahrten ab since (auch abgesagte, damit man sie sieht).
func (s *Store) RidesAsDriver(ctx context.Context, me uuid.UUID, since time.Time) ([]domain.RideView, error) {
	return s.rideViews(ctx, `WHERE v.owner_id = $1 AND r.arrival_at >= $2
		ORDER BY r.departure_at LIMIT 100`, me, since)
}

// RidesAsPassenger: Fahrten, bei denen ich angefragt oder bestätigt bin.
func (s *Store) RidesAsPassenger(ctx context.Context, me uuid.UUID, since time.Time) ([]domain.RideView, error) {
	return s.rideViews(ctx, `WHERE mine.status IN ('angefragt', 'bestaetigt') AND r.arrival_at >= $2
		ORDER BY r.departure_at LIMIT 100`, me, since)
}

// rideViews hängt WHERE/ORDER/LIMIT an rideViewSQL an. args[0] muss der anfragende Nutzer sein.
func (s *Store) rideViews(ctx context.Context, tail string, args ...any) ([]domain.RideView, error) {
	out := []domain.RideView{}
	err := s.sel(ctx, &out, rideViewSQL+tail, args...)
	return out, err
}

// PastRidesFor liefert die vergangenen Fahrten des Nutzers für die Statistik.
// "mine" sammelt erst die eigenen Fahrt-IDs (als Fahrer bzw. bestätigter Mitfahrer), damit
// Postgres über die Indizes geht, statt alle vergangenen Fahrten aller Nutzer zu prüfen.
// Als Mitfahrer zählt nur die eigene Mitfahrt (passengers = 1).
func (s *Store) PastRidesFor(ctx context.Context, me uuid.UUID) ([]domain.PastRide, error) {
	out := []domain.PastRide{}
	err := s.sel(ctx, &out, `
		WITH mine AS (
			SELECT r.id AS ride_id, true AS as_driver
			FROM rides r JOIN vehicles v ON v.id = r.vehicle_id WHERE v.owner_id = $1
			UNION ALL
			SELECT ride_id, false FROM participations WHERE user_id = $1 AND status = 'bestaetigt'
		)
		SELECT r.arrival_at, rt.distance_m, v.consumption, v.fuel_type, r.seats_offered, m.as_driver,
		       CASE WHEN m.as_driver THEN taken.n ELSE 1 END AS passengers
		FROM mine m
		JOIN rides r    ON r.id = m.ride_id
		JOIN routes rt  ON rt.id = r.route_id
		JOIN vehicles v ON v.id = r.vehicle_id
		CROSS JOIN LATERAL (
			SELECT count(*) AS n FROM participations p WHERE p.ride_id = r.id AND p.status = 'bestaetigt'
		) taken
		WHERE r.status = 'geplant' AND r.arrival_at < now()`, me)
	return out, err
}

// UpcomingPassengersOf: aktive Mitfahrer aller noch geplanten Fahrten des Fahrers (ohne Duplikate).
func (s *Store) UpcomingPassengersOf(ctx context.Context, driver uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := s.sel(ctx, &ids, `
		SELECT DISTINCT p.user_id FROM participations p
		JOIN rides r    ON r.id = p.ride_id
		JOIN vehicles v ON v.id = r.vehicle_id
		WHERE v.owner_id = $1 AND r.status = 'geplant' AND r.departure_at > now()
		  AND p.status IN ('angefragt', 'bestaetigt')`, driver)
	return ids, err
}

// UpcomingDriversOf: Fahrer aller noch geplanten Fahrten, bei denen der Nutzer aktiv mitfährt.
func (s *Store) UpcomingDriversOf(ctx context.Context, passenger uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := s.sel(ctx, &ids, `
		SELECT DISTINCT v.owner_id FROM participations p
		JOIN rides r    ON r.id = p.ride_id
		JOIN vehicles v ON v.id = r.vehicle_id
		WHERE p.user_id = $1 AND r.status = 'geplant' AND r.departure_at > now()
		  AND p.status IN ('angefragt', 'bestaetigt')`, passenger)
	return ids, err
}

// --- Teilnahmen ---

func (s *Store) Participation(ctx context.Context, rideID, userID uuid.UUID) (domain.Participation, error) {
	var p domain.Participation
	err := s.get(ctx, &p, `
		SELECT p.user_id, p.status, p.updated_at, u.display_name
		FROM participations p JOIN users u ON u.id = p.user_id
		WHERE p.ride_id = $1 AND p.user_id = $2`, rideID, userID)
	return p, err
}

// UpsertParticipation legt eine Teilnahme an oder ändert ihren Status.
func (s *Store) UpsertParticipation(ctx context.Context, rideID, userID uuid.UUID, st domain.ParticipationStatus) error {
	_, err := s.exec(ctx, `
		INSERT INTO participations (ride_id, user_id, status) VALUES ($1, $2, $3)
		ON CONFLICT (ride_id, user_id) DO UPDATE SET status = EXCLUDED.status, updated_at = now()`,
		rideID, userID, st)
	return err
}

// Participants: alle Teilnahmen einer Fahrt, egal welcher Status, älteste zuerst.
func (s *Store) Participants(ctx context.Context, rideID uuid.UUID) ([]domain.Participation, error) {
	out := []domain.Participation{}
	err := s.sel(ctx, &out, `
		SELECT p.user_id, p.status, p.updated_at, u.display_name
		FROM participations p JOIN users u ON u.id = p.user_id
		WHERE p.ride_id = $1 ORDER BY p.updated_at`, rideID)
	return out, err
}

// CountConfirmed: belegte Plätze einer Fahrt.
func (s *Store) CountConfirmed(ctx context.Context, rideID uuid.UUID) (int, error) {
	var n int
	err := s.get(ctx, &n,
		`SELECT count(*) FROM participations WHERE ride_id = $1 AND status = 'bestaetigt'`, rideID)
	return n, err
}

// ActiveParticipantIDs: angefragte und bestätigte Mitfahrer.
func (s *Store) ActiveParticipantIDs(ctx context.Context, rideID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := s.sel(ctx, &ids, `SELECT user_id FROM participations
		WHERE ride_id = $1 AND status IN ('angefragt', 'bestaetigt')`, rideID)
	return ids, err
}
