package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"
	"subscribe-service/internal/service"

	"github.com/google/uuid"
)

var _ SubscriptionService = (*mockService)(nil)

type mockService struct {
	createFn        func(context.Context, model.Subscription) (model.Subscription, error)
	getByIDFn       func(context.Context, uuid.UUID) (model.Subscription, error)
	updateFn        func(context.Context, model.Subscription) (model.Subscription, error)
	deleteFn        func(context.Context, uuid.UUID) error
	listFn          func(context.Context, service.ListSubscriptionFilter) (pagination.Page[model.Subscription], error)
	calculateCostFn func(context.Context, service.SubscriptionCostFilter) (int64, error)
}

func (m *mockService) Create(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	return m.createFn(ctx, s)
}
func (m *mockService) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockService) Update(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	return m.updateFn(ctx, s)
}
func (m *mockService) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockService) List(ctx context.Context, f service.ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
	return m.listFn(ctx, f)
}
func (m *mockService) CalculateCost(ctx context.Context, f service.SubscriptionCostFilter) (int64, error) {
	return m.calculateCostFn(ctx, f)
}

func failService(t *testing.T) *mockService {
	t.Helper()
	return &mockService{
		createFn: func(context.Context, model.Subscription) (model.Subscription, error) {
			t.Fatal("service.Create must not be called")
			return model.Subscription{}, nil
		},
		getByIDFn: func(context.Context, uuid.UUID) (model.Subscription, error) {
			t.Fatal("service.GetByID must not be called")
			return model.Subscription{}, nil
		},
		updateFn: func(context.Context, model.Subscription) (model.Subscription, error) {
			t.Fatal("service.Update must not be called")
			return model.Subscription{}, nil
		},
		deleteFn: func(context.Context, uuid.UUID) error {
			t.Fatal("service.Delete must not be called")
			return nil
		},
		listFn: func(context.Context, service.ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
			t.Fatal("service.List must not be called")
			return pagination.Page[model.Subscription]{}, nil
		},
		calculateCostFn: func(context.Context, service.SubscriptionCostFilter) (int64, error) {
			t.Fatal("service.CalculateCost must not be called")
			return 0, nil
		},
	}
}

type stubPinger struct{ err error }

func (s stubPinger) Ping(context.Context) error { return s.err }

// do прогоняет запрос через полный роутер и возвращает ответ
func do(t *testing.T, svc SubscriptionService, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	NewRouter(NewSubscriptionHandler(svc, stubPinger{})).ServeHTTP(rec, req)
	return rec
}

func jsonRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

const validUserID = "550e8400-e29b-41d4-a716-446655440000"

func TestRouterCreate(t *testing.T) {
	validBody := `{"service_name":"Netflix","price":400,"user_id":"` + validUserID + `","start_date":"07-2025"}`

	tests := []struct {
		name         string
		req          *http.Request
		subService   *mockService
		wantStatus   int
		wantLocation bool
	}{
		{
			name: "201 created",
			req:  jsonRequest(http.MethodPost, "/subscriptions", validBody),
			subService: &mockService{createFn: func(_ context.Context, s model.Subscription) (model.Subscription, error) {
				s.ID = uuid.New()
				s.CreatedAt = time.Now()
				return s, nil
			}},
			wantStatus:   http.StatusCreated,
			wantLocation: true,
		},
		{
			name:       "415 on non-JSON content type",
			req:        httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader(validBody)), // без Content-Type
			subService: failService(t),
			wantStatus: http.StatusUnsupportedMediaType,
		},
		{
			name:       "400 on malformed body",
			req:        jsonRequest(http.MethodPost, "/subscriptions", `{"price": "not-an-int"}`),
			subService: failService(t),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "400 on unknown field",
			req:        jsonRequest(http.MethodPost, "/subscriptions", `{"service_name":"X","foo":"bar"}`),
			subService: failService(t),
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "500 on internal service error",
			req:  jsonRequest(http.MethodPost, "/subscriptions", validBody),
			subService: &mockService{createFn: func(context.Context, model.Subscription) (model.Subscription, error) {
				return model.Subscription{}, errors.New("db down")
			}},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, tt.subService, tt.req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Header().Get(requestIDHeader) == "" {
				t.Error("expected X-Request-ID header to be set by middleware")
			}
			if tt.wantLocation && rec.Header().Get("Location") == "" {
				t.Error("expected Location header on 201")
			}
		})
	}
}
