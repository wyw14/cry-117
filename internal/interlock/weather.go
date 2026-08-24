package interlock

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-117/internal/drive"
	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type WeatherGate struct {
	mu        sync.RWMutex
	store     *journal.Store
	setpoints *drive.SetpointPolicy
	level     model.SafetyLevel
	reading   model.WeatherReading
}

func NewWeatherGate(store *journal.Store, setpoints *drive.SetpointPolicy) *WeatherGate {
	return &WeatherGate{store: store, setpoints: setpoints, level: model.SafetyUnknown}
}

func (g *WeatherGate) Apply(level model.SafetyLevel, reading model.WeatherReading) error {
	if !reading.Valid && level != model.SafetyUnknown {
		return fmt.Errorf("invalid reading must produce unknown safety")
	}
	target, err := g.setpoints.Apply(level)
	if err != nil {
		return err
	}
	g.mu.Lock()
	g.level = level
	g.reading = reading
	g.mu.Unlock()
	_, err = g.store.Append("interlock.weather", reading.SensorID, "", map[string]any{
		"level":       level,
		"target_mps":  target,
		"evidence_id": reading.EvidenceID,
	})
	return err
}

func (g *WeatherGate) Snapshot() (model.SafetyLevel, model.WeatherReading) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.level, g.reading
}
