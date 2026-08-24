package station

import (
	"encoding/binary"
	"fmt"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/model"
)

type Passage struct {
	StationID model.StationID `json:"station_id"`
	CabinID   model.CabinID   `json:"cabin_id"`
	Raw       uint8           `json:"raw"`
	Sequence  uint64          `json:"sequence"`
	Flags     uint16          `json:"flags"`
}

type Codec struct {
	sequences *cabin.SequenceTracker
}

func NewCodec(sequences *cabin.SequenceTracker) *Codec {
	return &Codec{sequences: sequences}
}

func (c *Codec) Decode(stationID model.StationID, packet []byte) (Passage, error) {
	if len(packet) < 5 {
		return Passage{}, fmt.Errorf("station packet needs at least five bytes")
	}
	raw := packet[0]
	nameLength := int(packet[1])
	if nameLength == 0 || 2+nameLength+2 > len(packet) {
		return Passage{}, fmt.Errorf("station packet cabin length is invalid")
	}
	cabinID, err := model.NewCabinID(string(packet[2 : 2+nameLength]))
	if err != nil {
		return Passage{}, err
	}
	sequence, err := c.sequences.Extend(stationID, raw)
	if err != nil {
		return Passage{}, err
	}
	flags := binary.BigEndian.Uint16(packet[2+nameLength : 4+nameLength])
	return Passage{StationID: stationID, CabinID: cabinID, Raw: raw, Sequence: sequence, Flags: flags}, nil
}

func EncodePassage(raw uint8, cabinID model.CabinID, flags uint16) ([]byte, error) {
	if len(cabinID) == 0 || len(cabinID) > 255 {
		return nil, fmt.Errorf("cabin id length is invalid")
	}
	packet := make([]byte, 4+len(cabinID))
	packet[0] = raw
	packet[1] = byte(len(cabinID))
	copy(packet[2:], cabinID)
	binary.BigEndian.PutUint16(packet[2+len(cabinID):], flags)
	return packet, nil
}
