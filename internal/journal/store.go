package journal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type Store struct {
	mu       sync.RWMutex
	root     string
	events   []model.Event
	sequence uint64
}

func NewStore(root string) (*Store, error) {
	if root == "" {
		return nil, fmt.Errorf("journal root is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create journal root: %w", err)
	}
	store := &Store{root: root}
	if err := store.loadEvents(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) Append(kind, aggregateID string, operationID model.OperationID, payload any) (model.Event, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return model.Event{}, fmt.Errorf("encode event payload: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequence++
	event := model.Event{
		Sequence:    s.sequence,
		ID:          model.NewEvidenceID(),
		Kind:        kind,
		AggregateID: aggregateID,
		OperationID: operationID,
		OccurredAt:  time.Now().UTC(),
		Payload:     data,
	}
	if err := s.appendEventFile(event); err != nil {
		s.sequence--
		return model.Event{}, err
	}
	s.events = append(s.events, event)
	return event, nil
}

func (s *Store) Events(after uint64) []model.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Event, 0, len(s.events))
	for _, event := range s.events {
		if event.Sequence > after {
			copyEvent := event
			copyEvent.Payload = append([]byte(nil), event.Payload...)
			result = append(result, copyEvent)
		}
	}
	return result
}

func (s *Store) LastSequence() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sequence
}

func (s *Store) appendEventFile(event model.Event) error {
	path := filepath.Join(s.root, "events.jsonl")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open journal: %w", err)
	}
	defer file.Close()
	encoded, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode event: %w", err)
	}
	if _, err := file.Write(append(encoded, '\n')); err != nil {
		return fmt.Errorf("write event: %w", err)
	}
	return file.Sync()
}

func (s *Store) loadEvents() error {
	path := filepath.Join(s.root, "events.jsonl")
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open existing journal: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return fmt.Errorf("decode event: %w", err)
		}
		s.events = append(s.events, event)
		if event.Sequence > s.sequence {
			s.sequence = event.Sequence
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan journal: %w", err)
	}
	return nil
}
