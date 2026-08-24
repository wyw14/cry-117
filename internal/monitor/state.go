package monitor

import (
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/interlock"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
	"github.com/wyw14/cry-117/internal/operation"
	"github.com/wyw14/cry-117/internal/weather"
)

type StateService struct {
	operations *operation.Repository
	cabins     *cabin.Registry
	slots      *line.SlotManager
	weather    *weather.Window
	arbiter    *interlock.Arbiter
	owners     *drive.OwnershipManager
}

func NewStateService(operations *operation.Repository, cabins *cabin.Registry, slots *line.SlotManager, weatherWindow *weather.Window, arbiter *interlock.Arbiter, owners *drive.OwnershipManager) *StateService {
	return &StateService{operations: operations, cabins: cabins, slots: slots, weather: weatherWindow, arbiter: arbiter, owners: owners}
}

func (s *StateService) Snapshot() model.PublicState {
	return model.PublicState{
		Safety:     s.arbiter.Level(),
		Owner:      s.owners.Snapshot().Owner,
		Operations: s.operations.List(),
		Cabins:     s.cabins.Snapshot(),
		Slots:      s.slots.Snapshot(),
		Weather:    s.weather.Recent(time.Now().UTC().Add(-30 * time.Minute)),
		UpdatedAt:  time.Now().UTC(),
	}
}

func (s *StateService) Healthy() bool {
	state := s.Snapshot()
	if state.Owner == model.OwnerNone {
		return false
	}
	return s.slots.ValidateOccupancy(state.Cabins) == nil
}

func (s *StateService) InterlockFacts() []interlock.Fact {
	return s.arbiter.Facts()
}
