package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"

	"github.com/google/uuid"
)

var _ SubscriptionRepository = (*mockRepo)(nil)

type mockRepo struct {
	createFn        func(ctx context.Context, s model.Subscription) (model.Subscription, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (model.Subscription, error)
	updateFn        func(ctx context.Context, s model.Subscription) (model.Subscription, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	listFn          func(ctx context.Context, f ListSubscriptionFilter) (pagination.Page[model.Subscription], error)
	calculateCostFn func(ctx context.Context, f SubscriptionCostFilter) (int64, error)
}

func (m *mockRepo) Create(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	return m.createFn(ctx, s)
}
func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Subscription, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockRepo) Update(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	return m.updateFn(ctx, s)
}
func (m *mockRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockRepo) List(ctx context.Context, f ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
	return m.listFn(ctx, f)
}
func (m *mockRepo) CalculateCost(ctx context.Context, f SubscriptionCostFilter) (int64, error) {
	return m.calculateCostFn(ctx, f)
}

func failRepo(t *testing.T) *mockRepo {
	t.Helper()
	return &mockRepo{
		createFn: func(context.Context, model.Subscription) (model.Subscription, error) {
			t.Fatal("repo.Create must not be called")
			return model.Subscription{}, nil
		},
		getByIDFn: func(context.Context, uuid.UUID) (model.Subscription, error) {
			t.Fatal("repo.GetByID must not be called")
			return model.Subscription{}, nil
		},
		updateFn: func(context.Context, model.Subscription) (model.Subscription, error) {
			t.Fatal("repo.Update must not be called")
			return model.Subscription{}, nil
		},
		deleteFn: func(context.Context, uuid.UUID) error {
			t.Fatal("repo.Delete must not be called")
			return nil
		},
		listFn: func(context.Context, ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
			t.Fatal("repo.List must not be called")
			return pagination.Page[model.Subscription]{}, nil
		},
		calculateCostFn: func(context.Context, SubscriptionCostFilter) (int64, error) {
			t.Fatal("repo.CalculateCost must not be called")
			return 0, nil
		},
	}
}

func validSub() model.Subscription {
	return model.Subscription{
		ServiceName: "Yandex Plus",
		Price:       399,
		UserID:      uuid.New(),
		StartDate:   time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

func assertValidation(t *testing.T, err error, fields ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected ValidationError, got nil")
	}
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation wrap, got %v", err)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
	got := map[string]bool{}
	for _, fe := range ve.FieldErrors {
		got[fe.Field] = true
	}
	if len(got) != len(fields) {
		t.Fatalf("fields with errors: got %v, want %v", ve.FieldErrors, fields)
	}
	for _, f := range fields {
		if !got[f] {
			t.Fatalf("expected error for field %q, got %v", f, ve.FieldErrors)
		}
	}
}

func TestCreate(t *testing.T) {
	t.Run("valid subscription is passed to the repository", func(t *testing.T) {
		in := validSub()
		want := in
		want.ID = uuid.New()

		var got model.Subscription
		repo := &mockRepo{
			createFn: func(_ context.Context, s model.Subscription) (model.Subscription, error) {
				got = s
				return want, nil
			},
		}
		svc := NewSubscriptionService(repo)

		res, err := svc.Create(context.Background(), in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != in {
			t.Fatalf("passed %+v to repository, expected %+v", got, in)
		}
		if res != want {
			t.Fatalf("returned %+v, expected %+v", res, want)
		}
	})

	t.Run("empty user_id - validation error, repository not called", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := validSub()
		s.UserID = uuid.Nil

		_, err := svc.Create(context.Background(), s)
		assertValidation(t, err, "user_id")
	})

	t.Run("end_date before start_date", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := validSub()
		end := s.StartDate.AddDate(0, 0, -1)
		s.EndDate = &end

		_, err := svc.Create(context.Background(), s)
		assertValidation(t, err, "end_date")
	})
}

func TestGetByID(t *testing.T) {

	id := uuid.New()
	want := validSub()
	want.ID = id

	var gotID uuid.UUID
	repo := &mockRepo{
		getByIDFn: func(_ context.Context, id uuid.UUID) (model.Subscription, error) {
			gotID = id
			return want, nil
		},
	}
	svc := NewSubscriptionService(repo)

	res, err := svc.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != id {
		t.Fatalf("passed id %q to repository, expected %q", gotID, id)
	}
	if res != want {
		t.Fatalf("returned %+v, expected %+v", res, want)
	}

}

func TestUpdate(t *testing.T) {
	t.Run("valid subscription is passed", func(t *testing.T) {
		in := validSub()
		in.ID = uuid.New()

		var got model.Subscription
		repo := &mockRepo{
			updateFn: func(_ context.Context, s model.Subscription) (model.Subscription, error) {
				got = s
				return s, nil
			},
		}
		svc := NewSubscriptionService(repo)

		res, err := svc.Update(context.Background(), in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != in || res != in {
			t.Fatalf("update passed/returned wrong value: got=%+v res=%+v want=%+v", got, res, in)
		}
	})

	t.Run("empty id - validation error, repository not called", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := validSub()
		_, err := svc.Update(context.Background(), s)
		assertValidation(t, err, "id")
	})

	t.Run("invalid fields + empty id", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := model.Subscription{} // everything empty

		_, err := svc.Update(context.Background(), s)
		assertValidation(t, err, "service_name", "start_date", "id", "user_id")
	})
}

func TestDelete(t *testing.T) {
	id := uuid.New()
	var gotID uuid.UUID
	repo := &mockRepo{
		deleteFn: func(_ context.Context, id uuid.UUID) error {
			gotID = id
			return nil
		},
	}
	svc := NewSubscriptionService(repo)

	if err := svc.Delete(context.Background(), id); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != id {
		t.Fatalf("passed id %q to repository, expected %q", gotID, id)
	}

}

func TestList(t *testing.T) {
	userID := uuid.New()
	filter := ListSubscriptionFilter{UserID: &userID, Limit: 10, Offset: 20}
	want := pagination.Page[model.Subscription]{
		Items:  []model.Subscription{validSub()},
		Total:  1,
		Limit:  10,
		Offset: 20,
	}

	var got ListSubscriptionFilter
	repo := &mockRepo{
		listFn: func(_ context.Context, f ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
			got = f
			return want, nil
		},
	}
	svc := NewSubscriptionService(repo)

	res, err := svc.List(context.Background(), filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != filter {
		t.Fatalf("passed filter %+v to repository, expected %+v", got, filter)
	}
	if res.Total != want.Total || res.Limit != want.Limit || res.Offset != want.Offset || len(res.Items) != 1 {
		t.Fatalf("returned %+v, expected %+v", res, want)
	}
}

func TestCalculateCost(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("valid filter is passed, sum is returned", func(t *testing.T) {
		filter := SubscriptionCostFilter{From: from, To: to}

		var got SubscriptionCostFilter
		repo := &mockRepo{
			calculateCostFn: func(_ context.Context, f SubscriptionCostFilter) (int64, error) {
				got = f
				return 4788, nil
			},
		}
		svc := NewSubscriptionService(repo)

		res, err := svc.CalculateCost(context.Background(), filter)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != filter {
			t.Fatalf("passed filter %+v to repository, expected %+v", got, filter)
		}
		if res != 4788 {
			t.Fatalf("returned %d, expected 4788", res)
		}
	})

	t.Run("from is missing", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{To: to})
		assertValidation(t, err, "from")
	})

	t.Run("to before from", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{From: to, To: from})
		assertValidation(t, err, "to")
	})
}
