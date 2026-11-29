package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
)

func (s *Rides) MySeries(ctx context.Context, me uuid.UUID) ([]domain.SeriesView, error) {
	return s.store.SeriesFor(ctx, me)
}

type SeriesInput struct {
	ArrivalTime string
	Seats       int
	Weekdays    []int
	Until       string
}

func lockOwnSeries(ctx context.Context, tx *postgres.Store, me, id uuid.UUID) (domain.Series, error) {
	se, err := tx.LockSeries(ctx, id)
	if err != nil {
		return se, err
	}
	if se.DriverID != me {
		return se, domain.ErrForbidden
	}
	return se, nil
}

// UpdateSeries gilt nur für kommende Termine:
// weggefallene Tage werden abgesagt, neue angelegt, die übrigen angepasst.
func (s *Rides) UpdateSeries(ctx context.Context, me, id uuid.UUID, in SeriesInput) error {
	clock, err := time.Parse("15:04", in.ArrivalTime)
	if err != nil {
		return domain.Invalid("arrivalTime", "Uhrzeit im Format HH:MM")
	}
	if len(in.Weekdays) == 0 {
		return domain.Invalid("weekdays", "Mindestens ein Wochentag")
	}
	weekdays, err := domain.WeekdaysFrom(in.Weekdays)
	if err != nil {
		return err
	}
	until, err := time.ParseInLocation("2006-01-02", in.Until, domain.Berlin)
	if err != nil {
		return domain.Invalid("until", "Enddatum im Format JJJJ-MM-TT")
	}

	now := s.now()
	today := domain.DateIn(now.In(domain.Berlin), domain.Berlin)
	if until.After(today.AddDate(0, 0, domain.MaxSeriesDays)) {
		return domain.Invalid("until", fmt.Sprintf("Höchstens %d Tage im Voraus", domain.MaxSeriesDays))
	}

	cancelled := map[uuid.UUID]struct{}{}
	moved := map[uuid.UUID]struct{}{}
	var anyRide uuid.UUID

	err = s.store.InTx(ctx, func(tx *postgres.Store) error {
		se, err := lockOwnSeries(ctx, tx, me, id)
		if err != nil {
			return err
		}
		vehicle, err := tx.OwnVehicle(ctx, me, se.VehicleID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Invalid("vehicleId", "Das Auto dieser Serie wurde gelöscht. Beende die Serie und leg eine neue an.")
		} else if err != nil {
			return err
		}
		if in.Seats < 1 || in.Seats > vehicle.MaxPassengers() {
			return domain.Invalid("seats", fmt.Sprintf("Freie Plätze: 1 bis %d", vehicle.MaxPassengers()))
		}
		first := domain.DateIn(se.ValidFrom, domain.Berlin)
		if first.Before(today) {
			first = today
		}
		if until.Before(first) {
			return domain.Invalid("until", "Das Enddatum liegt vor dem ersten Termin")
		}

		slot := func(d time.Time) (dep, arr time.Time) {
			arr = time.Date(d.Year(), d.Month(), d.Day(), clock.Hour(), clock.Minute(), 0, 0, domain.Berlin)
			dep = arr.Add(-time.Duration(se.DurationS) * time.Second).Truncate(time.Minute)
			return dep, arr
		}
		wanted := map[string]time.Time{}
		for _, d := range domain.SeriesDates(first, until, weekdays) {
			wanted[d.Format("2006-01-02")] = d
		}

		rides, err := tx.SeriesRidesSince(ctx, id, today)
		if err != nil {
			return err
		}
		for _, r := range rides {
			key := r.ArrivalAt.In(domain.Berlin).Format("2006-01-02")
			d, keep := wanted[key]
			delete(wanted, key) // Tag hat schon eine Fahrt, auch eine abgesagte
			if r.Status != domain.RidePlanned || !r.DepartureAt.After(now) {
				continue
			}
			anyRide = r.ID
			users, err := tx.ActiveParticipantIDs(ctx, r.ID)
			if err != nil {
				return err
			}
			if !keep {
				if err := tx.SetRideStatus(ctx, r.ID, domain.RideCancelled); err != nil {
					return err
				}
				for _, u := range users {
					cancelled[u] = struct{}{}
				}
				continue
			}
			dep, arr := slot(d)
			if !dep.After(now) {
				dep, arr = r.DepartureAt, r.ArrivalAt // die neue Zeit läge in der Vergangenheit
			}
			if dep.Equal(r.DepartureAt) && in.Seats == r.SeatsOffered {
				continue
			}
			if in.Seats < r.SeatsOffered {
				taken, err := tx.CountConfirmed(ctx, r.ID)
				if err != nil {
					return err
				}
				if taken > in.Seats {
					return domain.Invalid("seats", fmt.Sprintf("Am %s fahren schon %d Personen mit. Weniger Plätze gehen nicht.",
						r.DepartureAt.In(domain.Berlin).Format("02.01."), taken))
				}
			}
			if err := tx.SetRideSchedule(ctx, r.ID, dep, arr, in.Seats); err != nil {
				return err
			}
			if !dep.Equal(r.DepartureAt) {
				for _, u := range users {
					moved[u] = struct{}{}
				}
			}
		}

		for _, d := range wanted {
			dep, arr := slot(d)
			if !dep.After(now) {
				continue
			}
			rid, err := tx.CreateRide(ctx, domain.Ride{
				RouteID: se.RouteID, VehicleID: se.VehicleID, SeriesID: uuid.NullUUID{UUID: id, Valid: true},
				DepartureAt: dep, ArrivalAt: arr, SeatsOffered: in.Seats,
			})
			if err != nil {
				return err
			}
			anyRide = rid
		}

		se.ValidUntil, se.Weekdays, se.ArrivalTime, se.SeatsOffered = until, weekdays, in.ArrivalTime, in.Seats
		return tx.UpdateSeries(ctx, se)
	})
	if err != nil {
		return err
	}

	s.notifier.Notify(ctx, slices.Collect(maps.Keys(cancelled)), Notice{
		Kind: domain.NotifyRideCancelled, RideID: anyRide,
		Title: "Termine abgesagt",
		Body:  "Bei einer regelmäßigen Fahrt, bei der du dabei bist, fallen einzelne Termine weg.",
	})
	for u := range cancelled {
		delete(moved, u)
	}
	s.notifier.Notify(ctx, slices.Collect(maps.Keys(moved)), Notice{
		Kind: domain.NotifyRideChanged, RideID: anyRide,
		Title: "Neue Uhrzeit",
		Body:  "Eine regelmäßige Fahrt, bei der du dabei bist, kommt jetzt um " + in.ArrivalTime + " Uhr an.",
	})
	return nil
}

