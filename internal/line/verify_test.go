package line_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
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

func TestOppositeStationsCannotShareLineSlot(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	commands := journal.NewCommandLog(store)
	cabins := cabin.NewRegistry(store)
	cabinIDs := []model.CabinID{"cabin-lower", "cabin-upper"}
	for _, cabinID := range cabinIDs {
		if _, err := cabins.Register(cabinID, 4); err != nil {
			t.Fatal(err)
		}
	}
	slots := line.NewSlotManager(store, []model.SlotID{"central-slot"})
	maintenance := cabin.NewMaintenanceService(cabins)
	cache := grip.NewEvidenceCache()
	inspector := grip.NewInspector(cabins, cache, store, time.Hour)
	gripService := grip.NewService(inspector, maintenance)
	for _, cabinID := range cabinIDs {
		if _, err := inspector.Inspect(cabinID, true, time.Now().UTC()); err != nil {
			t.Fatal(err)
		}
	}
	owners := drive.NewOwnershipManager(store)
	setpoints, err := drive.NewSetpointPolicy(store, 5, 2)
	if err != nil {
		t.Fatal(err)
	}
	weatherWindow := weather.NewWindow(3, 12, 18)
	weatherListener := weather.NewListener()
	weatherGate := interlock.NewWeatherGate(store, setpoints)
	if err := weatherListener.Subscribe(weatherGate.Apply); err != nil {
		t.Fatal(err)
	}
	reading := model.WeatherReading{EvidenceID: model.NewEvidenceID(), SensorID: "ridge", WindMPS: 2, ObservedAt: time.Now().UTC(), Valid: true}
	weatherWindow.Add(reading)
	if err := weatherListener.Publish(model.SafetyReady, reading); err != nil {
		t.Fatal(err)
	}
	arbiter := interlock.NewArbiter(store, weatherGate)
	if err := arbiter.Record("platform-gates", model.SafetyReady, "confirmed"); err != nil {
		t.Fatal(err)
	}
	safety := interlock.NewSafetyService(arbiter, owners)
	assignments := cabin.NewAssignmentService(cabins)
	admission := station.NewAdmission(safety, gripService, slots, assignments)
	states := drive.NewStateStore(store)
	controller := drive.NewController(commands, states, owners, setpoints)
	release := station.NewReleaseService(cabin.NewSpacingBook(store, 0), commands, store)
	departures := station.NewDepartureService(admission, release, controller)
	operations := operation.NewRepository(store)
	coordinator := operation.NewCoordinator(operations, departures)
	operationIDs := make([]model.OperationID, 0, 2)
	stations := []model.StationID{"lower", "upper"}
	for index, cabinID := range cabinIDs {
		planned, err := coordinator.Plan(cabinID, stations[index])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := coordinator.BeginBoarding(planned.ID); err != nil {
			t.Fatal(err)
		}
		operationIDs = append(operationIDs, planned.ID)
	}
	brakes := brake.NewService(store, commands)
	emergencyBrake := brake.NewEmergencyController(brakes)
	planner := rescue.NewPlanner(cabins, slots, weatherListener)
	if err := weatherListener.Subscribe(planner.Observe); err != nil {
		t.Fatal(err)
	}
	takeover := rescue.NewTakeover(line.NewLeaseManager(store), owners, store, &rescue.MemoryWinch{Available: true})
	rescueCoordinator := rescue.NewCoordinator(planner, takeover, emergencyBrake, store)
	state := monitor.NewStateService(operations, cabins, slots, weatherWindow, arbiter, owners)
	server := api.NewServer(coordinator, state, monitor.NewEventFeed(store), rescueCoordinator, maintenance, gripService)
	start := make(chan struct{})
	statuses := make(chan int, 2)
	var wait sync.WaitGroup
	for index, operationID := range operationIDs {
		wait.Add(1)
		go func(index int, operationID model.OperationID) {
			defer wait.Done()
			<-start
			request := httptest.NewRequest(http.MethodPost, "/api/operations/"+operationID.String()+"/depart", bytes.NewBufferString(`{"attempt_id":"opposite-`+stations[index].String()+`"}`))
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, request)
			statuses <- response.Code
		}(index, operationID)
	}
	close(start)
	wait.Wait()
	close(statuses)
	accepted := 0
	for status := range statuses {
		if status == http.StatusOK {
			accepted++
		}
	}
	if accepted != 1 {
		t.Fatalf("concurrent departures accepted %d cabins for one line slot", accepted)
	}
	occupied := slots.Snapshot()
	if len(occupied) != 1 || occupied[0].Owner == "" {
		t.Fatalf("line slot ownership is inconsistent: %+v", occupied)
	}
}
