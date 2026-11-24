package httpapi

// Fahrten suchen, anbieten, mitfahren, bewerten sowie Strecken- und Kostenschätzung.

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/service"
)

// driverDTO: Fahrer-Infos auf der Fahrtkarte.
type driverDTO struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Rating *float64  `json:"rating"` // null = noch keine Bewertung
	Trips  int       `json:"trips"`
}

// rideVehicleDTO: was Mitfahrer zum Erkennen des Autos brauchen.
type rideVehicleDTO struct {
	Color string `json:"color"`
}

// rideDTO: eine Fahrt aus Sicht des angemeldeten Nutzers (isDriver, myStatus).
type rideDTO struct {
	ID                uuid.UUID         `json:"id"`
	Status            domain.RideStatus `json:"status"`
	Recurring         bool              `json:"recurring"`
	SeriesID          *uuid.UUID        `json:"seriesId"` // nur für den Fahrer, sonst null
	DepartureAt       time.Time         `json:"departureAt"`
	ArrivalAt         time.Time         `json:"arrivalAt"`
	Start             string            `json:"start"`
	StartDetail       string            `json:"startDetail"`
	Destination       string            `json:"destination"`
	DestinationDetail string            `json:"destinationDetail"`
	DistanceKm        float64           `json:"distanceKm"`
	DurationMin       int               `json:"durationMin"`
	SeatsOffered      int               `json:"seatsOffered"`
	FreeSeats         int               `json:"freeSeats"`
	PriceCents        int               `json:"priceCents"`
	Vehicle           rideVehicleDTO    `json:"vehicle"`
	Driver            driverDTO         `json:"driver"`
	IsDriver          bool              `json:"isDriver"`
	MyStatus          *string           `json:"myStatus"` // angefragt | bestaetigt | abgelehnt | storniert | null
}

func toRide(r domain.RideView, me uuid.UUID, prices domain.FuelPrices) rideDTO {
	return rideDTO{
		ID: r.ID, Status: r.Status, Recurring: r.SeriesID.Valid,
		DepartureAt: r.DepartureAt, ArrivalAt: r.ArrivalAt,
		Start: r.Start, StartDetail: r.StartDetail,
		Destination: r.Destination, DestinationDetail: r.DestinationDetail,
		DistanceKm: km(r.DistanceM), DurationMin: minutes(r.DurationS),
		SeatsOffered: r.SeatsOffered, FreeSeats: r.FreeSeats(),
		PriceCents: r.PricePerPersonCents(prices),
		Vehicle:    rideVehicleDTO{Color: r.VehicleColor},
		Driver: driverDTO{
			ID: r.DriverID, Name: r.DriverName, Trips: r.DriverTrips,
			Rating: ptr(round1(r.DriverRating.Float64), r.DriverRating.Valid),
		},
		SeriesID: ptr(r.SeriesID.UUID, r.SeriesID.Valid && r.DriverID == me),
		IsDriver: r.DriverID == me,
		MyStatus: ptr(r.MyStatus.String, r.MyStatus.Valid),
	}
}

// toRides wandelt eine Liste Fahrten für den angemeldeten Nutzer um.
func (h *Handler) toRides(r *http.Request, list []domain.RideView) []rideDTO {
	uid := me(r)
	return mapSlice(list, func(v domain.RideView) rideDTO { return toRide(v, uid, h.prices) })
}

// participantDTO: ein Mitfahrer in der Teilnehmerliste einer Fahrt.
type participantDTO struct {
	UserID    uuid.UUID                  `json:"userId"`
	Name      string                     `json:"name"`
	Status    domain.ParticipationStatus `json:"status"`
	UpdatedAt time.Time                  `json:"updatedAt"`
}

func toParticipant(p domain.Participation) participantDTO {
	return participantDTO{p.UserID, p.DisplayName, p.Status, p.UpdatedAt}
}

// ---------- Handler ----------

// searchRides: Query-Parameter start, destination, from (RFC3339), days, minSeats.
func (h *Handler) searchRides(r *http.Request) (any, error) {
	q := r.URL.Query()
	in := service.SearchInput{Start: q.Get("start"), Destination: q.Get("destination")}
	if v := q.Get("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return nil, domain.Invalid("from", "RFC3339-Zeitpunkt erwartet")
		}
		in.From = t
	}
	in.Days, _ = strconv.Atoi(q.Get("days"))
	in.MinSeats, _ = strconv.Atoi(q.Get("minSeats"))
	list, err := h.rides.Search(r.Context(), me(r), in)
	return h.toRides(r, list), err
}

