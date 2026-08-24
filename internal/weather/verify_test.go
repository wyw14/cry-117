package weather_test

import (
	"context"
	"errors"
	"testing"

	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/interlock"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
	"github.com/wyw14/cry-117/internal/weather"
)

func TestWindReadFailureKeepsLineStopped(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	setpoints, err := drive.NewSetpointPolicy(store, 5, 2)
	if err != nil {
		t.Fatal(err)
	}
	window := weather.NewWindow(3, 12, 18)
	listener := weather.NewListener()
	gate := interlock.NewWeatherGate(store, setpoints)
	if err := listener.Subscribe(gate.Apply); err != nil {
		t.Fatal(err)
	}
	sensor := &weather.StaticSensor{WindMPS: 22}
	receiver := weather.NewReceiver("ridge-primary", sensor, store, window, listener)
	if _, err := receiver.Sample(context.Background()); err != nil {
		t.Fatal(err)
	}
	level, _ := gate.Snapshot()
	if level != model.SafetyStopped {
		t.Fatalf("high wind produced %s", level)
	}
	sensor.WindMPS = 0
	sensor.Err = errors.New("sensor offline")
	if _, err := receiver.Sample(context.Background()); err == nil {
		t.Fatal("sensor failure was not reported")
	}
	level, reading := gate.Snapshot()
	if level == model.SafetyReady || reading.Valid {
		t.Fatalf("failed reading reopened the line: level=%s reading=%+v", level, reading)
	}
}
