package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type SnapshotEnvelope struct {
	Version   int             `json:"version"`
	CreatedAt time.Time       `json:"created_at"`
	Payload   json.RawMessage `json:"payload"`
	LastEvent uint64          `json:"last_event"`
}

func (s *Store) SaveSnapshot(name string, value any) error {
	if name == "" {
		return fmt.Errorf("snapshot name is required")
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode snapshot payload: %w", err)
	}
	envelope := SnapshotEnvelope{
		Version:   1,
		CreatedAt: time.Now().UTC(),
		Payload:   payload,
		LastEvent: s.LastSequence(),
	}
	data, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	temporary := filepath.Join(s.root, name+".json.tmp")
	final := filepath.Join(s.root, name+".json")
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write snapshot: %w", err)
	}
	if err := os.Rename(temporary, final); err != nil {
		return fmt.Errorf("commit snapshot: %w", err)
	}
	return nil
}

func (s *Store) LoadSnapshot(name string, target any) (SnapshotEnvelope, error) {
	path := filepath.Join(s.root, name+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return SnapshotEnvelope{}, fmt.Errorf("read snapshot: %w", err)
	}
	var envelope SnapshotEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return SnapshotEnvelope{}, fmt.Errorf("decode snapshot: %w", err)
	}
	if envelope.Version != 1 {
		return SnapshotEnvelope{}, fmt.Errorf("unsupported snapshot version %d", envelope.Version)
	}
	if err := json.Unmarshal(envelope.Payload, target); err != nil {
		return SnapshotEnvelope{}, fmt.Errorf("decode snapshot payload: %w", err)
	}
	return envelope, nil
}

func (s *Store) SnapshotExists(name string) bool {
	_, err := os.Stat(filepath.Join(s.root, name+".json"))
	return err == nil
}
