//go:build integration

package postgres

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"subscribe-service/internal/model"
	"subscribe-service/internal/service"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgC, err := postgres.Run(ctx, "postgres:18-alpine",
		postgres.WithDatabase("test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		panic(err)
	}

	dsn, err := pgC.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}

	mig, err := migrate.New("file://"+migrationsDir(), dsn)
	if err != nil {
		panic(err)
	}
	if err := mig.Up(); err != nil {
		panic(err)
	}

	testPool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}

	code := m.Run()

	testPool.Close()
	_ = pgC.Terminate(ctx)
	os.Exit(code)
}

func migrationsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.ToSlash(filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations"))
}

func freshRepo(t *testing.T) *Repo {
	t.Helper()
	_, err := testPool.Exec(context.Background(), "TRUNCATE subscriptions")
	if err != nil {
		t.Fatalf("failed to truncate subscriptions table: %v", err)
	}
	return NewRepo(testPool)
}

func TestCalculateCost(t *testing.T) {
	repo := freshRepo(t)
	ctx := context.Background()

	_, err := repo.Create(ctx, model.Subscription{
		ServiceName: "Spotify", Price: 100, UserID: uuid.New(),
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("failed to create subscription: %v", err)
	}

	total, err := repo.CalculateCost(ctx, service.SubscriptionCostFilter{
		From: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("CalculateCost failed: %v", err)
	}
	if total != int64(300) {
		t.Fatalf("got total %d, want 300", total)
	}
}

func TestGetByID(t *testing.T) {
	repo := freshRepo(t)
	ctx := context.Background()

	subscription, err := repo.Create(ctx, model.Subscription{
		ServiceName: "Spotify", Price: 100, UserID: uuid.New(),
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("failed to create subscription: %v", err)
	}

	got, err := repo.GetByID(ctx, subscription.ID.String())
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if got.ID != subscription.ID ||
		got.ServiceName != subscription.ServiceName ||
		got.Price != subscription.Price ||
		got.UserID != subscription.UserID ||
		!got.StartDate.Equal(subscription.StartDate) {
		t.Fatalf("got %+v, want %+v", got, subscription)
	}
}
