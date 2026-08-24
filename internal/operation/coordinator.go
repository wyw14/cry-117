package operation

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/model"
	"github.com/wyw14/cry-117/internal/station"
)

type Coordinator struct {
	repository *Repository
	departure  *station.DepartureService
}

func NewCoordinator(repository *Repository, departure *station.DepartureService) *Coordinator {
	return &Coordinator{repository: repository, departure: departure}
}

func (c *Coordinator) Plan(cabinID model.CabinID, stationID model.StationID) (model.Operation, error) {
	return c.repository.Create(cabinID, stationID)
}

func (c *Coordinator) BeginBoarding(operationID model.OperationID) (model.Operation, error) {
	return c.repository.Transition(operationID, model.PhaseBoarding)
}

func (c *Coordinator) Depart(operationID model.OperationID, attemptID string) (station.DepartureResult, model.Operation, error) {
	operation, ok := c.repository.Get(operationID)
	if !ok {
		return station.DepartureResult{}, model.Operation{}, fmt.Errorf("operation %s not found", operationID)
	}
	if operation.Phase == model.PhaseBoarding {
		var err error
		operation, err = c.repository.Transition(operationID, model.PhaseDeparting)
		if err != nil {
			return station.DepartureResult{}, model.Operation{}, err
		}
	}
	if operation.Phase != model.PhaseDeparting {
		return station.DepartureResult{}, model.Operation{}, fmt.Errorf("operation is not ready to depart")
	}
	result, err := c.departure.Depart(attemptID, operation.ID, operation.CabinID, operation.StationID, time.Now().UTC())
	if err != nil {
		return station.DepartureResult{}, model.Operation{}, err
	}
	operation, err = c.repository.Transition(operation.ID, model.PhaseRunning)
	return result, operation, err
}

func (c *Coordinator) Arrive(operationID model.OperationID) (model.Operation, error) {
	operation, ok := c.repository.Get(operationID)
	if !ok {
		return model.Operation{}, fmt.Errorf("operation %s not found", operationID)
	}
	if _, err := c.repository.Transition(operationID, model.PhaseArriving); err != nil {
		return model.Operation{}, err
	}
	if _, err := c.departure.Arrive(operation.CabinID); err != nil {
		return model.Operation{}, err
	}
	return c.repository.Transition(operationID, model.PhaseCompleted)
}

func (c *Coordinator) Operations() []model.Operation {
	return c.repository.List()
}
