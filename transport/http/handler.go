package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"antifraud/domain"
	"antifraud/hasher"
	"antifraud/repository"
	"antifraud/service"
)

type Handler struct {
	engine     *service.Engine
	normalizer *hasher.Normalizer
	repo       repository.GraphRepository
	logger     *slog.Logger
}

func NewHandler(engine *service.Engine, normalizer *hasher.Normalizer,
	repo repository.GraphRepository,
	logger *slog.Logger) *Handler {
	return &Handler{
		engine:     engine,
		normalizer: normalizer,
		repo:       repo,
		logger:     logger,
	}
}

func (h *Handler) EvaluateOrder(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var req EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("failed to decode request body", slog.String("error", err.Error()))
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json payload"})
		return
	}

	if req.OrderID == "" || req.UserID == "" {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "order_id and user_id are required"})
		return
	}

	order := req.ToOrder()
	h.normalizer.NormalizeOrder(order)

	if len(order.UserNumber) != 11 || order.UserNumber[0] != '7' {
		h.logger.Error("invalid user_id: expected phone number",
			slog.String("order_id", order.ID),
		)
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user_id: expected phone number"})
		return
	}

	if order.CardToken == "" || order.DeviceFingerprint == "" || order.BuildingHash == "" {
		h.logger.Warn("invalid card_token, building_hash, device_fingerprint: variables are empty",
			slog.String("order_id", order.ID),
		)

		h.writeJSON(w, http.StatusBadRequest, map[string]string{"error": "card_hash, device_fingerprint and building_hash are required"})
		return
	}

	result, err := h.engine.Evaluate(r.Context(), order)
	if err != nil {
		h.logger.Warn("engine evaluation finished with warning",
			slog.String("order_id", order.ID),
			slog.String("error", err.Error()),
		)
	}

	if err := h.repo.SaveOrder(r.Context(), order); err != nil {
		if errors.Is(err, domain.ErrOrderExists) {
			h.logger.Warn("duplicate order",
				slog.String("order_id", order.ID),
			)
			h.writeJSON(w, http.StatusConflict, map[string]string{"error": "order already exists"})
			return
		}
		h.logger.Error("failed to save order to graph",
			slog.String("order_id", order.ID),
			slog.String("error", err.Error()),
		)
	}

	resp := EvaluateResponse{
		Verdict:     string(result.Verdict),
		RiskScore:   result.RiskScore,
		RuleResults: result.RuleResults,
	}

	if err := h.repo.SaveEvaluation(r.Context(), order.ID, result); err != nil {
		h.logger.Error("failed to save results to evaluations",
			slog.String("order_id", order.ID),
			slog.String("error", err.Error()),
		)
	}

	h.logger.Info("order evaluated",
		slog.String("order_id", order.ID),
		slog.String("verdict", resp.Verdict),
		slog.Int("risk_score", resp.RiskScore),
		slog.Int64("latency_ms", time.Since(start).Milliseconds()),
	)

	h.writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode json response", slog.String("error", err.Error()))
	}
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()
	if err := h.repo.Ping(ctx); err != nil {
		h.logger.Error("health check failed", slog.String("error", err.Error()))
		h.writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error"})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
