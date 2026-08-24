package brake

import (
	"fmt"

	"github.com/wyw14/cry-117/internal/model"
)

type EmergencyController struct {
	service *Service
}

func NewEmergencyController(service *Service) *EmergencyController {
	return &EmergencyController{service: service}
}

func (c *EmergencyController) Trigger(operationID model.OperationID, reason string) (model.DeviceCommand, error) {
	if reason == "" {
		return model.DeviceCommand{}, fmt.Errorf("emergency reason is required")
	}
	attemptID := operationID.String() + ":emergency:" + reason
	return c.service.Apply(attemptID, operationID, true)
}

func (c *EmergencyController) Active() bool {
	state := c.service.Snapshot()
	return state.Applied && state.Emergency
}

func (c *EmergencyController) State() State {
	return c.service.Snapshot()
}
