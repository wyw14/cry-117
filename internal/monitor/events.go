package monitor

import (
	"sync"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type EventFeed struct {
	mu      sync.Mutex
	store   *journal.Store
	cursors map[model.SessionID]uint64
}

func NewEventFeed(store *journal.Store) *EventFeed {
	return &EventFeed{store: store, cursors: make(map[model.SessionID]uint64)}
}

func (f *EventFeed) Open() model.SessionID {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := model.NewSessionID()
	f.cursors[id] = 0
	return id
}

func (f *EventFeed) Poll(id model.SessionID, limit int) []model.Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	if limit <= 0 {
		limit = 100
	}
	events := f.store.Events(f.cursors[id])
	if len(events) > limit {
		events = events[:limit]
	}
	if len(events) > 0 {
		f.cursors[id] = events[len(events)-1].Sequence
	}
	return events
}

func (f *EventFeed) Close(id model.SessionID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.cursors, id)
}
