package engine

import (
	"os"
	"strconv"
	"sync"

	"rahulkookal.com/rule-engine/internal/domain"
)

const (
	defaultReviewScore = 50
)

type Rule interface {
	Evaluate(ctx domain.Context) domain.Result
}

type RuleEngine struct {
	rules             []Rule
	reviewScoreThresh int
}

func NewRuleEngine(rules []Rule) *RuleEngine {
	return &RuleEngine{
		rules:             rules,
		reviewScoreThresh: loadReviewScore(),
	}
}

func loadReviewScore() int {
	if v := os.Getenv("REVIEW_SCORE_THRESHOLD"); v != "" {
		if val, err := strconv.Atoi(v); err == nil {
			return val
		}
	}
	return defaultReviewScore
}

func (re *RuleEngine) Evaluate(ctx domain.Context) (string, []string) {
	var wg sync.WaitGroup
	results := make(chan domain.Result, len(re.rules))

	for _, rule := range re.rules {
		wg.Add(1)
		go func(r Rule) {
			defer wg.Done()
			results <- r.Evaluate(ctx)
		}(rule)
	}

	wg.Wait()
	close(results)

	totalScore := 0
	reasons := make([]string, 0)

	for res := range results {
		if res.Reject {
			return "REJECT", []string{res.Reason}
		}

		totalScore += res.Score

		if res.Reason != "" {
			reasons = append(reasons, res.Reason)
		}
	}

	if totalScore >= re.reviewScoreThresh {
		return "REVIEW", reasons
	}

	return "ALLOW", reasons
}
