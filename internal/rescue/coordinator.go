package rescue

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-117/internal/brake"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
)

type Active struct {
	Plan  model.RescuePlan `json:"plan"`
	Lease line.Lease       `json:"lease"`
}

type Coordinator struct {
	mu       sync.RWMutex
	planner  *Planner
	takeover *Takeover
	brake    *brake.EmergencyController
	store    *journal.Store
	active   map[model.RescueID]Active
}

func NewCoordinator(planner *Planner, takeover *Takeover, emergencyBrake *brake.EmergencyController, store *journal.Store) *Coordinator {
	return &Coordinator{planner: planner, takeover: takeover, brake: emergencyBrake, store: store, active: make(map[model.RescueID]Active)}
}

func (c *Coordinator) Start(operationID model.OperationID) (Active, error) {
	if _, err := c.brake.Trigger(operationID, "rescue takeover"); err != nil {
		return Active{}, err
	}
	preview, err := c.planner.Preview(operationID)
	if err != nil {
		return Active{}, err
	}
	lease, err := c.takeover.Acquire(preview.ID)
	if err != nil {
		return Active{}, err
	}
	plan, err := c.planner.Plan(operationID, lease.Token)
	if err != nil {
		_ = c.takeover.Release(preview.ID, lease)
		return Active{}, err
	}
	plan.ID = preview.ID
	active := Active{Plan: plan, Lease: lease}
	if _, err := c.store.Append("rescue.started", plan.ID.String(), operationID, active); err != nil {
		return Active{}, err
	}
	c.mu.Lock()
	c.active[plan.ID] = active
	c.mu.Unlock()
	return active, nil
}

func (c *Coordinator) Finish(id model.RescueID) error {
	c.mu.Lock()
	active, ok := c.active[id]
	if ok {
		delete(c.active, id)
	}
	c.mu.Unlock()
	if !ok {
		return fmt.Errorf("rescue %s not found", id)
	}
	if err := c.takeover.Release(id, active.Lease); err != nil {
		return err
	}
	_, err := c.store.Append("rescue.finished", id.String(), active.Plan.OperationID, active)
	return err
}

func (c *Coordinator) List() []Active {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]Active, 0, len(c.active))
	for _, active := range c.active {
		result = append(result, active)
	}
	return result
}
