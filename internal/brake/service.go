package brake

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type State struct {
	OperationID model.OperationID `json:"operation_id"`
	Applied     bool              `json:"applied"`
	Emergency   bool              `json:"emergency"`
	Epoch       uint64            `json:"epoch"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type Service struct {
	mu       sync.RWMutex
	store    *journal.Store
	commands *journal.CommandLog
	state    State
}

func NewService(store *journal.Store, commands *journal.CommandLog) *Service {
	return &Service{store: store, commands: commands, state: State{Applied: true}}
}

func (s *Service) Apply(attemptID string, operationID model.OperationID, emergency bool) (model.DeviceCommand, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Epoch++
	s.state.OperationID = operationID
	s.state.Applied = true
	s.state.Emergency = emergency
	s.state.UpdatedAt = time.Now().UTC()
	command, _, err := s.commands.Issue(attemptID, operationID, "brake", "apply", s.state.Epoch)
	if err != nil {
		return model.DeviceCommand{}, err
	}
	if _, err := s.store.Append("brake.applied", operationID.String(), operationID, s.state); err != nil {
		return model.DeviceCommand{}, err
	}
	return command, nil
}

func (s *Service) release(operationID model.OperationID, epoch uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.OperationID != operationID || s.state.Epoch != epoch {
		return fmt.Errorf("brake epoch changed")
	}
	s.state.Applied = false
	s.state.Emergency = false
	s.state.UpdatedAt = time.Now().UTC()
	_, err := s.store.Append("brake.released", operationID.String(), operationID, s.state)
	return err
}

func (s *Service) Snapshot() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}
