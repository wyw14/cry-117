package cabin

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type SequenceTracker struct {
	mu       sync.Mutex
	store    *journal.Store
	lastRaw  map[model.StationID]uint8
	extended map[model.StationID]uint64
	seen     map[model.StationID]bool
}

func NewSequenceTracker(store *journal.Store) *SequenceTracker {
	return &SequenceTracker{
		store:    store,
		lastRaw:  make(map[model.StationID]uint8),
		extended: make(map[model.StationID]uint64),
		seen:     make(map[model.StationID]bool),
	}
}

func (t *SequenceTracker) Extend(stationID model.StationID, raw uint8) (uint64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.seen[stationID] {
		t.seen[stationID] = true
		t.lastRaw[stationID] = raw
		t.extended[stationID] = uint64(raw)
		return t.extended[stationID], nil
	}
	priorRaw := t.lastRaw[stationID]
	prior := t.extended[stationID]
	delta := int(raw) - int(priorRaw)
	if delta < -128 {
		delta += 256
	}
	if delta > 128 {
		delta -= 256
	}
	if delta <= 0 {
		return prior, fmt.Errorf("sequence regression at station %s: %d after %d", stationID, raw, priorRaw)
	}
	next := prior + uint64(delta)
	t.lastRaw[stationID] = raw
	t.extended[stationID] = next
	if _, err := t.store.Append("cabin.sequence", stationID.String(), "", map[string]any{"raw": raw, "extended": next}); err != nil {
		return prior, err
	}
	return next, nil
}

func (t *SequenceTracker) Current(stationID model.StationID) uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.extended[stationID]
}
