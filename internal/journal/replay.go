package journal

import (
	"encoding/json"
	"fmt"

	"github.com/wyw14/cry-117/internal/model"
)

type EventHandler func(model.Event) error

type Replayer struct {
	store    *Store
	handlers map[string][]EventHandler
}

func NewReplayer(store *Store) *Replayer {
	return &Replayer{store: store, handlers: make(map[string][]EventHandler)}
}

func (r *Replayer) Register(kind string, handler EventHandler) error {
	if kind == "" || handler == nil {
		return fmt.Errorf("event kind and handler are required")
	}
	r.handlers[kind] = append(r.handlers[kind], handler)
	return nil
}

func (r *Replayer) Replay(after uint64) (uint64, error) {
	last := after
	for _, event := range r.store.Events(after) {
		for _, handler := range r.handlers[event.Kind] {
			if err := handler(event); err != nil {
				return last, fmt.Errorf("replay %s at %d: %w", event.Kind, event.Sequence, err)
			}
		}
		last = event.Sequence
	}
	return last, nil
}

func DecodePayload[T any](event model.Event) (T, error) {
	var value T
	if err := json.Unmarshal(event.Payload, &value); err != nil {
		return value, fmt.Errorf("decode %s payload: %w", event.Kind, err)
	}
	return value, nil
}
