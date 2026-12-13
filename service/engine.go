package service

import (
	"antifraud/domain"
	"context"
	"sync"
	"time"
)

type ruleOutcome struct {
	ruleName string
	score    int
	err      error
}

type Engine struct {
	rules   []domain.Rule
	timeout time.Duration
}

func NewEngine(rules []domain.Rule, timeout time.Duration) *Engine {
	return &Engine{
		rules:   rules,
		timeout: timeout,
	}
}
func (e *Engine) buildResult(score int, ruleResults map[string]int, incomplete bool) *domain.EvaluationResult {
	score = min(score, 100)
	var verdict domain.Verdict
	switch {
	case score >= 70:
		verdict = domain.VerdictReject
	case score >= 30:
		verdict = domain.VerdictReview
	default:
		verdict = domain.VerdictAllow
	}

	if incomplete && verdict == domain.VerdictAllow {
		verdict = domain.VerdictReview
	}

	return &domain.EvaluationResult{
		Verdict:     verdict,
		RiskScore:   score,
		RuleResults: ruleResults,
	}
}
func (e *Engine) Evaluate(ctx context.Context, order *domain.Order) (*domain.EvaluationResult, error) {
	ctxTimeout, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()
	failed := false
	resultsChan := make(chan ruleOutcome, len(e.rules))
	wg := sync.WaitGroup{}

	for _, rule := range e.rules {
		wg.Add(1)
		go func(r domain.Rule) {
			defer wg.Done()
			score, err := r.Evaluate(ctxTimeout, order)
			resultsChan <- ruleOutcome{
				ruleName: r.Name(),
				score:    score,
				err:      err,
			}
		}(rule)
	}
	go func() {
		wg.Wait()
		close(resultsChan)
	}()
	totalScore := 0
	ruleResults := make(map[string]int)
	for {
		select {
		case outcome, ok := <-resultsChan:
			if !ok {
				return e.buildResult(totalScore, ruleResults, failed), nil
			}
			if outcome.err != nil {
				failed = true
				continue
			}
			if outcome.score > 0 {
				totalScore += outcome.score
				ruleResults[outcome.ruleName] = outcome.score
			}
		case <-ctxTimeout.Done():
			failed = true
			return e.buildResult(totalScore, ruleResults, failed), ctxTimeout.Err()
		}
	}
}
