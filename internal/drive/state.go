package drive

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type State struct {
	OperationID model.OperationID `json:"operation_id"`
	Epoch       uint64            `json:"epoch"`
	Enabled     bool              `json:"enabled"`
	TargetMPS   float64           `json:"target_mps"`
	Accepted    bool              `json:"accepted"`
	Proof       model.MotionProof `json:"proof"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type StateStore struct {
	mu    sync.RWMutex
	store *journal.Store
	state State
}

func NewStateStore(store *journal.Store) *StateStore {
	return &StateStore{store: store}
}

func (s *StateStore) Begin(operationID model.OperationID, targetMPS float64) (State, error) {
	if targetMPS < 0 {
		return State{}, fmt.Errorf("drive target cannot be negative")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Epoch++
	s.state.OperationID = operationID
	s.state.Enabled = true
	s.state.TargetMPS = targetMPS
	s.state.Accepted = false
	s.state.UpdatedAt = time.Now().UTC()
	if _, err := s.store.Append("drive.started", operationID.String(), operationID, s.state); err != nil {
		return State{}, err
	}
	return s.state, nil
}

func (s *StateStore) Accept(epoch uint64) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if epoch != s.state.Epoch {
		return State{}, fmt.Errorf("drive epoch changed")
	}
	s.state.Accepted = true
	s.state.UpdatedAt = time.Now().UTC()
	if _, err := s.store.Append("drive.accepted", s.state.OperationID.String(), s.state.OperationID, s.state); err != nil {
		return State{}, err
	}
	return s.state, nil
}

func (s *StateStore) ApplyProof(proof model.MotionProof) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if proof.OperationID != s.state.OperationID || proof.Epoch != s.state.Epoch {
		return fmt.Errorf("motion proof does not match active drive command")
	}
	s.state.Proof = proof
	s.state.UpdatedAt = time.Now().UTC()
	_, err := s.store.Append("drive.motion.confirmed", proof.OperationID.String(), proof.OperationID, proof)
	return err
}

func (s *StateStore) Snapshot() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}
