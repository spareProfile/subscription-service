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
	getByIDFn       func(ctx context.Context, id string) (model.Subscription, error)
	updateFn        func(ctx context.Context, s model.Subscription) (model.Subscription, error)
	deleteFn        func(ctx context.Context, id string) error
	listFn          func(ctx context.Context, f ListSubscriptionFilter) (pagination.Page[model.Subscription], error)
	calculateCostFn func(ctx context.Context, f SubscriptionCostFilter) (int64, error)
}

func (m *mockRepo) Create(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	return m.createFn(ctx, s)
}
func (m *mockRepo) GetByID(ctx context.Context, id string) (model.Subscription, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockRepo) Update(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	return m.updateFn(ctx, s)
}
func (m *mockRepo) Delete(ctx context.Context, id string) error {
	return m.deleteFn(ctx, id)
}
func (m *mockRepo) List(ctx context.Context, f ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
	return m.listFn(ctx, f)
}
func (m *mockRepo) CalculateCost(ctx context.Context, f SubscriptionCostFilter) (int64, error) {
	return m.calculateCostFn(ctx, f)
}

// failRepo возвращает мок, у которого любой вызов проваливает тест: удобно
// подставлять, когда сервис не должен трогать репозиторий вовсе.
func failRepo(t *testing.T) *mockRepo {
	t.Helper()
	return &mockRepo{
		createFn: func(context.Context, model.Subscription) (model.Subscription, error) {
			t.Fatal("repo.Create не должен вызываться")
			return model.Subscription{}, nil
		},
		getByIDFn: func(context.Context, string) (model.Subscription, error) {
			t.Fatal("repo.GetByID не должен вызываться")
			return model.Subscription{}, nil
		},
		updateFn: func(context.Context, model.Subscription) (model.Subscription, error) {
			t.Fatal("repo.Update не должен вызываться")
			return model.Subscription{}, nil
		},
		deleteFn: func(context.Context, string) error {
			t.Fatal("repo.Delete не должен вызываться")
			return nil
		},
		listFn: func(context.Context, ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
			t.Fatal("repo.List не должен вызываться")
			return pagination.Page[model.Subscription]{}, nil
		},
		calculateCostFn: func(context.Context, SubscriptionCostFilter) (int64, error) {
			t.Fatal("repo.CalculateCost не должен вызываться")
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

// assertValidation проверяет, что err — это *ValidationError, содержащий
// ошибки именно по перечисленным полям (по составу, без учёта порядка).
func assertValidation(t *testing.T, err error, fields ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("ожидали ValidationError, получили nil")
	}
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("ожидали обёртку ErrValidation, получили %v", err)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("ожидали *ValidationError, получили %T: %v", err, err)
	}
	got := map[string]bool{}
	for _, fe := range ve.FieldErrors {
		got[fe.Field] = true
	}
	if len(got) != len(fields) {
		t.Fatalf("поля с ошибками: got %v, want %v", ve.FieldErrors, fields)
	}
	for _, f := range fields {
		if !got[f] {
			t.Fatalf("ожидали ошибку по полю %q, получили %v", f, ve.FieldErrors)
		}
	}
}

// --- Create ---

func TestCreate(t *testing.T) {
	t.Run("валидная подписка пробрасывается в репозиторий", func(t *testing.T) {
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
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if got != in {
			t.Fatalf("в репозиторий передали %+v, ожидали %+v", got, in)
		}
		if res != want {
			t.Fatalf("вернули %+v, ожидали %+v", res, want)
		}
	})

	t.Run("ошибка репозитория пробрасывается", func(t *testing.T) {
		repoErr := errors.New("db down")
		repo := &mockRepo{
			createFn: func(context.Context, model.Subscription) (model.Subscription, error) {
				return model.Subscription{}, repoErr
			},
		}
		svc := NewSubscriptionService(repo)

		_, err := svc.Create(context.Background(), validSub())
		if !errors.Is(err, repoErr) {
			t.Fatalf("ожидали %v, получили %v", repoErr, err)
		}
	})

	t.Run("пустой user_id — ошибка валидации, репозиторий не вызывается", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := validSub()
		s.UserID = uuid.Nil

		_, err := svc.Create(context.Background(), s)
		assertValidation(t, err, "user_id")
	})

	t.Run("все поля невалидны", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := model.Subscription{
			ServiceName: "",
			Price:       -1,
			UserID:      uuid.Nil,
			StartDate:   time.Time{},
		}

		_, err := svc.Create(context.Background(), s)
		assertValidation(t, err, "service_name", "price", "start_date", "user_id")
	})

	t.Run("end_date раньше start_date", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := validSub()
		end := s.StartDate.AddDate(0, 0, -1)
		s.EndDate = &end

		_, err := svc.Create(context.Background(), s)
		assertValidation(t, err, "end_date")
	})
}

// --- GetByID ---

func TestGetByID(t *testing.T) {
	t.Run("валидный uuid пробрасывается", func(t *testing.T) {
		id := uuid.New().String()
		want := validSub()
		want.ID = uuid.MustParse(id)

		var gotID string
		repo := &mockRepo{
			getByIDFn: func(_ context.Context, id string) (model.Subscription, error) {
				gotID = id
				return want, nil
			},
		}
		svc := NewSubscriptionService(repo)

		res, err := svc.GetByID(context.Background(), id)
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if gotID != id {
			t.Fatalf("в репозиторий передали id %q, ожидали %q", gotID, id)
		}
		if res != want {
			t.Fatalf("вернули %+v, ожидали %+v", res, want)
		}
	})

	t.Run("невалидный uuid — ошибка валидации, репозиторий не вызывается", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.GetByID(context.Background(), "not-a-uuid")
		assertValidation(t, err, "id")
	})

	t.Run("ошибка репозитория пробрасывается", func(t *testing.T) {
		repo := &mockRepo{
			getByIDFn: func(context.Context, string) (model.Subscription, error) {
				return model.Subscription{}, ErrSubscriptionNotFound
			},
		}
		svc := NewSubscriptionService(repo)

		_, err := svc.GetByID(context.Background(), uuid.New().String())
		if !errors.Is(err, ErrSubscriptionNotFound) {
			t.Fatalf("ожидали ErrSubscriptionNotFound, получили %v", err)
		}
	})
}

