package cabin

import (
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Registry struct {
	mu     sync.RWMutex
	store  *journal.Store
	cabins map[model.CabinID]model.Cabin
}

func NewRegistry(store *journal.Store) *Registry {
	return &Registry{store: store, cabins: make(map[model.CabinID]model.Cabin)}
}

func (r *Registry) Register(id model.CabinID, passengers int) (model.Cabin, error) {
	if passengers < 0 {
		return model.Cabin{}, fmt.Errorf("passengers cannot be negative")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if cabin, exists := r.cabins[id]; exists {
		return cabin, nil
	}
	cabin := model.Cabin{ID: id, EquipmentRevision: 1, Passengers: passengers}
	if _, err := r.store.Append("cabin.registered", id.String(), "", cabin); err != nil {
		return model.Cabin{}, err
	}
	r.cabins[id] = cabin
	return cabin, nil
}

func (r *Registry) Get(id model.CabinID) (model.Cabin, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cabin, ok := r.cabins[id]
	return cabin, ok
}

func (r *Registry) Update(cabin model.Cabin, kind string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.cabins[cabin.ID]; !exists {
		return fmt.Errorf("cabin %s is not registered", cabin.ID)
	}
	if _, err := r.store.Append(kind, cabin.ID.String(), "", cabin); err != nil {
		return err
	}
	r.cabins[cabin.ID] = cabin
	return nil
}

func (r *Registry) Snapshot() []model.Cabin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]model.Cabin, 0, len(r.cabins))
	for _, cabin := range r.cabins {
		result = append(result, cabin)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (r *Registry) Restore(cabins []model.Cabin) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	restored := make(map[model.CabinID]model.Cabin, len(cabins))
	for _, cabin := range cabins {
		if cabin.ID == "" || cabin.EquipmentRevision == 0 {
			return fmt.Errorf("invalid cabin in snapshot")
		}
		restored[cabin.ID] = cabin
	}
	r.cabins = restored
	_, err := r.store.Append("cabin.restored", "cabins", "", map[string]int{"count": len(restored)})
	return err
}
