package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"antifraud/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *GraphRepository) CountOtherUsersByCard(ctx context.Context, cardToken string, excludePhone string, since time.Duration) (int, error) {
	query := `
		SELECT COUNT(DISTINCT user_phone)
		FROM orders
		WHERE card_token = $1 AND user_phone != $2 AND created_at >= $3
	`
	thresholdTime := time.Now().Add(-since)

	var count int
	err := r.pool.QueryRow(ctx, query, cardToken, excludePhone, thresholdTime).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil

}
func (r *GraphRepository) CountOtherUsersByDevice(ctx context.Context, deviceFingerprint string, excludePhone string, since time.Duration) (int, error) {
	query := `
		SELECT COUNT(DISTINCT user_phone)
		FROM orders
		WHERE device_fingerprint = $1 AND user_phone != $2 AND created_at >= $3
	`
	thresholdTime := time.Now().Add(-since)

	var count int
	err := r.pool.QueryRow(ctx, query, deviceFingerprint, excludePhone, thresholdTime).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *GraphRepository) CountOrdersByBuilding(ctx context.Context, buildingHash string, since time.Duration) (int, error) {
	query := `
		SELECT COUNT(id)
		FROM orders
		WHERE building_hash = $1 AND created_at >= $2
	`

	thresholdTime := time.Now().Add(-since)

	var count int
	err := r.pool.QueryRow(ctx, query, buildingHash, thresholdTime).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *GraphRepository) SaveOrder(ctx context.Context, order *domain.Order) error {
	query := `
		INSERT INTO orders (id, user_phone, card_token, device_fingerprint, building_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		order.ID,
		order.UserNumber,
		order.CardToken,
		order.DeviceFingerprint,
		order.BuildingHash,
		order.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: %s", domain.ErrOrderExists, order.ID)
		}
		return err
	}
	return nil

}

func (r *GraphRepository) SaveEvaluation(ctx context.Context, orderID string, result *domain.EvaluationResult) error {
	query := `
		INSERT INTO evaluations(order_id, verdict, risk_score, rule_results)
		VALUES($1, $2, $3, $4)
	`
	_, err := r.pool.Exec(
		ctx,
		query,
		orderID,
		string(result.Verdict),
		result.RiskScore,
		result.RuleResults,
	)

	return err
}

func (r *GraphRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}
