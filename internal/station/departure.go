package station

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/model"
)

type DepartureResult struct {
	Cabin    model.Cabin           `json:"cabin"`
	Slot     model.Slot            `json:"slot"`
	Record   cabin.DepartureRecord `json:"record"`
	Command  model.DeviceCommand   `json:"command"`
	Repeated bool                  `json:"repeated"`
}

type DepartureService struct {
	admission *Admission
	release   *ReleaseService
	drive     *drive.Controller
}

func NewDepartureService(admission *Admission, release *ReleaseService, controller *drive.Controller) *DepartureService {
	return &DepartureService{admission: admission, release: release, drive: controller}
}

func (s *DepartureService) Depart(attemptID string, operationID model.OperationID, cabinID model.CabinID, stationID model.StationID, at time.Time) (DepartureResult, error) {
	if attemptID == "" {
		return DepartureResult{}, fmt.Errorf("departure attempt is required")
	}
	cabinState, slot, err := s.admission.Admit(cabinID, at)
	if err != nil {
		return DepartureResult{}, err
	}
	command, err := s.drive.Start(attemptID+":drive", operationID)
	if err != nil {
		return DepartureResult{}, err
	}
	record, repeated, err := s.release.Release(attemptID, operationID, cabinID, stationID, command.Epoch)
	if err != nil {
		return DepartureResult{}, err
	}
	return DepartureResult{Cabin: cabinState, Slot: slot, Record: record, Command: command, Repeated: repeated}, nil
}

func (s *DepartureService) Arrive(cabinID model.CabinID) (model.Cabin, error) {
	return s.admission.Arrive(cabinID)
}
