package line

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

func (m *SlotManager) Restore(snapshot model.EmergencySnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	knownCabins := make(map[model.CabinID]bool, len(snapshot.Cabins))
	for _, cabin := range snapshot.Cabins {
		knownCabins[cabin.ID] = true
	}
	restored := make(map[model.SlotID]model.Slot, len(m.slots))
	for id, slot := range m.slots {
		restored[id] = model.Slot{ID: slot.ID, Fence: slot.Fence}
	}
	for _, slot := range snapshot.Slots {
		if _, ok := restored[slot.ID]; !ok {
			return fmt.Errorf("snapshot contains unknown slot %s", slot.ID)
		}
		if slot.Owner != "" && !knownCabins[slot.Owner] {
			return fmt.Errorf("snapshot slot %s has unknown owner %s", slot.ID, slot.Owner)
		}
		if slot.Owner != "" && slot.AcquiredAt.IsZero() {
			slot.AcquiredAt = snapshot.CapturedAt
		}
		restored[slot.ID] = slot
	}
	for id, slot := range restored {
		if current := m.slots[id]; current.Fence > slot.Fence {
			return fmt.Errorf("snapshot fence %d is stale for slot %s at %d", slot.Fence, id, current.Fence)
		}
	}
	m.slots = restored
	_, err := m.store.Append("line.restored", "line", "", map[string]any{
		"captured_at": snapshot.CapturedAt,
		"restored_at": time.Now().UTC(),
		"slots":       len(restored),
	})
	return err
}

func (m *SlotManager) ValidateOccupancy(cabins []model.Cabin) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	byCabin := make(map[model.CabinID]model.SlotID)
	for _, slot := range m.slots {
		if slot.Owner == "" {
			continue
		}
		if prior, exists := byCabin[slot.Owner]; exists {
			return fmt.Errorf("cabin %s occupies slots %s and %s", slot.Owner, prior, slot.ID)
		}
		byCabin[slot.Owner] = slot.ID
	}
	for _, cabin := range cabins {
		if !cabin.InTransit {
			continue
		}
		slotID, exists := byCabin[cabin.ID]
		if !exists || slotID != cabin.SlotID {
			return fmt.Errorf("in-transit cabin %s has inconsistent slot", cabin.ID)
		}
	}
	return nil
}
