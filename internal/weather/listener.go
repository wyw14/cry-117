package weather

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-117/internal/model"
)

type ChangeHandler func(model.SafetyLevel, model.WeatherReading) error

type Listener struct {
	mu       sync.RWMutex
	handlers []ChangeHandler
	last     model.SafetyLevel
}

func NewListener() *Listener {
	return &Listener{last: model.SafetyUnknown}
}

func (l *Listener) Subscribe(handler ChangeHandler) error {
	if handler == nil {
		return fmt.Errorf("weather handler is required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.handlers = append(l.handlers, handler)
	return nil
}

func (l *Listener) Publish(level model.SafetyLevel, reading model.WeatherReading) error {
	l.mu.Lock()
	changed := level != l.last
	l.last = level
	handlers := append([]ChangeHandler(nil), l.handlers...)
	l.mu.Unlock()
	if !changed {
		return nil
	}
	for _, handler := range handlers {
		if err := handler(level, reading); err != nil {
			return fmt.Errorf("weather change handler: %w", err)
		}
	}
	return nil
}

func (l *Listener) Current() model.SafetyLevel {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.last
}
