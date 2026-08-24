package line

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Lease struct {
	Owner     model.ControlOwner `json:"owner"`
	Token     uint64             `json:"token"`
	ExpiresAt time.Time          `json:"expires_at"`
}

type LeaseManager struct {
	mu    sync.Mutex
	store *journal.Store
	lease Lease
}

func NewLeaseManager(store *journal.Store) *LeaseManager {
	return &LeaseManager{store: store, lease: Lease{Owner: model.OwnerDrive}}
}

func (m *LeaseManager) Acquire(owner model.ControlOwner, ttl time.Duration) (Lease, error) {
	if owner == model.OwnerNone || ttl <= 0 {
		return Lease{}, fmt.Errorf("owner and positive ttl are required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	if m.lease.Owner != owner && m.lease.Owner != model.OwnerNone && now.Before(m.lease.ExpiresAt) {
		return Lease{}, fmt.Errorf("line control held by %s", m.lease.Owner)
	}
	m.lease.Token++
	m.lease.Owner = owner
	m.lease.ExpiresAt = now.Add(ttl)
	if _, err := m.store.Append("line.lease.acquired", "line", "", m.lease); err != nil {
		return Lease{}, err
	}
	return m.lease, nil
}

func (m *LeaseManager) Release(owner model.ControlOwner, token uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lease.Owner != owner || m.lease.Token != token {
		return fmt.Errorf("line lease changed")
	}
	m.lease.Owner = model.OwnerNone
	m.lease.ExpiresAt = time.Time{}
	_, err := m.store.Append("line.lease.released", "line", "", m.lease)
	return err
}

func (m *LeaseManager) Current() Lease {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.lease.ExpiresAt.IsZero() && time.Now().UTC().After(m.lease.ExpiresAt) {
		m.lease.Owner = model.OwnerNone
		m.lease.ExpiresAt = time.Time{}
	}
	return m.lease
}
