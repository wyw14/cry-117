package brake

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
)

type ReleaseBarrier struct {
	service   *Service
	drive     *drive.StateStore
	telemetry *line.Telemetry
	maxAge    time.Duration
}

func NewReleaseBarrier(service *Service, driveState *drive.StateStore, telemetry *line.Telemetry, maxAge time.Duration) *ReleaseBarrier {
	return &ReleaseBarrier{service: service, drive: driveState, telemetry: telemetry, maxAge: maxAge}
}

func (b *ReleaseBarrier) Release(operationID model.OperationID) error {
	brakeState := b.service.Snapshot()
	if !brakeState.Applied {
		return nil
	}
	if brakeState.OperationID != operationID {
		return fmt.Errorf("brake belongs to another operation")
	}
	driveState := b.drive.Snapshot()
	if driveState.OperationID != operationID || !driveState.Accepted {
		return fmt.Errorf("drive stop command has not been accepted")
	}
	proof, ok := b.telemetry.Latest(operationID)
	if !ok {
		return fmt.Errorf("motion proof is unavailable")
	}
	if proof.Epoch != driveState.Epoch {
		return fmt.Errorf("motion proof epoch is stale")
	}
	if proof.SpeedMPS > 0.01 || !proof.TorqueZero {
		return fmt.Errorf("drive has not reached zero motion")
	}
	if time.Since(proof.ObservedAt) > b.maxAge {
		return fmt.Errorf("motion proof has expired")
	}
	return b.service.release(operationID, brakeState.Epoch)
}
