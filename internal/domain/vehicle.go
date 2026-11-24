package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// FuelType bestimmt den Preis pro Einheit (siehe FuelPrices).
type FuelType string

const (
	FuelPetrol   FuelType = "benzin"
	FuelDiesel   FuelType = "diesel"
	FuelElectric FuelType = "elektro" // Verbrauch in kWh / 100 km
	FuelHybrid   FuelType = "hybrid"
	FuelLPG      FuelType = "lpg"
)

func (f FuelType) Valid() bool {
	switch f {
	case FuelPetrol, FuelDiesel, FuelElectric, FuelHybrid, FuelLPG:
		return true
	}
	return false
}

// Vehicle ist ein Auto eines Nutzers. Gelöscht wird nur weich (deleted_at),
// weil vergangene Fahrten weiter darauf verweisen.
type Vehicle struct {
	ID          uuid.UUID `db:"id"`
	OwnerID     uuid.UUID `db:"owner_id"`
	Name        string    `db:"name"`
	Color       string    `db:"color"`
	Seats       int       `db:"seats"` // inkl. Fahrersitz
	FuelType    FuelType  `db:"fuel_type"`
	Consumption float64   `db:"consumption"` // l bzw. kWh pro 100 km
}

// MaxPassengers: alle Sitze außer dem Fahrersitz.
func (v Vehicle) MaxPassengers() int { return v.Seats - 1 }

// Normalize prüft die Eingaben, bevor sie in die DB gehen (Fehler mit Feldnamen für den Client).
func (v *Vehicle) Normalize() error {
	v.Name = strings.TrimSpace(v.Name)
	v.Color = strings.TrimSpace(v.Color)
	switch {
	case utf8.RuneCountInString(v.Name) > 40:
		return Invalid("name", "Name zu lang")
	case utf8.RuneCountInString(v.Color) > 20:
		return Invalid("color", "Farbe zu lang")
	case v.Seats < 2 || v.Seats > 9:
		return Invalid("seats", "Sitzplätze: 2 bis 9")
	case !v.FuelType.Valid():
		return Invalid("fuelType", "Unbekannte Kraftstoffart")
	case v.Consumption <= 0 || v.Consumption > 40:
		return Invalid("consumption", "Verbrauch: größer 0 und höchstens 40")
	}
	return nil
}
