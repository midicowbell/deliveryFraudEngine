package repository

import (
	"antifraud/domain"
	"context"
	"time"
)

// определяет контракт для поиска связей между заказами и сохранения истории
type GraphRepository interface {
	// возвращает количество других пользователей, оплачивавших этой картой
	CountOtherUsersByCard(ctx context.Context, cardToken string, excludePhone string, since time.Duration) (int, error)

	// возвращает количество других пользователей с тем же отпечатком устройства
	CountOtherUsersByDevice(ctx context.Context, deviceFingerprint string, excludePhone string, since time.Duration) (int, error)

	// возвращает количество заказов на конкретный дом за указанный период времени
	CountOrdersByBuilding(ctx context.Context, buildingHash string, since time.Duration) (int, error)

	// сохраняет оформленный заказ в граф для будущих проверок
	SaveOrder(ctx context.Context, order *domain.Order) error
	// сохраняет вердикты по заказам
	SaveEvaluation(ctx context.Context, orderID string, result *domain.EvaluationResult) error
	// пингует сервис на работоспособность
	Ping(ctx context.Context) error
}
