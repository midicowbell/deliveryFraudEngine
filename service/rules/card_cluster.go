package rules

import (
	"antifraud/domain"
	"antifraud/repository"
	"context"
	"fmt"
)

type CardClusterRule struct {
	repo repository.GraphRepository
}

func NewCardClusterRule(repo repository.GraphRepository) *CardClusterRule {
	return &CardClusterRule{repo: repo}
}

func (r *CardClusterRule) Name() string {
	return "card_cluster"
}

func (r *CardClusterRule) Evaluate(ctx context.Context, order *domain.Order) (int, error) {
	if order.CardToken == "" { // добавить ошибку для пустой сторки
		return 0, nil
	}

	othUserCount, err := r.repo.CountOtherUsersByCard(ctx, order.CardToken, order.UserNumber)
	if err != nil {
		return 0, fmt.Errorf("failed to evalute card token %w", err)
	}

	switch {
	case othUserCount >= 3:
		return 80, nil
	case othUserCount == 2:
		return 50, nil
	case othUserCount == 1:
		return 25, nil
	default:
		return 0, nil
	}
}
