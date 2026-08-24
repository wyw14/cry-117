package drive

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-117/internal/journal"
	"github.com/wyw14/cry-117/internal/model"
)

type SetpointPolicy struct {
	mu         sync.RWMutex
	store      *journal.Store
	normalMPS  float64
	reducedMPS float64
	level      model.SafetyLevel
}

func NewSetpointPolicy(store *journal.Store, normalMPS, reducedMPS float64) (*SetpointPolicy, error) {
	if normalMPS <= 0 || reducedMPS <= 0 || reducedMPS >= normalMPS {
		return nil, fmt.Errorf("invalid drive speed policy")
	}
	return &SetpointPolicy{store: store, normalMPS: normalMPS, reducedMPS: reducedMPS, level: model.SafetyReady}, nil
}

func (p *SetpointPolicy) Apply(level model.SafetyLevel) (float64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.level = level
	var target float64
	switch level {
	case model.SafetyReady:
		target = p.normalMPS
	case model.SafetyReduced:
		target = p.reducedMPS
	case model.SafetyStopped, model.SafetyUnknown:
		target = 0
	default:
		return 0, fmt.Errorf("unknown safety level %s", level)
	}
	if _, err := p.store.Append("drive.setpoint", "drive", "", map[string]any{"level": level, "target_mps": target}); err != nil {
		return 0, err
	}
	return target, nil
}

func (p *SetpointPolicy) Current() (model.SafetyLevel, float64) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	switch p.level {
	case model.SafetyReady:
		return p.level, p.normalMPS
	case model.SafetyReduced:
		return p.level, p.reducedMPS
	default:
		return p.level, 0
	}
}
