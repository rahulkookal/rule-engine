package rules

import "rahulkookal.com/rule-engine/internal/domain"

type VelocityRule struct {
	MaxAllowed int
	Score      int
}

func (r VelocityRule) Evaluate(ctx domain.Context) domain.Result {
	if ctx.Velocity > r.MaxAllowed {
		return domain.Result{
			Score:  r.Score,
			Reason: "High Velocity",
		}
	}

	return domain.Result{
		Score:  0,
		Reason: "Velocity Normal",
	}
}
