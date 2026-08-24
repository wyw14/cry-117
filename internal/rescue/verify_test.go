package rescue

import (
	"testing"

	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
)

func TestFailedRescueTakeoverLeavesRecoverableSafeState(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	owners := drive.NewOwnershipManager(store)
	leases := line.NewLeaseManager(store)
	takeover := NewTakeover(leases, owners, store, &MemoryWinch{Available: false})
	if _, err := takeover.Acquire(model.NewRescueID()); err == nil {
		t.Fatal("unavailable rescue winch acquired control")
	}
	ownership := owners.Snapshot()
	if ownership.Owner != model.OwnerDrive || ownership.Disabled {
		t.Fatalf("failed takeover stranded drive ownership: %+v", ownership)
	}
	if lease := leases.Current(); lease.Owner == model.OwnerRescue {
		t.Fatalf("failed takeover retained rescue lease: %+v", lease)
	}
	winch := &MemoryWinch{Available: true}
	retry := NewTakeover(leases, owners, store, winch)
	lease, err := retry.Acquire(model.NewRescueID())
	if err != nil {
		t.Fatalf("safe state did not allow another takeover: %v", err)
	}
	if lease.Owner != model.OwnerRescue {
		t.Fatalf("retry did not acquire rescue control: %+v", lease)
	}
}
