package grip

import (
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type EvidenceCache struct {
	mu       sync.RWMutex
	evidence map[model.CabinID]model.GripInspection
}

func NewEvidenceCache() *EvidenceCache {
	return &EvidenceCache{evidence: make(map[model.CabinID]model.GripInspection)}
}

func (c *EvidenceCache) Put(inspection model.GripInspection) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.evidence[inspection.CabinID] = inspection
}

func (c *EvidenceCache) Valid(cabin model.Cabin, at time.Time) (model.GripInspection, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	inspection, ok := c.evidence[cabin.ID]
	if !ok || !inspection.Passed || inspection.Revision != cabin.EquipmentRevision {
		return model.GripInspection{}, false
	}
	if at.Before(inspection.InspectedAt) || !at.Before(inspection.ExpiresAt) {
		return model.GripInspection{}, false
	}
	return inspection, true
}

func (c *EvidenceCache) Invalidate(cabinID model.CabinID, revision uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	inspection, ok := c.evidence[cabinID]
	if !ok || inspection.Revision == revision {
		return false
	}
	delete(c.evidence, cabinID)
	return true
}

func (c *EvidenceCache) Snapshot() []model.GripInspection {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]model.GripInspection, 0, len(c.evidence))
	for _, inspection := range c.evidence {
		result = append(result, inspection)
	}
	return result
}
