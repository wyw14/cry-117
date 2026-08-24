package drive

import (
	"fmt"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Controller struct {
	commands  *journal.CommandLog
	states    *StateStore
	owners    *OwnershipManager
	setpoints *SetpointPolicy
}

func NewController(commands *journal.CommandLog, states *StateStore, owners *OwnershipManager, setpoints *SetpointPolicy) *Controller {
	return &Controller{commands: commands, states: states, owners: owners, setpoints: setpoints}
}

func (c *Controller) Start(attemptID string, operationID model.OperationID) (model.DeviceCommand, error) {
	ownership := c.owners.Snapshot()
	if ownership.Owner != model.OwnerDrive || ownership.Disabled {
		return model.DeviceCommand{}, fmt.Errorf("main drive is unavailable to operations")
	}
	_, target := c.setpoints.Current()
	if target <= 0 {
		return model.DeviceCommand{}, fmt.Errorf("drive setpoint is stopped")
	}
	state, err := c.states.Begin(operationID, target)
	if err != nil {
		return model.DeviceCommand{}, err
	}
	command, _, err := c.commands.Issue(attemptID, operationID, "main-drive", "start", state.Epoch)
	return command, err
}

func (c *Controller) Stop(attemptID string, operationID model.OperationID) (model.DeviceCommand, error) {
	state := c.states.Snapshot()
	if state.OperationID != operationID {
		return model.DeviceCommand{}, fmt.Errorf("operation is not active on drive")
	}
	command, _, err := c.commands.Issue(attemptID, operationID, "main-drive", "stop", state.Epoch)
	return command, err
}

func (c *Controller) Accept(commandID model.CommandID, epoch uint64) error {
	if _, err := c.commands.Update(commandID, epoch, model.CommandAccepted, "device accepted command"); err != nil {
		return err
	}
	_, err := c.states.Accept(epoch)
	return err
}

func (c *Controller) Confirm(commandID model.CommandID, epoch uint64, proof model.MotionProof) error {
	if _, err := c.commands.Update(commandID, epoch, model.CommandConfirmed, "device confirmed command"); err != nil {
		return err
	}
	return c.states.ApplyProof(proof)
}

func (c *Controller) State() State {
	return c.states.Snapshot()
}
