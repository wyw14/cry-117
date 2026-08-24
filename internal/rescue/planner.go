package rescue

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
	"github.com/wyw14/cry-117/internal/weather"
)

type Planner struct {
	mu       sync.RWMutex
	cabins   *cabin.Registry
	slots    *line.SlotManager
	observed model.SafetyLevel
}

func NewPlanner(cabins *cabin.Registry, slots *line.SlotManager, weatherListener *weather.Listener) *Planner {
	return &Planner{cabins: cabins, slots: slots, observed: weatherListener.Current()}
}

func (p *Planner) Observe(level model.SafetyLevel, reading model.WeatherReading) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.observed = level
	return nil
}

func (p *Planner) Plan(operationID model.OperationID, fence uint64) (model.RescuePlan, error) {
	p.mu.RLock()
	weatherLevel := p.observed
	p.mu.RUnlock()
	slots := p.slots.Snapshot()
	cabins := p.cabins.Snapshot()
	byID := make(map[model.CabinID]model.Cabin, len(cabins))
	for _, cabinState := range cabins {
		byID[cabinState.ID] = cabinState
	}
	plan := model.RescuePlan{
		ID:          model.NewRescueID(),
		OperationID: operationID,
		Weather:     weatherLevel,
		Fence:       fence,
		CreatedAt:   time.Now().UTC(),
	}
	for _, slot := range slots {
		if slot.Owner == "" {
			continue
		}
		cabinState, ok := byID[slot.Owner]
		if !ok || !cabinState.InTransit {
			return model.RescuePlan{}, fmt.Errorf("slot %s has inconsistent cabin owner", slot.ID)
		}
		plan.Cabins = append(plan.Cabins, slot.Owner)
		plan.Slots = append(plan.Slots, slot.ID)
	}
	sort.Slice(plan.Cabins, func(i, j int) bool { return plan.Cabins[i] < plan.Cabins[j] })
	sort.Slice(plan.Slots, func(i, j int) bool { return plan.Slots[i] < plan.Slots[j] })
	return plan, nil
}

func (p *Planner) Preview(operationID model.OperationID) (model.RescuePlan, error) {
	return p.Plan(operationID, 0)
}
