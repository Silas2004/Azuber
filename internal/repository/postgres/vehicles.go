package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// vehicleCols: Spalten, die in domain.Vehicle landen.
const vehicleCols = `id, owner_id, name, color, seats, fuel_type, consumption`

func (s *Store) VehiclesByOwner(ctx context.Context, ownerID uuid.UUID) ([]domain.Vehicle, error) {
	vs := []domain.Vehicle{}
	err := s.sel(ctx, &vs, `SELECT `+vehicleCols+` FROM vehicles
		WHERE owner_id = $1 AND deleted_at IS NULL ORDER BY created_at`, ownerID)
	return vs, err
}

// OwnVehicle liefert ein nicht gelöschtes Auto des Nutzers, sonst ErrNotFound.
func (s *Store) OwnVehicle(ctx context.Context, ownerID, id uuid.UUID) (domain.Vehicle, error) {
	var v domain.Vehicle
	err := s.get(ctx, &v, `SELECT `+vehicleCols+` FROM vehicles
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`, id, ownerID)
	return v, err
}

func (s *Store) CreateVehicle(ctx context.Context, v domain.Vehicle) (domain.Vehicle, error) {
	var out domain.Vehicle
	err := s.get(ctx, &out, `
		INSERT INTO vehicles (owner_id, name, color, seats, fuel_type, consumption)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+vehicleCols,
		v.OwnerID, v.Name, v.Color, v.Seats, v.FuelType, v.Consumption)
	return out, err
}

func (s *Store) UpdateVehicle(ctx context.Context, v domain.Vehicle) (domain.Vehicle, error) {
	var out domain.Vehicle
	err := s.get(ctx, &out, `
		UPDATE vehicles SET name = $3, color = $4, seats = $5, fuel_type = $6, consumption = $7
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL RETURNING `+vehicleCols,
		v.ID, v.OwnerID, v.Name, v.Color, v.Seats, v.FuelType, v.Consumption)
	return out, err
}

// DeleteVehicle löscht weich (deleted_at), alte Fahrten behalten ihr Auto.
func (s *Store) DeleteVehicle(ctx context.Context, ownerID, id uuid.UUID) error {
	return s.execOne(ctx,
		`UPDATE vehicles SET deleted_at = now() WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL`,
		id, ownerID)
}

// HasUpcomingRides: Ein Auto mit geplanten Fahrten darf nicht gelöscht werden.
func (s *Store) HasUpcomingRides(ctx context.Context, vehicleID uuid.UUID) (bool, error) {
	var ok bool
	err := s.get(ctx, &ok, `SELECT EXISTS (SELECT 1 FROM rides
		WHERE vehicle_id = $1 AND status = 'geplant' AND departure_at > now())`, vehicleID)
	return ok, err
}
