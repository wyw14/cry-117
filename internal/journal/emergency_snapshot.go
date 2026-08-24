package journal

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

func BuildEmergencySnapshot(operations []model.Operation, cabins []model.Cabin, slots []model.Slot, commands []model.DeviceCommand, owner model.ControlOwner, fence uint64) (model.EmergencySnapshot, error) {
	if len(operations) == 0 {
		return model.EmergencySnapshot{}, fmt.Errorf("emergency snapshot needs an operation")
	}
	knownCabins := make(map[model.CabinID]bool, len(cabins))
	for _, cabin := range cabins {
		knownCabins[cabin.ID] = true
	}
	for _, slot := range slots {
		if slot.Owner != "" && !knownCabins[slot.Owner] {
			return model.EmergencySnapshot{}, fmt.Errorf("slot %s refers to unknown cabin %s", slot.ID, slot.Owner)
		}
	}
	return model.EmergencySnapshot{
		CapturedAt: time.Now().UTC(),
		Operations: append([]model.Operation(nil), operations...),
		Cabins:     append([]model.Cabin(nil), cabins...),
		Slots:      append([]model.Slot(nil), slots...),
		Commands:   append([]model.DeviceCommand(nil), commands...),
		Owner:      owner,
		Fence:      fence,
	}, nil
}

func (s *Store) SaveEmergency(snapshot model.EmergencySnapshot) error {
	if snapshot.CapturedAt.IsZero() {
		return fmt.Errorf("emergency snapshot has no capture time")
	}
	if err := s.SaveSnapshot("emergency", snapshot); err != nil {
		return err
	}
	_, err := s.Append("emergency.snapshot", "line", "", map[string]any{
		"captured_at": snapshot.CapturedAt,
		"cabins":      len(snapshot.Cabins),
		"slots":       len(snapshot.Slots),
		"fence":       snapshot.Fence,
	})
	return err
}

func (s *Store) LoadEmergency() (model.EmergencySnapshot, error) {
	var snapshot model.EmergencySnapshot
	if _, err := s.LoadSnapshot("emergency", &snapshot); err != nil {
		return model.EmergencySnapshot{}, err
	}
	return snapshot, nil
}