// myRides: eigene Fahrten getrennt nach Fahrer und Mitfahrer.
func (h *Handler) myRides(r *http.Request) (any, error) {
	m, err := h.rides.Mine(r.Context(), me(r))
	return map[string]any{
		"asDriver":    h.toRides(r, m.AsDriver),
		"asPassenger": h.toRides(r, m.AsPassenger),
	}, err
}

// offerRide legt eine einmalige Fahrt oder eine Serie (weekdays gesetzt) an.
func (h *Handler) offerRide(r *http.Request) (any, error) {
	in, err := decode[struct {
		VehicleID         uuid.UUID `json:"vehicleId"`
		Start             string    `json:"start"`
		StartDetail       string    `json:"startDetail"`
		Destination       string    `json:"destination"`
		DestinationDetail string    `json:"destinationDetail"`
		Date              string    `json:"date"`
		ArrivalTime       string    `json:"arrivalTime"`
		Seats             int       `json:"seats"`
		Weekdays          []int     `json:"weekdays"`
		Until             string    `json:"until"`
	}](r)
	if err != nil {
		return nil, err
	}
	ids, err := h.rides.Offer(r.Context(), me(r), service.OfferInput(in))
	return map[string]any{"rideIds": ids}, err
}

func (h *Handler) getRide(r *http.Request) (any, error) {
	id, err := uuidParam(r, "id")
	if err != nil {
		return nil, err
	}
	ride, err := h.rides.Get(r.Context(), me(r), id)
	return toRide(ride, me(r), h.prices), err
}

// rideAction: Aktion ohne Body auf /rides/{id}/…, z. B. Platz anfragen.
func (h *Handler) rideAction(fn func(r *http.Request, me, rideID uuid.UUID) error) action {
	return func(r *http.Request) error {
		id, err := uuidParam(r, "id")
		if err != nil {
			return err
		}
		return fn(r, me(r), id)
	}
}

func (h *Handler) cancelRide(r *http.Request, me, id uuid.UUID) error {
	if r.URL.Query().Get("series") == "true" {
		return h.rides.CancelSeries(r.Context(), me, id)
	}
	return h.rides.Cancel(r.Context(), me, id)
}

func (h *Handler) requestSeat(r *http.Request, me, id uuid.UUID) error {
	return h.rides.RequestSeat(r.Context(), me, id)
}

func (h *Handler) leaveRide(r *http.Request, me, id uuid.UUID) error {
	return h.rides.LeaveRide(r.Context(), me, id)
}

// participants: Fahrer sieht alle Anfragen, Mitfahrer nur die bestätigten.
func (h *Handler) participants(r *http.Request) (any, error) {
	id, err := uuidParam(r, "id")
	if err != nil {
		return nil, err
	}
	list, err := h.rides.Participants(r.Context(), me(r), id)
	return mapSlice(list, toParticipant), err
}

// decide: Fahrer setzt eine Anfrage auf "bestaetigt" oder "abgelehnt".
func (h *Handler) decide(r *http.Request) error {
	rideID, err := uuidParam(r, "id")
	if err != nil {
		return err
	}
	userID, err := uuidParam(r, "userID")
	if err != nil {
		return err
	}
	in, err := decode[struct {
		Status domain.ParticipationStatus `json:"status"`
	}](r)
	if err != nil {
		return err
	}
	if in.Status != domain.PartConfirmed && in.Status != domain.PartDeclined {
		return domain.Invalid("status", "bestaetigt oder abgelehnt")
	}
	return h.rides.Decide(r.Context(), me(r), rideID, userID, in.Status == domain.PartConfirmed)
}

// rate: Mitfahrer bewertet den Fahrer nach der Fahrt.
func (h *Handler) rate(r *http.Request) error {
	id, err := uuidParam(r, "id")
	if err != nil {
		return err
	}
	in, err := decode[struct {
		Stars   int    `json:"stars"`
		Comment string `json:"comment"`
	}](r)
	if err != nil {
		return err
	}
	return h.rides.Rate(r.Context(), me(r), id, in.Stars, in.Comment)
}

// ---------- Serien ----------

