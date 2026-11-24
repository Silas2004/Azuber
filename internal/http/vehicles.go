package httpapi

// Fahrzeuge des angemeldeten Nutzers.

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// vehicleDTO wird für Antworten und als Request-Body (Anlegen/Ändern) genutzt.
type vehicleDTO struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Color       string          `json:"color"`
	Seats       int             `json:"seats"`
	FuelType    domain.FuelType `json:"fuelType"`
	Consumption float64         `json:"consumption"`
}

func toVehicle(v domain.Vehicle) vehicleDTO {
	return vehicleDTO{v.ID, v.Name, v.Color, v.Seats, v.FuelType, v.Consumption}
}

// domain wandelt den Request-Body in ein Domain-Fahrzeug (OwnerID setzt der Service).
func (d vehicleDTO) domain() domain.Vehicle {
	return domain.Vehicle{
		ID: d.ID, Name: d.Name, Color: d.Color,
		Seats: d.Seats, FuelType: d.FuelType, Consumption: d.Consumption,
	}
}

// ---------- Handler ----------

func (h *Handler) listVehicles(r *http.Request) (any, error) {
	vs, err := h.vehicles.List(r.Context(), me(r))
	return mapSlice(vs, toVehicle), err
}

func (h *Handler) createVehicle(r *http.Request) (any, error) {
	in, err := decode[vehicleDTO](r)
	if err != nil {
		return nil, err
	}
	v, err := h.vehicles.Create(r.Context(), me(r), in.domain())
	return toVehicle(v), err
}

func (h *Handler) updateVehicle(r *http.Request) (any, error) {
	id, err := uuidParam(r, "id")
	if err != nil {
		return nil, err
	}
	in, err := decode[vehicleDTO](r)
	if err != nil {
		return nil, err
	}
	in.ID = id
	v, err := h.vehicles.Update(r.Context(), me(r), in.domain())
	return toVehicle(v), err
}

func (h *Handler) deleteVehicle(r *http.Request) error {
	id, err := uuidParam(r, "id")
	if err != nil {
		return err
	}
	return h.vehicles.Delete(r.Context(), me(r), id)
}
