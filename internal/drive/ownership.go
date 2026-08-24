package drive

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Ownership struct {
	Owner     model.ControlOwner `json:"owner"`
	Epoch     uint64             `json:"epoch"`
	Disabled  bool               `json:"disabled"`
	Reason    string             `json:"reason,omitempty"`
	UpdatedAt time.Time          `json:"updated_at"`
}

type OwnershipManager struct {
	mu        sync.RWMutex
	store     *journal.Store
	ownership Ownership
}

func NewOwnershipManager(store *journal.Store) *OwnershipManager {
	return &OwnershipManager{store: store, ownership: Ownership{Owner: model.OwnerDrive}}
}

func (m *OwnershipManager) Transfer(expected, next model.ControlOwner, reason string) (Ownership, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ownership.Owner != expected {
		return Ownership{}, fmt.Errorf("drive owner is %s, expected %s", m.ownership.Owner, expected)
	}
	m.ownership.Epoch++
	m.ownership.Owner = next
	m.ownership.Disabled = next != model.OwnerDrive
	m.ownership.Reason = reason
	m.ownership.UpdatedAt = time.Now().UTC()
	if _, err := m.store.Append("drive.ownership", "drive", "", m.ownership); err != nil {
		return Ownership{}, err
	}
	return m.ownership, nil
}

func (m *OwnershipManager) RestoreSafe(reason string) (Ownership, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ownership.Epoch++
	m.ownership.Owner = model.OwnerDrive
	m.ownership.Disabled = false
	m.ownership.Reason = reason
	m.ownership.UpdatedAt = time.Now().UTC()
	if _, err := m.store.Append("drive.ownership.restored", "drive", "", m.ownership); err != nil {
		return Ownership{}, err
	}
	return m.ownership, nil
}

func (m *OwnershipManager) Abandon(reason string) (Ownership, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ownership.Epoch++
	m.ownership.Owner = model.OwnerNone
	m.ownership.Disabled = true
	m.ownership.Reason = reason
	m.ownership.UpdatedAt = time.Now().UTC()
	if _, err := m.store.Append("drive.ownership.abandoned", "drive", "", m.ownership); err != nil {
		return Ownership{}, err
	}
	return m.ownership, nil
}

func (m *OwnershipManager) Snapshot() Ownership {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ownership
}
