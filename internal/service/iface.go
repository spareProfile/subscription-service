package service

import (
	"context"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"
	"time"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, s model.Subscription) (model.Subscription, error)
	GetByID(ctx context.Context, subID uuid.UUID) (model.Subscription, error)
	Update(ctx context.Context, s model.Subscription) (model.Subscription, error)
	Delete(ctx context.Context, subID uuid.UUID) error
	List(ctx context.Context, filter ListSubscriptionFilter) (pagination.Page[model.Subscription], error)
	CalculateCost(ctx context.Context, filter SubscriptionCostFilter) (int64, error)
}

// filters
type ListSubscriptionFilter struct {
	UserID      *uuid.UUID // nil - do not filter
	ServiceName *string
	Limit       int
	Offset      int
}

type SubscriptionCostFilter struct {
	UserID      *uuid.UUID // nil - do not filter
	ServiceName *string
	From        time.Time
	To          time.Time
}
