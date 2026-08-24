package grip

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/model"
)

type Service struct {
	inspector   *Inspector
	maintenance *cabin.MaintenanceService
}

func NewService(inspector *Inspector, maintenance *cabin.MaintenanceService) *Service {
	return &Service{inspector: inspector, maintenance: maintenance}
}

func (s *Service) Authorize(cabinID model.CabinID, at time.Time) (model.GripInspection, error) {
	eligible, remaining, err := s.maintenance.Eligible(cabinID, at)
	if err != nil {
		return model.GripInspection{}, err
	}
	if !eligible {
		return model.GripInspection{}, fmt.Errorf("cabin maintenance observation has %s remaining", remaining.Round(time.Second))
	}
	inspection, ok := s.inspector.Current(cabinID, at)
	if !ok {
		return model.GripInspection{}, fmt.Errorf("cabin %s needs a current grip inspection", cabinID)
	}
	return inspection, nil
}

func (s *Service) InspectAndAuthorize(cabinID model.CabinID, passed bool, at time.Time) (model.GripInspection, error) {
	inspection, err := s.inspector.Inspect(cabinID, passed, at)
	if err != nil {
		return model.GripInspection{}, err
	}
	if !inspection.Passed {
		return model.GripInspection{}, fmt.Errorf("cabin %s failed grip inspection", cabinID)
	}
	return s.Authorize(cabinID, at)
}
