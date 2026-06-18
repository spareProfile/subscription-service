package service

import (
	"context"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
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

	created, err := s.subscriptionRepo.Create(ctx, subscription)
	if err != nil {
		return model.Subscription{}, err
	}

	zerolog.Ctx(ctx).Info().
		Str("id", created.ID.String()).
		Str("user_id", subscription.UserID.String()).
		Str("service_name", subscription.ServiceName).
		Msg("creating subscription")

	return created, nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, subID uuid.UUID) (model.Subscription, error) {
	if subID == uuid.Nil {
		return model.Subscription{}, (&ValidationError{}).Add("id", "must be a valid UUID")
	}
	return s.subscriptionRepo.GetByID(ctx, subID)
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

	updated, err := s.subscriptionRepo.Update(ctx, subscription)
	if err != nil {
		return model.Subscription{}, err
	}

	zerolog.Ctx(ctx).Info().
		Str("id", subscription.ID.String()).
		Str("user_id", subscription.UserID.String()).
		Msg("updating subscription")

	return updated, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, subID uuid.UUID) error {
	if subID == uuid.Nil {
		return (&ValidationError{}).Add("id", "must be a valid UUID")
	}

	err := s.subscriptionRepo.Delete(ctx, subID)
	if err != nil {
		return err
	}

	zerolog.Ctx(ctx).Info().
		Str("id", subID.String()).
		Msg("deleting subscription")

	return nil
}

func (s *SubscriptionService) List(ctx context.Context, filter ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
	ve := &ValidationError{}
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
