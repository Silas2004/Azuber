package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
)

// Vehicles: Autos des angemeldeten Nutzers verwalten.
type Vehicles struct{ store *postgres.Store }

func NewVehicles(store *postgres.Store) *Vehicles { return &Vehicles{store: store} }

func (s *Vehicles) List(ctx context.Context, me uuid.UUID) ([]domain.Vehicle, error) {
	return s.store.VehiclesByOwner(ctx, me)
}

func (s *Vehicles) Create(ctx context.Context, me uuid.UUID, v domain.Vehicle) (domain.Vehicle, error) {
	v.OwnerID = me
	if err := v.Normalize(); err != nil {
		return v, err
	}
	return s.store.CreateVehicle(ctx, v)
}

func (s *Vehicles) Update(ctx context.Context, me uuid.UUID, v domain.Vehicle) (domain.Vehicle, error) {
	v.OwnerID = me
	if err := v.Normalize(); err != nil {
		return v, err
	}
	return s.store.UpdateVehicle(ctx, v)
}

// Delete geht nur, wenn mit dem Auto keine Fahrten mehr geplant sind.
func (s *Vehicles) Delete(ctx context.Context, me, id uuid.UUID) error {
	if _, err := s.store.OwnVehicle(ctx, me, id); err != nil {
		return err
	}
	busy, err := s.store.HasUpcomingRides(ctx, id)
	if err != nil {
		return err
	}
	if busy {
		return domain.Invalid("vehicle", "Mit diesem Auto sind noch Fahrten geplant. Sag sie zuerst ab.")
	}
	return s.store.DeleteVehicle(ctx, me, id)
}
