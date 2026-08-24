package cabin

import (
	"fmt"

	"github.com/wyw14/cry-117/internal/model"
)

type AssignmentService struct {
	registry *Registry
}

func NewAssignmentService(registry *Registry) *AssignmentService {
	return &AssignmentService{registry: registry}
}

func (s *AssignmentService) Assign(cabinID model.CabinID, slot model.Slot) (model.Cabin, error) {
	if slot.Owner != cabinID {
		return model.Cabin{}, fmt.Errorf("slot %s is not reserved for cabin %s", slot.ID, cabinID)
	}
	cabin, ok := s.registry.Get(cabinID)
	if !ok {
		return model.Cabin{}, fmt.Errorf("cabin %s not found", cabinID)
	}
	if cabin.InTransit && cabin.SlotID != slot.ID {
		return model.Cabin{}, fmt.Errorf("cabin %s already occupies slot %s", cabinID, cabin.SlotID)
	}
	cabin.InTransit = true
	cabin.SlotID = slot.ID
	if err := s.registry.Update(cabin, "cabin.assigned"); err != nil {
		return model.Cabin{}, err
	}
	return cabin, nil
}

func (s *AssignmentService) Arrive(cabinID model.CabinID, slotID model.SlotID) (model.Cabin, error) {
	cabin, ok := s.registry.Get(cabinID)
	if !ok {
		return model.Cabin{}, fmt.Errorf("cabin %s not found", cabinID)
	}
	if !cabin.InTransit || cabin.SlotID != slotID {
		return model.Cabin{}, fmt.Errorf("cabin %s does not occupy slot %s", cabinID, slotID)
	}
	cabin.InTransit = false
	cabin.SlotID = ""
	if err := s.registry.Update(cabin, "cabin.arrived"); err != nil {
		return model.Cabin{}, err
	}
	return cabin, nil
}
