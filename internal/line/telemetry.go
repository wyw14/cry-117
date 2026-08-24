package line

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Telemetry struct {
	mu      sync.RWMutex
	store   *journal.Store
	motions map[model.OperationID]model.MotionProof
}

func NewTelemetry(store *journal.Store) *Telemetry {
	return &Telemetry{store: store, motions: make(map[model.OperationID]model.MotionProof)}
}

func (t *Telemetry) Record(operationID model.OperationID, epoch uint64, speedMPS float64, torqueZero bool, observedAt time.Time) (model.MotionProof, error) {
	if math.IsNaN(speedMPS) || math.IsInf(speedMPS, 0) || speedMPS < 0 {
		return model.MotionProof{}, fmt.Errorf("invalid speed %.3f", speedMPS)
	}
	if observedAt.IsZero() {
		observedAt = time.Now().UTC()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	current, exists := t.motions[operationID]
	if exists && epoch < current.Epoch {
		return current, fmt.Errorf("stale telemetry epoch %d", epoch)
	}
	proof := model.MotionProof{
		OperationID: operationID,
		Epoch:       epoch,
		SpeedMPS:    speedMPS,
		TorqueZero:  torqueZero,
		ObservedAt:  observedAt.UTC(),
	}
	if _, err := t.store.Append("line.motion", operationID.String(), operationID, proof); err != nil {
		return model.MotionProof{}, err
	}
	t.motions[operationID] = proof
	return proof, nil
}

func (t *Telemetry) Latest(operationID model.OperationID) (model.MotionProof, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	proof, ok := t.motions[operationID]
	return proof, ok
}
