package operation

import (
	"time"

	"github.com/wyw14/cry-117/internal/model"
)

type Summary struct {
	Total       int                          `json:"total"`
	ByPhase     map[model.OperationPhase]int `json:"by_phase"`
	Active      []model.Operation            `json:"active"`
	GeneratedAt time.Time                    `json:"generated_at"`
}

func Summarize(operations []model.Operation) Summary {
	summary := Summary{
		Total:       len(operations),
		ByPhase:     make(map[model.OperationPhase]int),
		GeneratedAt: time.Now().UTC(),
	}
	for _, operation := range operations {
		summary.ByPhase[operation.Phase]++
		if operation.Phase != model.PhaseCompleted && operation.Phase != model.PhaseFaulted {
			summary.Active = append(summary.Active, operation)
		}
	}
	return summary
}
