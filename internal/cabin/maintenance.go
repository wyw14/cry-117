package cabin

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type MaintenanceService struct {
	registry *Registry
	now      func() time.Time
}

func NewMaintenanceService(registry *Registry) *MaintenanceService {
	return &MaintenanceService{registry: registry, now: time.Now}
}

func (s *MaintenanceService) Complete(cabinID model.CabinID, hold time.Duration) (model.Cabin, error) {
	if hold < 0 {
		return model.Cabin{}, fmt.Errorf("maintenance hold cannot be negative")
	}
	cabin, ok := s.registry.Get(cabinID)
	if !ok {
		return model.Cabin{}, fmt.Errorf("cabin %s not found", cabinID)
	}
	cabin.EquipmentRevision++
	cabin.MaintenanceUntil = s.now().UTC().Add(hold)
	if err := s.registry.Update(cabin, "cabin.maintenance.completed"); err != nil {
		return model.Cabin{}, err
	}
	return cabin, nil
}

func (s *MaintenanceService) Eligible(cabinID model.CabinID, at time.Time) (bool, time.Duration, error) {
	cabin, ok := s.registry.Get(cabinID)
	if !ok {
		return false, 0, fmt.Errorf("cabin %s not found", cabinID)
	}
	if at.IsZero() {
		at = s.now().UTC()
	}
	if cabin.MaintenanceUntil.IsZero() || !at.Before(cabin.MaintenanceUntil) {
		return true, 0, nil
	}
	return false, cabin.MaintenanceUntil.Sub(at), nil
}
