package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"
	"subscribe-service/internal/service"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type SubscriptionService interface {
	Create(ctx context.Context, s model.Subscription) (model.Subscription, error)
	GetByID(ctx context.Context, subID uuid.UUID) (model.Subscription, error)
	Update(ctx context.Context, s model.Subscription) (model.Subscription, error)
	Delete(ctx context.Context, subID uuid.UUID) error
	List(ctx context.Context, f service.ListSubscriptionFilter) (pagination.Page[model.Subscription], error)
	CalculateCost(ctx context.Context, f service.SubscriptionCostFilter) (int64, error)
}

type DBPinger interface {
	Ping(ctx context.Context) error
}

type SubscriptionHandler struct {
	subSvc SubscriptionService
	pinger DBPinger
}

func NewSubscriptionHandler(service SubscriptionService, pinger DBPinger) *SubscriptionHandler {
	return &SubscriptionHandler{subSvc: service, pinger: pinger}
}

// healthCheck godoc
//
//	@Summary		Проверка работоспособности
//	@Description	Проверяет доступность сервиса и БД (ping). Возвращает 200, если БД отвечает, иначе 503.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	map[string]string	"Сервис и БД доступны"
//	@Failure		503	{object}	responseError		"БД недоступна"
//	@Router			/healthz [get]
func (h *SubscriptionHandler) healthCheck(w http.ResponseWriter, r *http.Request) {
	baseCtx := r.Context()
	ctx, cancel := context.WithTimeout(baseCtx, 5*time.Second)
	defer cancel()

	if err := h.pinger.Ping(ctx); err != nil {
		zerolog.Ctx(baseCtx).Error().Err(err).Msg("health check: db ping failed")
		writeError(baseCtx, w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(baseCtx, w, http.StatusOK, map[string]string{"status": "ok"})
}

func decodeJSON(body io.ReadCloser, dst any) error {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}
