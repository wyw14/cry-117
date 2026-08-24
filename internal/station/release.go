package station

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type ReleaseService struct {
	spacing  *cabin.SpacingBook
	commands *journal.CommandLog
	store    *journal.Store
}

func NewReleaseService(spacing *cabin.SpacingBook, commands *journal.CommandLog, store *journal.Store) *ReleaseService {
	return &ReleaseService{spacing: spacing, commands: commands, store: store}
}

func (s *ReleaseService) Release(attemptID string, operationID model.OperationID, cabinID model.CabinID, stationID model.StationID, epoch uint64) (cabin.DepartureRecord, bool, error) {
	command, duplicate, err := s.commands.Issue(attemptID, operationID, "station-gate-"+stationID.String(), "release", epoch)
	if err != nil {
		return cabin.DepartureRecord{}, false, err
	}
	if duplicate && command.Status == model.CommandFailed {
		return cabin.DepartureRecord{}, false, fmt.Errorf("prior gate release attempt failed: %s", command.Message)
	}
	record := cabin.DepartureRecord{
		AttemptID:   attemptID,
		OperationID: operationID,
		CabinID:     cabinID,
		StationID:   stationID,
		DepartedAt:  time.Now().UTC(),
	}
	recorded, alreadyDone, err := s.spacing.Record(record)
	if err != nil {
		return cabin.DepartureRecord{}, false, err
	}
	if !alreadyDone {
		if _, err := s.store.Append("station.released", stationID.String(), operationID, recorded); err != nil {
			return cabin.DepartureRecord{}, false, err
		}
	}
	return recorded, alreadyDone, nil
}

func (s *ReleaseService) Confirm(commandID model.CommandID, epoch uint64) error {
	_, err := s.commands.Update(commandID, epoch, model.CommandConfirmed, "station gate confirmed")
	return err
}
