package journal

import (
	"testing"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

func TestEmergencyCheckpointRestoresInTransitCabins(t *testing.T) {
	operationID := model.NewOperationID()
	cabinID := model.CabinID("cabin-03")
	slotID := model.SlotID("segment-04")
	operation := model.Operation{ID: operationID, CabinID: cabinID, StationID: model.StationID("lower"), Phase: model.PhaseStopped, Revision: 4, CreatedAt: time.Now().Add(-time.Hour), UpdatedAt: time.Now()}
	cabin := model.Cabin{ID: cabinID, EquipmentRevision: 2, Passengers: 6, InTransit: true, SlotID: slotID}
	slot := model.Slot{ID: slotID, Owner: cabinID, Fence: 9, AcquiredAt: time.Now().Add(-time.Minute)}
	snapshot, err := BuildEmergencySnapshot([]model.Operation{operation}, []model.Cabin{cabin}, []model.Slot{slot}, nil, model.OwnerDrive, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Cabins) != 1 || len(snapshot.Slots) != 1 {
		t.Fatalf("snapshot omitted active occupancy: cabins=%+v slots=%+v", snapshot.Cabins, snapshot.Slots)
	}
	if !snapshot.Cabins[0].InTransit || snapshot.Cabins[0].Passengers != 6 || snapshot.Slots[0].Owner != cabinID {
		t.Fatalf("snapshot changed active cabin state: %+v %+v", snapshot.Cabins[0], snapshot.Slots[0])
	}
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveEmergency(snapshot); err != nil {
		t.Fatal(err)
	}
	restored, err := store.LoadEmergency()
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Cabins) != 1 || restored.Cabins[0].SlotID != slotID || len(restored.Slots) != 1 {
		t.Fatalf("persisted emergency state lost occupancy: %+v", restored)
	}
}
