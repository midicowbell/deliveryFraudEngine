package rules

import (
	"antifraud/domain"
	"antifraud/repository"
	"context"
	"fmt"
	"time"
)

type AddressClusterRule struct {
	repo repository.GraphRepository
}

func NewAddressClusterRule(repo repository.GraphRepository) *AddressClusterRule {
	return &AddressClusterRule{
		repo: repo,
	}
}

func (r *AddressClusterRule) Name() string {
	return "address_density"
}

func (r *AddressClusterRule) Evaluate(ctx context.Context, order *domain.Order) (int, error) {
	if order.BuildingHash == "" {
		return 0, nil // добаивть структуру ошибки
	}
	window := 1 * time.Hour
	othCountUser, err := r.repo.CountOrdersByBuilding(ctx, order.BuildingHash, window)
	if err != nil {
		return 0, fmt.Errorf("failed to evalute addres %w", err)
	}

	switch {
	case othCountUser >= 8:
		return 70, nil
	case othCountUser >= 5:
		return 50, nil
	case othCountUser >= 3:
		return 20, nil
	default:
		return 0, nil
	}

}
