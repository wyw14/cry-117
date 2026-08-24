package weather

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Sensor interface {
	ReadWind(context.Context) (float64, error)
}

type Receiver struct {
	sensorID string
	sensor   Sensor
	store    *journal.Store
	window   *Window
	listener *Listener
}

func NewReceiver(sensorID string, sensor Sensor, store *journal.Store, window *Window, listener *Listener) *Receiver {
	return &Receiver{sensorID: sensorID, sensor: sensor, store: store, window: window, listener: listener}
}

func (r *Receiver) Sample(ctx context.Context) (model.WeatherReading, error) {
	value, err := r.sensor.ReadWind(ctx)
	reading := model.WeatherReading{
		EvidenceID: model.NewEvidenceID(),
		SensorID:   r.sensorID,
		WindMPS:    value,
		ObservedAt: time.Now().UTC(),
		Valid:      err == nil,
	}
	if err != nil {
		reading.Error = err.Error()
		reading.WindMPS = 0
	}
	if _, appendErr := r.store.Append("weather.sampled", r.sensorID, "", reading); appendErr != nil {
		return model.WeatherReading{}, appendErr
	}
	// A failed sample carries no wind speed, so it must never be read as calm
	// air. The window treats invalid readings as SafetyUnknown (conservative
	// stop) and only returns to a real verdict once the sensor recovers and
	// valid samples push the bad one out of the sliding window.
	level := r.window.Add(reading)
	if notifyErr := r.listener.Publish(level, reading); notifyErr != nil {
		return reading, notifyErr
	}
	if err != nil {
		return reading, fmt.Errorf("read wind sensor failed: %w", err)
	}
	return reading, nil
}

type StaticSensor struct {
	WindMPS float64
	Err     error
}

func (s *StaticSensor) ReadWind(context.Context) (float64, error) {
	return s.WindMPS, s.Err
}
