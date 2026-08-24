package rescue

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
)

type Winch interface {
	Start(model.RescueID) error
	Stop(model.RescueID) error
}

type Takeover struct {
	leases *line.LeaseManager
	owners *drive.OwnershipManager
	store  *journal.Store
	winch  Winch
}

func NewTakeover(leases *line.LeaseManager, owners *drive.OwnershipManager, store *journal.Store, winch Winch) *Takeover {
	return &Takeover{leases: leases, owners: owners, store: store, winch: winch}
}

func (t *Takeover) Acquire(rescueID model.RescueID) (line.Lease, error) {
	lease, err := t.leases.Acquire(model.OwnerRescue, 5*time.Minute)
	if err != nil {
		return line.Lease{}, err
	}
	if _, err := t.owners.Transfer(model.OwnerDrive, model.OwnerRescue, "rescue takeover"); err != nil {
		_ = t.leases.Release(model.OwnerRescue, lease.Token)
		return line.Lease{}, err
	}
	if err := t.winch.Start(rescueID); err != nil {
		_, restoreErr := t.owners.RestoreSafe("rescue winch start failed")
		releaseErr := t.leases.Release(model.OwnerRescue, lease.Token)
		if restoreErr != nil || releaseErr != nil {
			return line.Lease{}, fmt.Errorf("winch start: %v; owner restore: %v; lease release: %v", err, restoreErr, releaseErr)
		}
		return line.Lease{}, fmt.Errorf("start rescue winch: %w", err)
	}
	if _, err := t.store.Append("rescue.takeover", rescueID.String(), "", lease); err != nil {
		return line.Lease{}, err
	}
	return lease, nil
}

func (t *Takeover) Release(rescueID model.RescueID, lease line.Lease) error {
	if err := t.winch.Stop(rescueID); err != nil {
		return err
	}
	if _, err := t.owners.RestoreSafe("rescue released control"); err != nil {
		return err
	}
	return t.leases.Release(model.OwnerRescue, lease.Token)
}

type MemoryWinch struct {
	Available bool
	Active    model.RescueID
}

func (w *MemoryWinch) Start(id model.RescueID) error {
	if !w.Available {
		return fmt.Errorf("auxiliary winch unavailable")
	}
	w.Active = id
	return nil
}

func (w *MemoryWinch) Stop(id model.RescueID) error {
	if w.Active != id {
		return fmt.Errorf("rescue winch session changed")
	}
	w.Active = ""
	return nil
}
