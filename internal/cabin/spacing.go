package cabin

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type DepartureRecord struct {
	AttemptID   string            `json:"attempt_id"`
	OperationID model.OperationID `json:"operation_id"`
	CabinID     model.CabinID     `json:"cabin_id"`
	StationID   model.StationID   `json:"station_id"`
	DepartedAt  time.Time         `json:"departed_at"`
}

type SpacingBook struct {
	mu        sync.RWMutex
	store     *journal.Store
	minimum   time.Duration
	byAttempt map[string]DepartureRecord
	latest    map[model.StationID]DepartureRecord
}

func NewSpacingBook(store *journal.Store, minimum time.Duration) *SpacingBook {
	return &SpacingBook{
		store:     store,
		minimum:   minimum,
		byAttempt: make(map[string]DepartureRecord),
		latest:    make(map[model.StationID]DepartureRecord),
	}
}

func (b *SpacingBook) Record(record DepartureRecord) (DepartureRecord, bool, error) {
	if record.AttemptID == "" || record.CabinID == "" || record.StationID == "" {
		return DepartureRecord{}, false, fmt.Errorf("departure identity is incomplete")
	}
	if record.DepartedAt.IsZero() {
		record.DepartedAt = time.Now().UTC()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if existing, ok := b.byAttempt[record.AttemptID]; ok {
		return existing, true, nil
	}
	if prior, ok := b.latest[record.StationID]; ok && record.DepartedAt.Sub(prior.DepartedAt) < b.minimum {
		return DepartureRecord{}, false, fmt.Errorf("minimum cabin spacing has not elapsed")
	}
	if _, err := b.store.Append("cabin.departed", record.CabinID.String(), record.OperationID, record); err != nil {
		return DepartureRecord{}, false, err
	}
	b.byAttempt[record.AttemptID] = record
	b.latest[record.StationID] = record
	return record, false, nil
}
