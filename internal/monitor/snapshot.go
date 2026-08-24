package monitor

import (
	"encoding/json"
	"fmt"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type SnapshotPublisher struct {
	state *StateService
	store *journal.Store
}

func NewSnapshotPublisher(state *StateService, store *journal.Store) *SnapshotPublisher {
	return &SnapshotPublisher{state: state, store: store}
}

func (p *SnapshotPublisher) Publish() (model.PublicState, error) {
	state := p.state.Snapshot()
	if err := p.store.SaveSnapshot("public-state", state); err != nil {
		return model.PublicState{}, err
	}
	if _, err := p.store.Append("monitor.snapshot", "public", "", map[string]any{"updated_at": state.UpdatedAt}); err != nil {
		return model.PublicState{}, err
	}
	return state, nil
}

func (p *SnapshotPublisher) Encoded() ([]byte, error) {
	state, err := p.Publish()
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode public state: %w", err)
	}
	return data, nil
}
