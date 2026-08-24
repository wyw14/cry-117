package station

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/grip"
	"github.com/wyw14/cry-117/internal/interlock"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
)

type Admission struct {
	safety      *interlock.SafetyService
	grip        *grip.Service
	slots       *line.SlotManager
	assignments *cabin.AssignmentService
}

func NewAdmission(safety *interlock.SafetyService, gripService *grip.Service, slots *line.SlotManager, assignments *cabin.AssignmentService) *Admission {
	return &Admission{safety: safety, grip: gripService, slots: slots, assignments: assignments}
}

func (a *Admission) Admit(cabinID model.CabinID, at time.Time) (model.Cabin, model.Slot, error) {
	if err := a.safety.RequireDeparture(); err != nil {
		return model.Cabin{}, model.Slot{}, err
	}
	if _, err := a.grip.Authorize(cabinID, at); err != nil {
		return model.Cabin{}, model.Slot{}, err
	}
	// ReserveAny finds a free slot and claims it atomically under a single
	// write lock. The previous FirstAvailable -> Sleep -> Assign sequence was a
	// TOCTOU race: two neighbouring stations could both observe the central
	// segment free and then both succeed in claiming it, producing two owners
	// for one slot and triggering the emergency brake.
	slot, err := a.slots.ReserveAny(cabinID)
	if err != nil {
		return model.Cabin{}, model.Slot{}, err
	}
	cabinState, err := a.assignments.Assign(cabinID, slot)
	if err != nil {
		if releaseErr := a.slots.Release(slot.ID, cabinID, slot.Fence); releaseErr != nil {
			return model.Cabin{}, model.Slot{}, fmt.Errorf("assign cabin: %v; release slot: %w", err, releaseErr)
		}
		return model.Cabin{}, model.Slot{}, err
	}
	return cabinState, slot, nil
}

func (a *Admission) Arrive(cabinID model.CabinID) (model.Cabin, error) {
	slot, ok := a.slots.OccupiedBy(cabinID)
	if !ok {
		return model.Cabin{}, fmt.Errorf("cabin %s has no occupied slot", cabinID)
	}
	cabinState, err := a.assignments.Arrive(cabinID, slot.ID)
	if err != nil {
		return model.Cabin{}, err
	}
	if err := a.slots.Release(slot.ID, cabinID, slot.Fence); err != nil {
		return model.Cabin{}, err
	}
	return cabinState, nil
}
