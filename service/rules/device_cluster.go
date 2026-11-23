package rules

import (
	"antifraud/domain"
	"antifraud/repository"
	"context"
	"fmt"
)

type DeviceClusterRule struct {
	repo repository.GraphRepository
}

func NewDeviceClusterRule(repo repository.GraphRepository) *DeviceClusterRule {
	return &DeviceClusterRule{repo: repo}
}

func (r *DeviceClusterRule) Name() string {
	return "device_cluster"
}

func (r *DeviceClusterRule) Evaluate(ctx context.Context, order *domain.Order) (int, error) {
	if order.DeviceFingerprint == "" {
		return 0, nil // добавить ошибку для пустой сторки
	}

	othUserCount, err := r.repo.CountOtherUsersByDevice(ctx, order.DeviceFingerprint, order.UserNumber)
	if err != nil {
		return 0, fmt.Errorf("failed to evalute fingerprint: %w", err)
	}

	switch {
	case othUserCount >= 3:
		return 90, nil
	case othUserCount == 2:
		return 60, nil
	case othUserCount == 1:
		return 30, nil
	default:
		return 0, nil
	}

}
