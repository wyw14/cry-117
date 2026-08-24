package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-117/internal/api"
	"github.com/wyw14/cry-117/internal/brake"
	"github.com/wyw14/cry-117/internal/cabin"
	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/grip"
	"github.com/wyw14/cry-117/internal/interlock"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/line"
	"github.com/wyw14/cry-117/internal/model"
	"github.com/wyw14/cry-117/internal/monitor"
	"github.com/wyw14/cry-117/internal/operation"
	"github.com/wyw14/cry-117/internal/rescue"
	"github.com/wyw14/cry-117/internal/station"
	"github.com/wyw14/cry-117/internal/weather"
)

func main() {
	address := flag.String("addr", "127.0.0.1:21217", "")
	dataRoot := flag.String("data", filepath.Join(os.TempDir(), "cableride-data"), "")
	flag.Parse()
	server, err := buildServer(*dataRoot)
	if err != nil {
		log.Fatal(err)
	}
	httpServer := server.HTTP(*address)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()
	log.Printf("CableRide listening on %s", *address)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func buildServer(dataRoot string) (*api.Server, error) {
	store, err := journal.NewStore(dataRoot)
	if err != nil {
		return nil, err
	}
	commands := journal.NewCommandLog(store)
	cabins := cabin.NewRegistry(store)
	for index := 1; index <= 12; index++ {
		id, err := model.NewCabinID(fmt.Sprintf("cabin-%02d", index))
		if err != nil {
			return nil, err
		}
		if _, err := cabins.Register(id, 0); err != nil {
			return nil, err
		}
	}
	slotIDs := make([]model.SlotID, 0, 8)
	for index := 1; index <= 8; index++ {
		id, err := model.NewSlotID(fmt.Sprintf("segment-%02d", index))
		if err != nil {
			return nil, err
		}
		slotIDs = append(slotIDs, id)
	}
	slots := line.NewSlotManager(store, slotIDs)
	telemetry := line.NewTelemetry(store)
	leases := line.NewLeaseManager(store)
	assignments := cabin.NewAssignmentService(cabins)
	maintenance := cabin.NewMaintenanceService(cabins)
	sequences := cabin.NewSequenceTracker(store)
	spacing := cabin.NewSpacingBook(store, 5*time.Second)
	cache := grip.NewEvidenceCache()
	inspector := grip.NewInspector(cabins, cache, store, 12*time.Hour)
	gripService := grip.NewService(inspector, maintenance)
	for _, cabinState := range cabins.Snapshot() {
		if _, err := inspector.Inspect(cabinState.ID, true, time.Now().UTC()); err != nil {
			return nil, err
		}
	}
	stateStore := drive.NewStateStore(store)
	owners := drive.NewOwnershipManager(store)
	setpoints, err := drive.NewSetpointPolicy(store, 5.0, 2.0)
	if err != nil {
		return nil, err
	}
	controller := drive.NewController(commands, stateStore, owners, setpoints)
	brakes := brake.NewService(store, commands)
	emergencyBrake := brake.NewEmergencyController(brakes)
	_ = brake.NewReleaseBarrier(brakes, stateStore, telemetry, 3*time.Second)
	weatherWindow := weather.NewWindow(5, 12.0, 18.0)
	weatherListener := weather.NewListener()
	weatherGate := interlock.NewWeatherGate(store, setpoints)
	if err := weatherListener.Subscribe(weatherGate.Apply); err != nil {
		return nil, err
	}
	sensor := &weather.StaticSensor{WindMPS: 2.0}
	receiver := weather.NewReceiver("ridge-primary", sensor, store, weatherWindow, weatherListener)
	if _, err := receiver.Sample(context.Background()); err != nil {
		return nil, err
	}
	arbiter := interlock.NewArbiter(store, weatherGate)
	if err := arbiter.Record("platform-gates", model.SafetyReady, "all platform gates confirmed"); err != nil {
		return nil, err
	}
	safety := interlock.NewSafetyService(arbiter, owners)
	admission := station.NewAdmission(safety, gripService, slots, assignments)
	release := station.NewReleaseService(spacing, commands, store)
	departure := station.NewDepartureService(admission, release, controller)
	codec := station.NewCodec(sequences)
	packet, err := station.EncodePassage(1, model.CabinID("cabin-01"), 1)
	if err != nil {
		return nil, err
	}
	if _, err := codec.Decode(model.StationID("lower"), packet); err != nil {
		return nil, err
	}
	operations := operation.NewRepository(store)
	operationCoordinator := operation.NewCoordinator(operations, departure)
	emergencyService := operation.NewEmergencyService(operations, cabins, slots, commands, owners, emergencyBrake, store)
	if store.SnapshotExists("emergency") {
		if _, err := emergencyService.Restore(); err != nil {
			return nil, err
		}
	}
	planner := rescue.NewPlanner(cabins, slots, weatherListener)
	if err := weatherListener.Subscribe(planner.Observe); err != nil {
		return nil, err
	}
	winch := &rescue.MemoryWinch{Available: true}
	takeover := rescue.NewTakeover(leases, owners, store, winch)
	rescueCoordinator := rescue.NewCoordinator(planner, takeover, emergencyBrake, store)
	state := monitor.NewStateService(operations, cabins, slots, weatherWindow, arbiter, owners)
	feed := monitor.NewEventFeed(store)
	publisher := monitor.NewSnapshotPublisher(state, store)
	if _, err := publisher.Encoded(); err != nil {
		return nil, err
	}
	replayer := journal.NewReplayer(store)
	if err := replayer.Register("monitor.snapshot", func(model.Event) error { return nil }); err != nil {
		return nil, err
	}
	if _, err := replayer.Replay(store.LastSequence()); err != nil {
		return nil, err
	}
	return api.NewServer(operationCoordinator, state, feed, rescueCoordinator, maintenance, gripService), nil
}
