package model

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type OperationID string
type CabinID string
type CommandID string
type EvidenceID string
type RescueID string
type SessionID string
type StationID string
type SlotID string

func NewOperationID() OperationID {
	return OperationID(uuid.NewString())
}

func NewCommandID() CommandID {
	return CommandID(uuid.NewString())
}

func NewEvidenceID() EvidenceID {
	return EvidenceID(uuid.NewString())
}

func NewRescueID() RescueID {
	return RescueID(uuid.NewString())
}

func NewSessionID() SessionID {
	return SessionID(uuid.NewString())
}

func NewCabinID(value string) (CabinID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("cabin id is required")
	}
	return CabinID(value), nil
}

func NewStationID(value string) (StationID, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "lower", "upper":
		return StationID(value), nil
	default:
		return "", fmt.Errorf("unknown station %q", value)
	}
}

func NewSlotID(value string) (SlotID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("slot id is required")
	}
	return SlotID(value), nil
}

func (id OperationID) String() string {
	return string(id)
}

func (id CabinID) String() string {
	return string(id)
}

func (id CommandID) String() string {
	return string(id)
}

func (id EvidenceID) String() string {
	return string(id)
}

func (id RescueID) String() string {
	return string(id)
}

func (id StationID) String() string {
	return string(id)
}

func (id SlotID) String() string {
	return string(id)
}