// seriesDTO: eine eigene regelmäßige Fahrt.
type seriesDTO struct {
	ID                uuid.UUID `json:"id"`
	Start             string    `json:"start"`
	StartDetail       string    `json:"startDetail"`
	Destination       string    `json:"destination"`
	DestinationDetail string    `json:"destinationDetail"`
	DurationMin       int       `json:"durationMin"`
	Weekdays          []int     `json:"weekdays"`
	ArrivalTime       string    `json:"arrivalTime"`
	Seats             int       `json:"seats"`
	ValidFrom         string    `json:"validFrom"`
	ValidUntil        string    `json:"validUntil"`
	VehicleID         uuid.UUID `json:"vehicleId"`
	VehicleColor      string    `json:"vehicleColor"`
	UpcomingRides     int       `json:"upcomingRides"`
	NextDepartureAt   time.Time `json:"nextDepartureAt"`
}

func toSeries(s domain.SeriesView) seriesDTO {
	return seriesDTO{
		ID: s.ID, Start: s.Start, StartDetail: s.StartDetail,
		Destination: s.Destination, DestinationDetail: s.DestinationDetail,
		DurationMin: minutes(s.DurationS), Weekdays: s.Weekdays.Days(),
		ArrivalTime: s.ArrivalTime, Seats: s.SeatsOffered,
		ValidFrom: s.ValidFrom.Format("2006-01-02"), ValidUntil: s.ValidUntil.Format("2006-01-02"),
		VehicleID: s.VehicleID, VehicleColor: s.VehicleColor,
		UpcomingRides: s.UpcomingRides, NextDepartureAt: s.NextDeparture,
	}
}

func (h *Handler) listSeries(r *http.Request) (any, error) {
	list, err := h.rides.MySeries(r.Context(), me(r))
	return mapSlice(list, toSeries), err
}

// updateSeries: Uhrzeit, Plätze, Wochentage und Enddatum ändern. Gilt für alle kommenden Termine.
func (h *Handler) updateSeries(r *http.Request) error {
	id, err := uuidParam(r, "id")
	if err != nil {
		return err
	}
	in, err := decode[struct {
		ArrivalTime string `json:"arrivalTime"`
		Seats       int    `json:"seats"`
		Weekdays    []int  `json:"weekdays"`
		Until       string `json:"until"`
	}](r)
	if err != nil {
		return err
	}
	return h.rides.UpdateSeries(r.Context(), me(r), id, service.SeriesInput(in))
}

func (h *Handler) endSeries(r *http.Request) error {
	id, err := uuidParam(r, "id")
	if err != nil {
		return err
	}
	return h.rides.EndSeries(r.Context(), me(r), id)
}

// ---------- Kosten & Strecke ----------

// estimateRoute: Distanz und Fahrzeit für den Assistenten "Fahrt anbieten".
func (h *Handler) estimateRoute(r *http.Request) (any, error) {
	q := r.URL.Query()
	est, err := h.rides.Estimate(r.Context(), q.Get("start"), q.Get("destination"))
	return map[string]any{"distanceKm": km(est.DistanceM), "durationMin": minutes(est.DurationS)}, err
}

// autocomplete: Adressvorschläge für Start/Ziel. Unter 3 Zeichen fragen wir Google gar nicht erst.
func (h *Handler) autocomplete(r *http.Request) (any, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < 3 || len(q) > 200 {
		return []string{}, nil
	}
	list, err := h.places.Suggest(r.Context(), q)
	if err != nil {
		// Vorschläge sind nur eine Hilfe: bei Google-Fehlern loggen und leer antworten.
		h.log.Warn("autocomplete fehlgeschlagen", "err", err)
		return []string{}, nil
	}
	return list, nil
}

// costEstimate: Spritgeld-Rechner. distanceKm, persons, consumption, fuelType.
func (h *Handler) costEstimate(r *http.Request) (any, error) {
	q := r.URL.Query()
	dist, err1 := strconv.ParseFloat(q.Get("distanceKm"), 64)
	persons, err2 := strconv.Atoi(q.Get("persons"))
	cons, err3 := strconv.ParseFloat(q.Get("consumption"), 64)
	if err1 != nil || err2 != nil || err3 != nil ||
		dist <= 0 || dist > 1000 || persons < 1 || persons > 9 || cons <= 0 || cons > 40 {
		return nil, domain.Invalid("query", "distanceKm (1–1000), persons (1–9), consumption (>0)")
	}
	fuel := domain.FuelType(q.Get("fuelType"))
	if !fuel.Valid() {
		fuel = domain.FuelPetrol
	}
	price := h.prices.For(fuel)
	total := domain.TripCostCents(int(dist*1000), cons, price)
	return map[string]any{
		"totalCents":     total,
		"perPersonCents": domain.SplitCents(total, persons),
		"pricePerUnit":   price,
	}, nil
}
