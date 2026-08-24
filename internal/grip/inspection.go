package grip

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Inspector struct {
	registry *cabin.Registry
	cache    *EvidenceCache
	store    *journal.Store
	validFor time.Duration
}

func NewInspector(registry *cabin.Registry, cache *EvidenceCache, store *journal.Store, validFor time.Duration) *Inspector {
	return &Inspector{registry: registry, cache: cache, store: store, validFor: validFor}
}

func (i *Inspector) Inspect(cabinID model.CabinID, passed bool, at time.Time) (model.GripInspection, error) {
	cabinState, ok := i.registry.Get(cabinID)
	if !ok {
		return model.GripInspection{}, fmt.Errorf("cabin %s not found", cabinID)
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	inspection := model.GripInspection{
		EvidenceID:  model.NewEvidenceID(),
		CabinID:     cabinID,
		Revision:    cabinState.EquipmentRevision,
		Passed:      passed,
		InspectedAt: at.UTC(),
		ExpiresAt:   at.UTC().Add(i.validFor),
	}
	if _, err := i.store.Append("grip.inspected", cabinID.String(), "", inspection); err != nil {
		return model.GripInspection{}, err
	}
	i.cache.Put(inspection)
	return inspection, nil
}

func (i *Inspector) Current(cabinID model.CabinID, at time.Time) (model.GripInspection, bool) {
	cabinState, ok := i.registry.Get(cabinID)
	if !ok {
		return model.GripInspection{}, false
	}
	i.cache.Invalidate(cabinID, cabinState.EquipmentRevision)
	return i.cache.Valid(cabinState, at)
}
