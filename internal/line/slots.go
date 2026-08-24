package line

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type SlotManager struct {
	mu    sync.RWMutex
	store *journal.Store
	slots map[model.SlotID]model.Slot
}

func NewSlotManager(store *journal.Store, ids []model.SlotID) *SlotManager {
	slots := make(map[model.SlotID]model.Slot, len(ids))
	for _, id := range ids {
		slots[id] = model.Slot{ID: id}
	}
	return &SlotManager{store: store, slots: slots}
}

// ReserveAny atomically finds the first free slot and assigns it to cabinID.
// The lookup and the ownership claim are performed under a single write lock so
// that two concurrent departures (e.g. from neighbouring stations) can never
// observe the same free slot and both succeed in claiming it. Callers must not
// combine FirstAvailable + Assign themselves: that pair is racy because
// FirstAvailable releases its read lock before Assign takes the write lock.
func (m *SlotManager) ReserveAny(cabinID model.CabinID) (model.Slot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ids := make([]string, 0, len(m.slots))
	for id := range m.slots {
		ids = append(ids, id.String())
	}
	sort.Strings(ids)
	for _, raw := range ids {
		id := model.SlotID(raw)
		slot := m.slots[id]
		if slot.Owner != "" {
			continue
		}
		return m.assignLocked(id, cabinID)
	}
	return model.Slot{}, fmt.Errorf("no line slot available")
}

// FirstAvailable reports the first free slot without claiming it. It is retained
// for read-only inspection; reservation paths must use ReserveAny to stay atomic.
func (m *SlotManager) FirstAvailable() (model.Slot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.slots))
	for id := range m.slots {
		ids = append(ids, id.String())
	}
	sort.Strings(ids)
	for _, raw := range ids {
		id := model.SlotID(raw)
		slot := m.slots[id]
		if slot.Owner != "" {
			continue
		}
		return slot, nil
	}
	return model.Slot{}, fmt.Errorf("no line slot available")
}

// Assign claims a specific slot for cabinID. It refuses to overwrite a slot that
// another cabin already owns, so a stale slot reference picked outside the lock
// (e.g. via FirstAvailable) fails loudly instead of silently producing two owners
// for one slot. Re-assigning the slot to its current owner is treated as a no-op
// and returns the existing record.
func (m *SlotManager) Assign(slotID model.SlotID, cabinID model.CabinID) (model.Slot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.assignLocked(slotID, cabinID)
}

// assignLocked performs the ownership claim assuming m.mu is already held. The
// duplicate-owner guard lives here so both ReserveAny and Assign share it.
func (m *SlotManager) assignLocked(slotID model.SlotID, cabinID model.CabinID) (model.Slot, error) {
	slot, ok := m.slots[slotID]
	if !ok {
		return model.Slot{}, fmt.Errorf("slot %s not found", slotID)
	}
	if slot.Owner != "" && slot.Owner != cabinID {
		return model.Slot{}, fmt.Errorf("slot %s already owned by %s", slotID, slot.Owner)
	}
	slot.Owner = cabinID
	slot.Fence++
	slot.AcquiredAt = time.Now().UTC()
	if _, err := m.store.Append("line.slot.reserved", slotID.String(), "", slot); err != nil {
		return model.Slot{}, err
	}
	m.slots[slotID] = slot
	return slot, nil
}

func (m *SlotManager) Release(slotID model.SlotID, cabinID model.CabinID, fence uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	slot, ok := m.slots[slotID]
	if !ok {
		return fmt.Errorf("slot %s not found", slotID)
	}
	if slot.Owner != cabinID || slot.Fence != fence {
		return fmt.Errorf("slot %s ownership changed", slotID)
	}
	slot.Owner = ""
	slot.AcquiredAt = time.Time{}
	if _, err := m.store.Append("line.slot.released", slotID.String(), "", slot); err != nil {
		return err
	}
	m.slots[slotID] = slot
	return nil
}

func (m *SlotManager) Snapshot() []model.Slot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]model.Slot, 0, len(m.slots))
	for _, slot := range m.slots {
		result = append(result, slot)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (m *SlotManager) OccupiedBy(cabinID model.CabinID) (model.Slot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, slot := range m.slots {
		if slot.Owner == cabinID {
			return slot, true
		}
	}
	return model.Slot{}, false
}
