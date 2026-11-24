package domain

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, Berlin) }

func TestWeekdays(t *testing.T) {
	w, err := WeekdaysFrom([]int{1, 3, 7}) // Mo, Mi, So
	if err != nil {
		t.Fatal(err)
	}
	for d, want := range map[time.Weekday]bool{
		time.Monday: true, time.Tuesday: false, time.Wednesday: true, time.Sunday: true, time.Saturday: false,
	} {
		if got := w.Has(d); got != want {
			t.Errorf("Has(%v) = %v, want %v", d, got, want)
		}
	}
	for _, bad := range [][]int{{0}, {8}, {-1}} {
		if _, err := WeekdaysFrom(bad); err == nil {
			t.Errorf("WeekdaysFrom(%v): Fehler erwartet", bad)
		}
	}
}

func TestSeriesDates(t *testing.T) {
	w, _ := WeekdaysFrom([]int{1, 3}) // Mo + Mi
	got := SeriesDates(date(2026, 11, 16), date(2026, 11, 29), w)
	want := []time.Time{date(2026, 11, 16), date(2026, 11, 18), date(2026, 11, 23), date(2026, 11, 25)}
	if !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Errorf("SeriesDates = %v, want %v", got, want)
	}
	if got := SeriesDates(date(2026, 11, 17), date(2026, 11, 17), w); len(got) != 0 {
		t.Errorf("Dienstag allein: keine Termine erwartet, got %v", got)
	}
}

func TestTripCostAndSplit(t *testing.T) {
	// 100 km, 6 l/100 km, 2 €/l = 12 €
	if got := TripCostCents(100_000, 6, 2.0); got != 1200 {
		t.Errorf("TripCostCents = %d, want 1200", got)
	}
	for _, c := range []struct{ total, persons, want int }{
		{1200, 4, 300},
		{1000, 3, 330}, // 333,3 → auf 10 Cent gerundet
		{1000, 0, 1000},
		{0, 3, 0},
	} {
		if got := SplitCents(c.total, c.persons); got != c.want {
			t.Errorf("SplitCents(%d, %d) = %d, want %d", c.total, c.persons, got, c.want)
		}
	}
}

func TestComputeStats(t *testing.T) {
	prices := FuelPrices{FuelPetrol: 2.0}
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, Berlin)
	base := PastRide{DistanceM: 100_000, Consumption: 6, FuelType: FuelPetrol, SeatsOffered: 3}
	// Gesamtkosten 1200 Cent, Anteil pro Person 1200 / 4 = 300 Cent.

	driver := base
	driver.AsDriver, driver.Passengers, driver.ArrivalAt = true, 2, date(2026, 11, 2)
	passenger := base
	passenger.Passengers, passenger.ArrivalAt = 1, date(2026, 10, 30) // Vormonat
	empty := base
	empty.AsDriver, empty.ArrivalAt = true, date(2026, 11, 3) // ohne Mitfahrer → zählt nicht

	s := ComputeStats([]PastRide{driver, passenger, empty}, prices, now)
	if s.SharedRides != 2 || s.SharedThisMonth != 1 {
		t.Errorf("SharedRides/ThisMonth = %d/%d, want 2/1", s.SharedRides, s.SharedThisMonth)
	}
	// Fahrer: 2 × 300 = 600. Mitfahrer: 1200 − 300 = 900.
	if s.SavedCents != 1500 {
		t.Errorf("SavedCents = %d, want 1500", s.SavedCents)
	}
	// Fahrer: 100 km × 0,15 × 2 = 30 kg. Mitfahrer: 15 kg.
	if s.CO2SavedKg < 44.99 || s.CO2SavedKg > 45.01 {
		t.Errorf("CO2SavedKg = %v, want 45", s.CO2SavedKg)
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	for in, want := range map[string]string{"  Lena_M ": "Lena_M", "Jörg.K": "Jörg.K", "abc": "abc"} {
		got, err := NormalizeDisplayName(in)
		if err != nil || got != want {
			t.Errorf("NormalizeDisplayName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"ab", "einnameder21zeichenha", "mit leer", "<script>", ""} {
		if _, err := NormalizeDisplayName(in); !errors.Is(err, ErrInvalidDisplayName) {
			t.Errorf("NormalizeDisplayName(%q): ErrInvalidDisplayName erwartet, got %v", in, err)
		}
	}
}

func TestVehicleNormalize(t *testing.T) {
	ok := Vehicle{Color: "  Weiß ", Seats: 5, FuelType: FuelDiesel, Consumption: 5.5}
	if err := ok.Normalize(); err != nil || ok.Color != "Weiß" {
		t.Fatalf("gültiges Auto: err=%v color=%q", err, ok.Color)
	}
	if ok.MaxPassengers() != 4 {
		t.Errorf("MaxPassengers = %d, want 4", ok.MaxPassengers())
	}
	for field, v := range map[string]Vehicle{
		"seats":       {Seats: 1, FuelType: FuelDiesel, Consumption: 5},
		"fuelType":    {Seats: 5, FuelType: "kerosin", Consumption: 5},
		"consumption": {Seats: 5, FuelType: FuelDiesel, Consumption: 0},
		"color":       {Seats: 5, FuelType: FuelDiesel, Consumption: 5, Color: "eine sehr sehr lange Farbe"},
	} {
		var ve *ValidationError
		if err := v.Normalize(); !errors.As(err, &ve) || ve.Field != field {
			t.Errorf("Feld %s: ValidationError erwartet, got %v", field, err)
		}
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Now()
	fresh := Session{CreatedAt: now.Add(-24 * time.Hour), LastUsedAt: now}
	idle := Session{CreatedAt: now.Add(-40 * 24 * time.Hour), LastUsedAt: now.Add(-31 * 24 * time.Hour)}
	old := Session{CreatedAt: now.Add(-91 * 24 * time.Hour), LastUsedAt: now}
	if fresh.IsExpired(now) || !idle.IsExpired(now) || !old.IsExpired(now) {
		t.Errorf("fresh=%v idle=%v old=%v; want false/true/true",
			fresh.IsExpired(now), idle.IsExpired(now), old.IsExpired(now))
	}
}
