package model

import "time"

type Operation struct {
	ID        OperationID    `json:"id"`
	CabinID   CabinID        `json:"cabin_id"`
	StationID StationID      `json:"station_id"`
	Phase     OperationPhase `json:"phase"`
	Revision  uint64         `json:"revision"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Cabin struct {
	ID                CabinID   `json:"id"`
	EquipmentRevision uint64    `json:"equipment_revision"`
	Passengers        int       `json:"passengers"`
	InTransit         bool      `json:"in_transit"`
	SlotID            SlotID    `json:"slot_id,omitempty"`
	MaintenanceUntil  time.Time `json:"maintenance_until,omitempty"`
}

type Slot struct {
	ID           SlotID    `json:"id"`
	Owner        CabinID   `json:"owner,omitempty"`
	Fence        uint64    `json:"fence"`
	AcquiredAt   time.Time `json:"acquired_at,omitempty"`
	LastSpeedMPS float64   `json:"last_speed_mps"`
}

type DeviceCommand struct {
	ID          CommandID     `json:"id"`
	AttemptID   string        `json:"attempt_id"`
	OperationID OperationID   `json:"operation_id"`
	Device      string        `json:"device"`
	Action      string        `json:"action"`
	Epoch       uint64        `json:"epoch"`
	Status      CommandStatus `json:"status"`
	Message     string        `json:"message,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type WeatherReading struct {
	EvidenceID EvidenceID `json:"evidence_id"`
	SensorID   string     `json:"sensor_id"`
	WindMPS    float64    `json:"wind_mps"`
	ObservedAt time.Time  `json:"observed_at"`
	Valid      bool       `json:"valid"`
	Error      string     `json:"error,omitempty"`
}

type MotionProof struct {
	OperationID OperationID `json:"operation_id"`
	Epoch       uint64      `json:"epoch"`
	SpeedMPS    float64     `json:"speed_mps"`
	TorqueZero  bool        `json:"torque_zero"`
	ObservedAt  time.Time   `json:"observed_at"`
}

type GripInspection struct {
	EvidenceID  EvidenceID `json:"evidence_id"`
	CabinID     CabinID    `json:"cabin_id"`
	Revision    uint64     `json:"revision"`
	Passed      bool       `json:"passed"`
	InspectedAt time.Time  `json:"inspected_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
}

type Event struct {
	Sequence    uint64      `json:"sequence"`
	ID          EvidenceID  `json:"id"`
	Kind        string      `json:"kind"`
	AggregateID string      `json:"aggregate_id"`
	OperationID OperationID `json:"operation_id,omitempty"`
	OccurredAt  time.Time   `json:"occurred_at"`
	Payload     []byte      `json:"payload,omitempty"`
}

type EmergencySnapshot struct {
	CapturedAt time.Time       `json:"captured_at"`
	Operations []Operation     `json:"operations"`
	Cabins     []Cabin         `json:"cabins"`
	Slots      []Slot          `json:"slots"`
	Commands   []DeviceCommand `json:"commands"`
	Owner      ControlOwner    `json:"owner"`
	Fence      uint64          `json:"fence"`
}

type RescuePlan struct {
	ID          RescueID    `json:"id"`
	OperationID OperationID `json:"operation_id"`
	Cabins      []CabinID   `json:"cabins"`
	Slots       []SlotID    `json:"slots"`
	Weather     SafetyLevel `json:"weather"`
	Fence       uint64      `json:"fence"`
	CreatedAt   time.Time   `json:"created_at"`
}

type PublicState struct {
	Safety     SafetyLevel      `json:"safety"`
	Owner      ControlOwner     `json:"owner"`
	Operations []Operation      `json:"operations"`
	Cabins     []Cabin          `json:"cabins"`
	Slots      []Slot           `json:"slots"`
	Weather    []WeatherReading `json:"weather"`
	UpdatedAt  time.Time        `json:"updated_at"`
}