func (s *Rides) EndSeries(ctx context.Context, me, id uuid.UUID) error {
	var notify map[uuid.UUID]struct{}
	var anyRide uuid.UUID
	err := s.store.InTx(ctx, func(tx *postgres.Store) error {
		if _, err := lockOwnSeries(ctx, tx, me, id); err != nil {
			return err
		}
		var err error
		notify, anyRide, err = s.cancelSeriesLocked(ctx, tx, me, id)
		return err
	})
	if err != nil {
		return err
	}
	s.notifySeriesCancelled(ctx, notify, anyRide)
	return nil
}

func (s *Rides) cancelSeriesLocked(ctx context.Context, tx *postgres.Store, me, seriesID uuid.UUID) (map[uuid.UUID]struct{}, uuid.UUID, error) {
	notify := map[uuid.UUID]struct{}{}
	ids, err := tx.FutureSeriesRides(ctx, seriesID)
	if err != nil {
		return nil, uuid.Nil, err
	}
	var last uuid.UUID
	for _, id := range ids {
		_, users, err := s.cancelLocked(ctx, tx, me, id)
		if err != nil {
			return nil, uuid.Nil, err
		}
		for _, u := range users {
			notify[u] = struct{}{}
		}
		last = id
	}
	return notify, last, nil
}

func (s *Rides) notifySeriesCancelled(ctx context.Context, notify map[uuid.UUID]struct{}, rideID uuid.UUID) {
	s.notifier.Notify(ctx, slices.Collect(maps.Keys(notify)), Notice{
		Kind: domain.NotifyRideCancelled, RideID: rideID,
		Title: "Fahrtserie abgesagt",
		Body:  "Alle weiteren Termine einer regelmäßigen Fahrt, bei der du dabei bist, finden nicht statt.",
	})
}
