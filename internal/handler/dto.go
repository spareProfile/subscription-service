package handler

import (
	"strconv"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"
	"subscribe-service/internal/service"
	"time"

	"github.com/google/uuid"
)

/* dto is present here and not in separate folder, cause its only used in handler */

const (
	dateFormat         = "01-2006"
	dateFormatMessage  = "invalid date format, expected MM-YYYY"
	invalidUUIDMessage = "invalid uuid"
	maxPageSize        = 100
	defaultPageSize    = 20
)

type createSubscriptionRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"` // cause can be nil
}

// общий ответ для создания, обновления, листинга, получения по ID подписки
type subscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
	CreatedAt   string  `json:"created_at"`
}

type updateSubscriptionRequest struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"` // cause can be nil
}

type listSubscriptionQuery struct {
	UserID      string
	ServiceName string
	Page        string
	PageSize    string
}

type listSubscriptionResponse struct {
	Subscriptions []subscriptionResponse `json:"subscriptions"`
	TotalCount    int                    `json:"total_count"`
	TotalPages    int                    `json:"total_pages"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
}

type calculateCostQuery struct {
	UserID      string
	ServiceName string
	From        string
	To          string
}

type calculateCostResponse struct {
	Cost        int64  `json:"cost"`
	UserID      string `json:"user_id,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	From        string `json:"from,omitempty"`
	To          string `json:"to,omitempty"`
}

type responseError struct {
	Message string               `json:"message"`
	Fields  []service.FieldError `json:"fields,omitempty"` // только для ввалидационных ошибок
}

func createRequestToModel(r createSubscriptionRequest) (model.Subscription, error) {
	ve := &service.ValidationError{}
	userID := parseUserID(r.UserID, ve)
	start, _ := parseMonth("start_date", r.StartDate, ve)

	var end *time.Time
	if r.EndDate != nil && *r.EndDate != "" {
		if t, ok := parseMonth("end_date", *r.EndDate, ve); ok {
			end = &t
		}
	}
	if ve.HasErrors() {
		return model.Subscription{}, ve
	}
	return model.Subscription{
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      *userID,
		StartDate:   start,
		EndDate:     end,
	}, nil
}

func responseFromModel(subscription model.Subscription) subscriptionResponse {
	var endDate *string
	if subscription.EndDate != nil {
		end := subscription.EndDate.Format(dateFormat)
		endDate = &end
	}
	return subscriptionResponse{
		ID:          subscription.ID.String(),
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		UserID:      subscription.UserID.String(),
		StartDate:   subscription.StartDate.Format(dateFormat),
		EndDate:     endDate,
		CreatedAt:   subscription.CreatedAt.Format(time.RFC3339),
	}
}

func updateRequestToModel(id string, r updateSubscriptionRequest) (model.Subscription, error) {
	ve := &service.ValidationError{}

	start, _ := parseMonth("start_date", r.StartDate, ve)
	userID := parseUserID(r.UserID, ve)

	uid, err := uuid.Parse(id)
	if err != nil {
		ve.Add("id", invalidUUIDMessage)
	}

	var end *time.Time
	if r.EndDate != nil && *r.EndDate != "" {
		if t, ok := parseMonth("end_date", *r.EndDate, ve); ok {
			end = &t
		}
	}

	if ve.HasErrors() {
		return model.Subscription{}, ve
	}
	return model.Subscription{
		ID:          uid,
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      *userID,
		StartDate:   start,
		EndDate:     end,
	}, nil
}

func listFilterFromQuery(r listSubscriptionQuery) (service.ListSubscriptionFilter, error) {
	ve := &service.ValidationError{}

	var userID *uuid.UUID
	if r.UserID != "" {
		userID = parseUserID(r.UserID, ve)
	}

	page := parseIntOrDefault("page", r.Page, 1, ve)
	size := parseIntOrDefault("page_size", r.PageSize, defaultPageSize, ve)

	if ve.HasErrors() {
		return service.ListSubscriptionFilter{}, ve
	}

	page = max(page, 1)
	if size < 1 {
		size = defaultPageSize
	} else if size > maxPageSize {
		size = maxPageSize
	}

	var serviceName *string
	if r.ServiceName != "" {
		serviceName = &r.ServiceName
	}

	return service.ListSubscriptionFilter{
		UserID:      userID,
		ServiceName: serviceName,
		Limit:       size,
		Offset:      (page - 1) * size,
	}, nil

}

func responseFromPage(page pagination.Page[model.Subscription]) listSubscriptionResponse {

	subscriptions := make([]subscriptionResponse, len(page.Items))
	for i, s := range page.Items {
		subscriptions[i] = responseFromModel(s)
	}

	pageNumber, totalPages := 1, 0
	if page.Limit > 0 {
		pageNumber = page.Offset/page.Limit + 1
		totalPages = (page.Total + page.Limit - 1) / page.Limit
	}

	return listSubscriptionResponse{
		Subscriptions: subscriptions,
		TotalCount:    page.Total,
		Page:          pageNumber,
		PageSize:      page.Limit,
		TotalPages:    totalPages,
	}

}

func costFilterFromQuery(r calculateCostQuery) (service.SubscriptionCostFilter, error) {
	ve := &service.ValidationError{}

	var userID *uuid.UUID
	if r.UserID != "" {
		userID = parseUserID(r.UserID, ve)
	}
	from, _ := parseMonth("from", r.From, ve)
	to, _ := parseMonth("to", r.To, ve)

	if ve.HasErrors() {
		return service.SubscriptionCostFilter{}, ve
	}

	var serviceName *string
	if r.ServiceName != "" {
		serviceName = &r.ServiceName
	}

	return service.SubscriptionCostFilter{
		UserID:      userID,
		ServiceName: serviceName,
		From:        from,
		To:          to,
	}, nil
}

func parseMonth(field, dateStr string, ve *service.ValidationError) (time.Time, bool) {
	t, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		ve.Add(field, dateFormatMessage)
		return time.Time{}, false
	}
	return t, true
}

func parseUserID(userIDStr string, ve *service.ValidationError) *uuid.UUID {
	id, err := uuid.Parse(userIDStr)
	if err != nil {
		ve.Add("user_id", invalidUUIDMessage)
		return nil
	}
	return &id
}

func parseIntOrDefault(field, value string, def int, ve *service.ValidationError) int {
	if value == "" {
		return def
	}

	valueInt, err := strconv.Atoi(value)
	if err != nil {
		ve.Add(field, "must be an integer")
		return def
	}
	return valueInt

}
