package journal

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type CommandLog struct {
	mu        sync.RWMutex
	store     *Store
	commands  map[model.CommandID]model.DeviceCommand
	byAttempt map[string]model.CommandID
}

func NewCommandLog(store *Store) *CommandLog {
	return &CommandLog{
		store:     store,
		commands:  make(map[model.CommandID]model.DeviceCommand),
		byAttempt: make(map[string]model.CommandID),
	}
}

func (l *CommandLog) Issue(attemptID string, operationID model.OperationID, device, action string, epoch uint64) (model.DeviceCommand, bool, error) {
	if attemptID == "" || device == "" || action == "" {
		return model.DeviceCommand{}, false, fmt.Errorf("attempt, device and action are required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if commandID, ok := l.byAttempt[attemptID]; ok {
		return l.commands[commandID], true, nil
	}
	now := time.Now().UTC()
	command := model.DeviceCommand{
		ID:          model.NewCommandID(),
		AttemptID:   attemptID,
		OperationID: operationID,
		Device:      device,
		Action:      action,
		Epoch:       epoch,
		Status:      model.CommandPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := l.store.Append("command.issued", command.ID.String(), operationID, command); err != nil {
		return model.DeviceCommand{}, false, err
	}
	l.commands[command.ID] = command
	l.byAttempt[attemptID] = command.ID
	return command, false, nil
}

func (l *CommandLog) Update(commandID model.CommandID, epoch uint64, status model.CommandStatus, message string) (model.DeviceCommand, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	command, ok := l.commands[commandID]
	if !ok {
		return model.DeviceCommand{}, fmt.Errorf("command %s not found", commandID)
	}
	if epoch != command.Epoch {
		return model.DeviceCommand{}, fmt.Errorf("stale command epoch %d, current %d", epoch, command.Epoch)
	}
	if command.Status.Terminal() {
		return command, nil
	}
	command.Status = status
	command.Message = message
	command.UpdatedAt = time.Now().UTC()
	if _, err := l.store.Append("command.updated", command.ID.String(), command.OperationID, command); err != nil {
		return model.DeviceCommand{}, err
	}
	l.commands[commandID] = command
	return command, nil
}

func (l *CommandLog) Get(commandID model.CommandID) (model.DeviceCommand, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	command, ok := l.commands[commandID]
	return command, ok
}

func (l *CommandLog) Snapshot() []model.DeviceCommand {
	l.mu.RLock()
	defer l.mu.RUnlock()
	result := make([]model.DeviceCommand, 0, len(l.commands))
	for _, command := range l.commands {
		result = append(result, command)
	}
	return result
}