// --- Update ---

func TestUpdate(t *testing.T) {
	t.Run("валидная подписка пробрасывается", func(t *testing.T) {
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
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if got != in || res != in {
			t.Fatalf("update передал/вернул не то: got=%+v res=%+v want=%+v", got, res, in)
		}
	})

	t.Run("пустой id — ошибка валидации, репозиторий не вызывается", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := validSub() // ID == uuid.Nil

		_, err := svc.Update(context.Background(), s)
		assertValidation(t, err, "id")
	})

	t.Run("невалидные поля + пустой id", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))
		s := model.Subscription{} // всё пусто

		_, err := svc.Update(context.Background(), s)
		assertValidation(t, err, "service_name", "start_date", "id", "user_id")
	})

	t.Run("ошибка репозитория пробрасывается", func(t *testing.T) {
		repoErr := errors.New("conflict")
		repo := &mockRepo{
			updateFn: func(context.Context, model.Subscription) (model.Subscription, error) {
				return model.Subscription{}, repoErr
			},
		}
		svc := NewSubscriptionService(repo)
		s := validSub()
		s.ID = uuid.New()

		_, err := svc.Update(context.Background(), s)
		if !errors.Is(err, repoErr) {
			t.Fatalf("ожидали %v, получили %v", repoErr, err)
		}
	})
}

// --- Delete ---

func TestDelete(t *testing.T) {
	t.Run("валидный uuid пробрасывается", func(t *testing.T) {
		id := uuid.New().String()
		var gotID string
		repo := &mockRepo{
			deleteFn: func(_ context.Context, id string) error {
				gotID = id
				return nil
			},
		}
		svc := NewSubscriptionService(repo)

		if err := svc.Delete(context.Background(), id); err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if gotID != id {
			t.Fatalf("в репозиторий передали id %q, ожидали %q", gotID, id)
		}
	})

	t.Run("невалидный uuid — ошибка валидации, репозиторий не вызывается", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		err := svc.Delete(context.Background(), "")
		assertValidation(t, err, "id")
	})

	t.Run("ошибка репозитория пробрасывается", func(t *testing.T) {
		repo := &mockRepo{
			deleteFn: func(context.Context, string) error {
				return ErrSubscriptionNotFound
			},
		}
		svc := NewSubscriptionService(repo)

		err := svc.Delete(context.Background(), uuid.New().String())
		if !errors.Is(err, ErrSubscriptionNotFound) {
			t.Fatalf("ожидали ErrSubscriptionNotFound, получили %v", err)
		}
	})
}

// --- List ---

func TestList(t *testing.T) {
	t.Run("фильтр пробрасывается, страница возвращается", func(t *testing.T) {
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
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if got != filter {
			t.Fatalf("в репозиторий передали фильтр %+v, ожидали %+v", got, filter)
		}
		if res.Total != want.Total || res.Limit != want.Limit || res.Offset != want.Offset || len(res.Items) != 1 {
			t.Fatalf("вернули %+v, ожидали %+v", res, want)
		}
	})

	t.Run("ошибка репозитория пробрасывается", func(t *testing.T) {
		repoErr := errors.New("db down")
		repo := &mockRepo{
			listFn: func(context.Context, ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
				return pagination.Page[model.Subscription]{}, repoErr
			},
		}
		svc := NewSubscriptionService(repo)

		_, err := svc.List(context.Background(), ListSubscriptionFilter{})
		if !errors.Is(err, repoErr) {
			t.Fatalf("ожидали %v, получили %v", repoErr, err)
		}
	})
}

// --- CalculateCost ---

func TestCalculateCost(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("валидный фильтр пробрасывается, сумма возвращается", func(t *testing.T) {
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
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if got != filter {
			t.Fatalf("в репозиторий передали фильтр %+v, ожидали %+v", got, filter)
		}
		if res != 4788 {
			t.Fatalf("вернули %d, ожидали 4788", res)
		}
	})

	t.Run("отсутствует from", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{To: to})
		assertValidation(t, err, "from")
	})

	t.Run("отсутствует to", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{From: from})
		assertValidation(t, err, "to")
	})

	t.Run("отсутствуют обе границы", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{})
		assertValidation(t, err, "from", "to")
	})

	t.Run("to раньше from", func(t *testing.T) {
		svc := NewSubscriptionService(failRepo(t))

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{From: to, To: from})
		assertValidation(t, err, "to")
	})

	t.Run("ошибка репозитория пробрасывается", func(t *testing.T) {
		repoErr := errors.New("db down")
		repo := &mockRepo{
			calculateCostFn: func(context.Context, SubscriptionCostFilter) (int64, error) {
				return 0, repoErr
			},
		}
		svc := NewSubscriptionService(repo)

		_, err := svc.CalculateCost(context.Background(), SubscriptionCostFilter{From: from, To: to})
		if !errors.Is(err, repoErr) {
			t.Fatalf("ожидали %v, получили %v", repoErr, err)
		}
	})
}
