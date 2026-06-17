package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"
	"subscribe-service/internal/service"
)

type SubscriptionService interface {
	Create(ctx context.Context, s model.Subscription) (model.Subscription, error)
	GetByID(ctx context.Context, id string) (model.Subscription, error)
	Update(ctx context.Context, s model.Subscription) (model.Subscription, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, f service.ListSubscriptionFilter) (pagination.Page[model.Subscription], error)
	CalculateCost(ctx context.Context, f service.SubscriptionCostFilter) (int64, error)
}

type SubscriptionHandler struct {
	subSvc SubscriptionService
}

func NewSubscriptionHandler(service SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{subSvc: service}
}

func decodeJSON(body io.ReadCloser, dst any) error {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	return nil
}
