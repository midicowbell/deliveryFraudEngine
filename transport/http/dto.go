package http

import (
	"antifraud/domain"
	"time"
)

type EvaluateResponse struct {
	Verdict     string         `json:"verdict"`
	RiskScore   int            `json:"risk_score"`
	RuleResults map[string]int `json:"rule_results"`
}

type EvaluateRequest struct {
	OrderID           string  `json:"order_id"`
	UserID            string  `json:"user_id"`
	CardHash          string  `json:"card_hash"`
	DeviceFingerprint string  `json:"device_fingerprint"`
	BuildingHash      string  `json:"building_hash"`
	Amount            float64 `json:"amount"`
}

func (r *EvaluateRequest) ToOrder() *domain.Order {
	return &domain.Order{
		ID:                r.OrderID,
		UserNumber:        r.UserID,
		CardToken:         r.CardHash,
		DeviceFingerprint: r.DeviceFingerprint,
		BuildingHash:      r.BuildingHash,
		CreatedAt:         time.Now(),
	}
}
