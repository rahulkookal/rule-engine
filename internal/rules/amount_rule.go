package rules

import "rahulkookal.com/rule-engine/internal/domain"

type AmountRule struct {
	Threshold float64
}

func (r AmountRule) Evaluate(ctx domain.Context) domain.Result {
	if ctx.Amount > r.Threshold {
		return domain.Result{
			Score:  50,
			Reason: "High Amount",
		}
	}

	return domain.Result{
		Score:  10,
		Reason: "Low Amount",
	}
}
