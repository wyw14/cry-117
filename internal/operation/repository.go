package operation

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Repository struct {
	mu         sync.RWMutex
	store      *journal.Store
	operations map[model.OperationID]model.Operation
}

func NewRepository(store *journal.Store) *Repository {
	return &Repository{store: store, operations: make(map[model.OperationID]model.Operation)}
}

func (r *Repository) Create(cabinID model.CabinID, stationID model.StationID) (model.Operation, error) {
	now := time.Now().UTC()
	operation := model.Operation{
		ID:        model.NewOperationID(),
		CabinID:   cabinID,
		StationID: stationID,
		Phase:     model.PhasePlanned,
		Revision:  1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := r.store.Append("operation.created", operation.ID.String(), operation.ID, operation); err != nil {
		return model.Operation{}, err
	}
	r.operations[operation.ID] = operation
	return operation, nil
}

func (r *Repository) Transition(id model.OperationID, to model.OperationPhase) (model.Operation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	operation, ok := r.operations[id]
	if !ok {
		return model.Operation{}, fmt.Errorf("operation %s not found", id)
	}
	if err := model.ValidateTransition(operation.Phase, to); err != nil {
		return model.Operation{}, err
	}
	operation.Phase = to
	operation.Revision++
	operation.UpdatedAt = time.Now().UTC()
	if _, err := r.store.Append("operation.transitioned", id.String(), id, operation); err != nil {
		return model.Operation{}, err
	}
	r.operations[id] = operation
	return operation, nil
}

func (r *Repository) Get(id model.OperationID) (model.Operation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	operation, ok := r.operations[id]
	return operation, ok
}

func (r *Repository) List() []model.Operation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Operation, 0, len(r.operations))
	for _, operation := range r.operations {
		result = append(result, operation)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}

func (r *Repository) Restore(operations []model.Operation) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.operations = make(map[model.OperationID]model.Operation, len(operations))
	for _, operation := range operations {
		r.operations[operation.ID] = operation
	}
}
