package service

import (
	"context"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	subscriptionRepo SubscriptionRepository
}

func NewSubscriptionService(subscriptionRepo SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{
		subscriptionRepo: subscriptionRepo,
	}
}

func (s *SubscriptionService) Create(ctx context.Context, subscription model.Subscription) (model.Subscription, error) {
	ve := getInvalidFields(subscription)
	if subscription.UserID == uuid.Nil {
		ve.Add("user_id", IsRequiredMsg)
	}
	if ve.HasErrors() {
		return model.Subscription{}, ve
	}

	return s.subscriptionRepo.Create(ctx, subscription)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id string) (model.Subscription, error) {
	if _, err := uuid.Parse(id); err != nil {
		return model.Subscription{}, (&ValidationError{}).Add("id", "must be a valid UUID")
	}
	return s.subscriptionRepo.GetByID(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, subscription model.Subscription) (model.Subscription, error) {
	ve := getInvalidFields(subscription)
	if subscription.ID == uuid.Nil {
		ve.Add("id", IsRequiredMsg)
	}
	if subscription.UserID == uuid.Nil {
		ve.Add("user_id", IsRequiredMsg)
	}
	if ve.HasErrors() {
		return model.Subscription{}, ve
	}

	return s.subscriptionRepo.Update(ctx, subscription)
}

func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return (&ValidationError{}).Add("id", "must be a valid UUID")
	}
	return s.subscriptionRepo.Delete(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, filter ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
	ve := &ValidationError{}
	if *filter.ServiceName == "" {
		ve.Add("service_name", IsRequiredMsg)
	}

	if filter.Limit < 1 {
		ve.Add("limit", "must be greater than 0")
	}
	if filter.Offset < 0 {
		ve.Add("offset", "cannot be negative")
	}

	if ve.HasErrors() {
		return pagination.Page[model.Subscription]{}, ve
	}

	return s.subscriptionRepo.List(ctx, filter)
}

func (s *SubscriptionService) CalculateCost(ctx context.Context, filter SubscriptionCostFilter) (int64, error) {
	ve := &ValidationError{}
	if filter.From.IsZero() {
		ve.Add("from", IsRequiredMsg)
	}
	if filter.To.IsZero() {
		ve.Add("to", IsRequiredMsg)
	}
	if !filter.From.IsZero() && !filter.To.IsZero() && filter.To.Before(filter.From) {
		ve.Add("to", "cannot be before from")
	}
	if ve.HasErrors() {
		return 0, ve
	}

	return s.subscriptionRepo.CalculateCost(ctx, filter)
}

func getInvalidFields(subscription model.Subscription) *ValidationError {
	ve := &ValidationError{}
	if subscription.ServiceName == "" {
		ve.Add("service_name", IsRequiredMsg)
	}
	if subscription.Price < 0 {
		ve.Add("price", "cannot be negative")
	}
	if subscription.StartDate.IsZero() {
		ve.Add("start_date", IsRequiredMsg)
	}
	if subscription.EndDate != nil && subscription.EndDate.Before(subscription.StartDate) {
		ve.Add("end_date", "cannot be before start_date")
	}
	return ve
}
