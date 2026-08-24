package operation

import (
	"fmt"

	"github.com/wyw14/cry-117/internal/brake"
	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
)

type EmergencyService struct {
	operations *Repository
	cabins     *cabin.Registry
	slots      *line.SlotManager
	commands   *journal.CommandLog
	owners     *drive.OwnershipManager
	brake      *brake.EmergencyController
	store      *journal.Store
}

func NewEmergencyService(operations *Repository, cabins *cabin.Registry, slots *line.SlotManager, commands *journal.CommandLog, owners *drive.OwnershipManager, emergencyBrake *brake.EmergencyController, store *journal.Store) *EmergencyService {
	return &EmergencyService{operations: operations, cabins: cabins, slots: slots, commands: commands, owners: owners, brake: emergencyBrake, store: store}
}

func (s *EmergencyService) Stop(operationID model.OperationID, reason string) (model.EmergencySnapshot, error) {
	if reason == "" {
		return model.EmergencySnapshot{}, fmt.Errorf("emergency reason is required")
	}
	if _, ok := s.operations.Get(operationID); !ok {
		return model.EmergencySnapshot{}, fmt.Errorf("operation %s not found", operationID)
	}
	if _, err := s.brake.Trigger(operationID, reason); err != nil {
		return model.EmergencySnapshot{}, err
	}
	if _, err := s.operations.Transition(operationID, model.PhaseStopped); err != nil {
		return model.EmergencySnapshot{}, err
	}
	ownership := s.owners.Snapshot()
	snapshot, err := journal.BuildEmergencySnapshot(s.operations.List(), s.cabins.Snapshot(), s.slots.Snapshot(), s.commands.Snapshot(), ownership.Owner, ownership.Epoch)
	if err != nil {
		return model.EmergencySnapshot{}, err
	}
	if err := s.store.SaveEmergency(snapshot); err != nil {
		return model.EmergencySnapshot{}, err
	}
	return snapshot, nil
}

func (s *EmergencyService) Restore() (model.EmergencySnapshot, error) {
	snapshot, err := s.store.LoadEmergency()
	if err != nil {
		return model.EmergencySnapshot{}, err
	}
	s.operations.Restore(snapshot.Operations)
	if err := s.cabins.Restore(snapshot.Cabins); err != nil {
		return model.EmergencySnapshot{}, err
	}
	if err := s.slots.Restore(snapshot); err != nil {
		return model.EmergencySnapshot{}, err
	}
	return snapshot, nil
}
