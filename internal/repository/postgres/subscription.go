package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"subscribe-service/internal/config"
	"subscribe-service/internal/model"
	"subscribe-service/internal/pagination"
	"subscribe-service/internal/service"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewPool(ctx context.Context, dbCfg config.DBConfig) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dbCfg.DSN())
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = dbCfg.MaxConns
	cfg.MinConns = dbCfg.MinConns
	cfg.MaxConnLifetime = dbCfg.MaxConnLifetime
	cfg.MaxConnIdleTime = dbCfg.MaxConnIdleTime
	cfg.HealthCheckPeriod = dbCfg.HealthCheckPeriod
	return pgxpool.NewWithConfig(ctx, cfg)
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Create(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	const query = `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	err := r.pool.QueryRow(ctx, query, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate).Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		return model.Subscription{}, err
	}
	return s, nil
}

func (r *Repo) GetByID(ctx context.Context, subID uuid.UUID) (model.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at
		FROM subscriptions
		WHERE id = $1
	`
	s, err := scanSubscriptionRow(r.pool.QueryRow(ctx, query, subID.String()))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Subscription{}, service.ErrSubscriptionNotFound
	}
	if err != nil {
		return model.Subscription{}, fmt.Errorf("failed to get subscription by id: %w", err)
	}
	return s, nil
}
func (r *Repo) Update(ctx context.Context, s model.Subscription) (model.Subscription, error) {
	const query = `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
		WHERE id = $6
		RETURNING created_at
	`
	err := r.pool.QueryRow(ctx, query, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate, s.ID).Scan(&s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Subscription{}, service.ErrSubscriptionNotFound
	}
	if err != nil {
		return model.Subscription{}, fmt.Errorf("failed to update subscription: %w", err)
	}
	return s, nil
}
func (r *Repo) Delete(ctx context.Context, subID uuid.UUID) error {
	const query = `
		DELETE FROM subscriptions
		WHERE id = $1
	`
	cmdTag, err := r.pool.Exec(ctx, query, subID.String())
	if err != nil {
		return fmt.Errorf("failed to delete subscription: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return service.ErrSubscriptionNotFound
	}
	return nil
}
func (r *Repo) List(ctx context.Context, filter service.ListSubscriptionFilter) (pagination.Page[model.Subscription], error) {
	conditions := []string{}
	args := []any{}

	if filter.UserID != nil { // билдер ради этого ублирования не доавлялся, всего 2 случая и очень много лишнего доп кода
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		conditions = append(conditions, fmt.Sprintf("service_name = $%d", len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// total считаем отдельным запросом
	// не вернёт total для пустой страницы (offset за пределами выборки — нет строк, нет и оконного значения)
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM subscriptions %s", where)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return pagination.Page[model.Subscription]{}, fmt.Errorf("failed to count subscriptions: %w", err)
	}

	query := fmt.Sprintf(
		`SELECT %s
			FROM subscriptions %s
			ORDER BY created_at DESC
			LIMIT $%d OFFSET $%d`,
		subscriptionColumns, where, len(args)+1, len(args)+2,
	)

	queryArgs := append(args, filter.Limit, filter.Offset)
	rows, err := r.pool.Query(ctx, query, queryArgs...)
	if err != nil {
		return pagination.Page[model.Subscription]{}, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	items := make([]model.Subscription, 0, filter.Limit)
	for rows.Next() {
		s, err := scanSubscriptionRow(rows)
		if err != nil {
			return pagination.Page[model.Subscription]{}, fmt.Errorf("failed to scan subscription row: %w", err)
		}
		items = append(items, s)
	}

	if err := rows.Err(); err != nil {
		return pagination.Page[model.Subscription]{}, fmt.Errorf("error iterating subscription rows: %w", err)
	}

	return pagination.Page[model.Subscription]{
		Total:  total,
		Items:  items,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}, nil
}

func (r *Repo) CalculateCost(ctx context.Context, filter service.SubscriptionCostFilter) (int64, error) {
	conditions := []string{}
	args := []any{}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.ServiceName != nil {
		args = append(args, *filter.ServiceName)
		conditions = append(conditions, fmt.Sprintf("service_name = $%d", len(args)))
	}

	args = append(args, filter.From)
	fromIdx := len(args)
	args = append(args, filter.To)
	toIdx := len(args)

	conditions = append(conditions,
		fmt.Sprintf("start_date <= $%d", toIdx),
		fmt.Sprintf("(end_date IS NULL OR end_date >= $%d)", fromIdx),
	)
	where := "WHERE " + strings.Join(conditions, " AND ")

	fromPH := fmt.Sprintf("$%d", fromIdx)
	toPH := fmt.Sprintf("$%d", toIdx)

	query := fmt.Sprintf(`
        SELECT COALESCE(SUM(price * GREATEST(months, 0)), 0)::bigint
		FROM (
			SELECT
				price,
				(EXTRACT(YEAR FROM window_end) * 12 + EXTRACT(MONTH FROM window_end))
			- (EXTRACT(YEAR FROM window_start) * 12 + EXTRACT(MONTH FROM window_start))
			+ 1 AS months
			FROM (
				SELECT
					price,
					GREATEST(start_date, %[1]s)               AS window_start,
					LEAST(COALESCE(end_date, %[2]s), %[2]s)  AS window_end
				FROM subscriptions
				%[3]s
			) clamped
		) computed
		`,
		fromPH, toPH, where,
	)

	var total int64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("calculate cost: %w", err)
	}
	return total, nil
}
