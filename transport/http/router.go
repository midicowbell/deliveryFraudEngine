package http

import (
	"antifraud/transport/http/middleware"
	"net/http"
	"time"
)

func NewRouter(h *Handler, timeout time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("POST /evaluate", h.EvaluateOrder)

	return middleware.Timeout(timeout)(mux)
}
