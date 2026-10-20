package service

import (
	"antifraud/domain"
)

type ruleOutcome struct {
	ruleName string
	score    int
	err      error
}

type Engine struct {
	rules []domain.Rule
}

func NewEngine(rules []domain.Rule) *Engine {
	return &Engine{
		rules: rules,
	}
}
