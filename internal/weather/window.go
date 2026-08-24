package weather

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type Window struct {
	mu         sync.RWMutex
	maxSamples int
	reducedAt  float64
	stoppedAt  float64
	readings   []model.WeatherReading
	level      model.SafetyLevel
}

func NewWindow(maxSamples int, reducedAt, stoppedAt float64) *Window {
	return &Window{maxSamples: maxSamples, reducedAt: reducedAt, stoppedAt: stoppedAt, level: model.SafetyUnknown}
}

func (w *Window) Add(reading model.WeatherReading) model.SafetyLevel {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.readings = append(w.readings, reading)
	if len(w.readings) > w.maxSamples {
		w.readings = append([]model.WeatherReading(nil), w.readings[len(w.readings)-w.maxSamples:]...)
	}
	w.level = w.evaluate()
	return w.level
}

func (w *Window) evaluate() model.SafetyLevel {
	if len(w.readings) == 0 {
		return model.SafetyUnknown
	}
	values := make([]float64, 0, len(w.readings))
	for _, reading := range w.readings {
		if !reading.Valid {
			return model.SafetyUnknown
		}
		values = append(values, reading.WindMPS)
	}
	sort.Float64s(values)
	peak := values[len(values)-1]
	if peak >= w.stoppedAt {
		return model.SafetyStopped
	}
	if peak >= w.reducedAt {
		return model.SafetyReduced
	}
	return model.SafetyReady
}

func (w *Window) Level() model.SafetyLevel {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.level
}

func (w *Window) Recent(since time.Time) []model.WeatherReading {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]model.WeatherReading, 0, len(w.readings))
	for _, reading := range w.readings {
		if !reading.ObservedAt.Before(since) {
			result = append(result, reading)
		}
	}
	return result
}
