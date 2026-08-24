package interlock

import (
	"fmt"

	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/model"
)

type DepartureDecision struct {
	Allowed bool              `json:"allowed"`
	Level   model.SafetyLevel `json:"level"`
	Reason  string            `json:"reason"`
}

type SafetyService struct {
	arbiter *Arbiter
	owners  *drive.OwnershipManager
}

func NewSafetyService(arbiter *Arbiter, owners *drive.OwnershipManager) *SafetyService {
	return &SafetyService{arbiter: arbiter, owners: owners}
}

func (s *SafetyService) Departure() DepartureDecision {
	level := s.arbiter.Level()
	owner := s.owners.Snapshot()
	if owner.Owner != model.OwnerDrive || owner.Disabled {
		return DepartureDecision{Level: level, Reason: fmt.Sprintf("drive controlled by %s", owner.Owner)}
	}
	switch level {
	case model.SafetyReady, model.SafetyReduced:
		return DepartureDecision{Allowed: true, Level: level, Reason: "interlocks satisfied"}
	case model.SafetyStopped:
		return DepartureDecision{Level: level, Reason: "line is stopped by safety interlock"}
	default:
		return DepartureDecision{Level: level, Reason: "line safety is unknown"}
	}
}

func (s *SafetyService) RequireDeparture() error {
	decision := s.Departure()
	if !decision.Allowed {
		return fmt.Errorf("departure denied: %s", decision.Reason)
	}
	return nil
}
