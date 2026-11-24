package domain

import "math"

// FuelPrices: Preis in Euro pro Liter bzw. pro kWh je Kraftstoffart.
type FuelPrices map[FuelType]float64

// DefaultFuelPrices gelten, wenn keine FUEL_PRICE_* Variablen gesetzt sind.
var DefaultFuelPrices = FuelPrices{
	FuelPetrol:   1.85,
	FuelDiesel:   1.70,
	FuelHybrid:   1.85,
	FuelLPG:      1.05,
	FuelElectric: 0.40,
}

// For liefert den Preis für f, bei unbekannter Art den Benzinpreis.
func (p FuelPrices) For(f FuelType) float64 {
	if v, ok := p[f]; ok {
		return v
	}
	return DefaultFuelPrices[FuelPetrol]
}

// CO2PerCarKmKg: grober Durchschnitt für einen Pkw (kg CO₂ pro km).
const CO2PerCarKmKg = 0.15

// TripCostCents: Spritkosten der ganzen Fahrt in Cent.
func TripCostCents(distanceM int, consumptionPer100 float64, pricePerUnit float64) int {
	km := float64(distanceM) / 1000
	return int(math.Round(km * consumptionPer100 / 100 * pricePerUnit * 100))
}

// SplitCents teilt die Kosten auf alle Personen auf und rundet auf 10 Cent.
func SplitCents(totalCents, persons int) int {
	if persons < 1 {
		persons = 1
	}
	share := float64(totalCents) / float64(persons)
	return int(math.Round(share/10) * 10)
}

// CO2SavedKg: CO₂, das ein nicht gefahrenes Auto auf dieser Strecke gespart hat.
func CO2SavedKg(distanceM int) float64 {
	return float64(distanceM) / 1000 * CO2PerCarKmKg
}
