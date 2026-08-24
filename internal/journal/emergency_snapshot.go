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
	// The emergency snapshot is the recovery point replayed after a restart.
	// Cabins halted between towers are still in transit and still hold an
	// occupied line slot, and every occupied slot still belongs to a cabin.
	// Dropping either side of that occupancy pair here would leave the restored
	// line showing those slots as empty and those cabins (with their passengers)
	// as gone, so the rescue plan would silently miss them. Capture every cabin
	// and every slot verbatim so occupancy and passenger state survives restart.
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
