package model

import "fmt"

type OperationPhase string

const (
	PhasePlanned   OperationPhase = "planned"
	PhaseBoarding  OperationPhase = "boarding"
	PhaseDeparting OperationPhase = "departing"
	PhaseRunning   OperationPhase = "running"
	PhaseArriving  OperationPhase = "arriving"
	PhaseCompleted OperationPhase = "completed"
	PhaseStopped   OperationPhase = "stopped"
	PhaseFaulted   OperationPhase = "faulted"
	PhaseRescue    OperationPhase = "rescue"
)

type SafetyLevel string

const (
	SafetyReady   SafetyLevel = "ready"
	SafetyReduced SafetyLevel = "reduced"
	SafetyStopped SafetyLevel = "stopped"
	SafetyUnknown SafetyLevel = "unknown"
)

type CommandStatus string

const (
	CommandPending   CommandStatus = "pending"
	CommandAccepted  CommandStatus = "accepted"
	CommandConfirmed CommandStatus = "confirmed"
	CommandFailed    CommandStatus = "failed"
	CommandCancelled CommandStatus = "cancelled"
)

type ControlOwner string

const (
	OwnerNone   ControlOwner = "none"
	OwnerDrive  ControlOwner = "drive"
	OwnerRescue ControlOwner = "rescue"
)

func CanTransition(from, to OperationPhase) bool {
	allowed := map[OperationPhase]map[OperationPhase]bool{
		PhasePlanned:   {PhaseBoarding: true, PhaseStopped: true, PhaseFaulted: true},
		PhaseBoarding:  {PhaseDeparting: true, PhaseStopped: true, PhaseFaulted: true},
		PhaseDeparting: {PhaseRunning: true, PhaseStopped: true, PhaseFaulted: true},
		PhaseRunning:   {PhaseArriving: true, PhaseStopped: true, PhaseFaulted: true, PhaseRescue: true},
		PhaseArriving:  {PhaseCompleted: true, PhaseStopped: true, PhaseFaulted: true},
		PhaseStopped:   {PhaseBoarding: true, PhaseRescue: true, PhaseFaulted: true},
		PhaseFaulted:   {PhaseStopped: true, PhaseRescue: true},
		PhaseRescue:    {PhaseStopped: true, PhaseCompleted: true},
	}
	return allowed[from][to]
}

func ValidateTransition(from, to OperationPhase) error {
	if from == to {
		return nil
	}
	if !CanTransition(from, to) {
		return fmt.Errorf("operation cannot transition from %s to %s", from, to)
	}
	return nil
}

func MostRestrictive(left, right SafetyLevel) SafetyLevel {
	rank := map[SafetyLevel]int{
		SafetyReady:   1,
		SafetyReduced: 2,
		SafetyStopped: 3,
		SafetyUnknown: 4,
	}
	if rank[right] > rank[left] {
		return right
	}
	return left
}

func (status CommandStatus) Terminal() bool {
	return status == CommandConfirmed || status == CommandFailed || status == CommandCancelled
}
