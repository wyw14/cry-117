package interlock

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type Fact struct {
	Name       string            `json:"name"`
	Level      model.SafetyLevel `json:"level"`
	ObservedAt time.Time         `json:"observed_at"`
	Detail     string            `json:"detail"`
}

type Arbiter struct {
	mu      sync.RWMutex
	store   *journal.Store
	facts   map[string]Fact
	weather *WeatherGate
}

func NewArbiter(store *journal.Store, weather *WeatherGate) *Arbiter {
	return &Arbiter{store: store, weather: weather, facts: make(map[string]Fact)}
}

func (a *Arbiter) Record(name string, level model.SafetyLevel, detail string) error {
	if name == "" {
		return fmt.Errorf("interlock fact name is required")
	}
	fact := Fact{Name: name, Level: level, ObservedAt: time.Now().UTC(), Detail: detail}
	a.mu.Lock()
	a.facts[name] = fact
	a.mu.Unlock()
	_, err := a.store.Append("interlock.fact", name, "", fact)
	return err
}

func (a *Arbiter) Level() model.SafetyLevel {
	a.mu.RLock()
	defer a.mu.RUnlock()
	level, _ := a.weather.Snapshot()
	for _, fact := range a.facts {
		level = model.MostRestrictive(level, fact.Level)
	}
	return level
}

func (a *Arbiter) Facts() []Fact {
	a.mu.RLock()
	defer a.mu.RUnlock()
	result := make([]Fact, 0, len(a.facts))
	for _, fact := range a.facts {
		result = append(result, fact)
	}
	return result
}
