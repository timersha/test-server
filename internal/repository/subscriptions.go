package repository

import (
	"context"
	"errors"
	"fmt"
	m "stackbridge/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRecordNotFound = errors.New("record not found")
)

type SubscriptionsRepository struct {
	p *pgxpool.Pool
}

func NewSubscriptionsRepository(p *pgxpool.Pool) *SubscriptionsRepository {
	return &SubscriptionsRepository{p: p}
}

func (r *SubscriptionsRepository) GetSubscriptions(
	ctx context.Context, limit, offset int,
) ([]m.Subscription, error) {
	query := `
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `
	rows, err := r.p.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query rows: %w", err)
	}
	defer rows.Close()

	datas := make([]m.Subscription, 0, limit)
	for rows.Next() {
		var data m.Subscription
		err := rows.Scan(
			&data.ID, &data.ServiceName, &data.Price, &data.UserID, &data.StartDate, &data.EndDate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		datas = append(datas, data)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed rows.Err() query failed: %w", err)
	}
	return datas, nil
}

func (r *SubscriptionsRepository) GetSubscription(
	ctx context.Context, id int64,
) (*m.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`
	var data m.Subscription
	err := r.p.QueryRow(ctx, query, id).Scan(
		&data.ID, &data.ServiceName, &data.Price, &data.UserID, &data.StartDate, &data.EndDate,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, fmt.Errorf("failed to query rows: %w", err)
	}

	return &data, nil
}

func (r *SubscriptionsRepository) CreateSubscription(
	ctx context.Context, info *m.CreateSubscription,
) (*m.Subscription, error) {

	tx, err := r.p.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
        INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, service_name, price, user_id, start_date, end_date
    `
	var data m.Subscription
	err = tx.QueryRow(
		ctx, query, info.ServiceName, info.Price, info.UserID, info.StartDate, info.EndDate,
	).Scan(
		&data.ID, &data.ServiceName, &data.Price, &data.UserID, &data.StartDate, &data.EndDate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query rows: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &data, nil
}

func (r *SubscriptionsRepository) UpdateSubscription(
	ctx context.Context, info *m.Subscription,
) (*m.Subscription, error) {

	tx, err := r.p.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE subscriptions
		SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5
		WHERE id=$6
		RETURNING id, service_name, price, user_id, start_date, end_date
	`
	var data m.Subscription
	err = tx.QueryRow(
		ctx, query, info.ServiceName, info.Price, info.UserID, info.StartDate, info.EndDate, info.ID,
	).Scan(
		&data.ID, &data.ServiceName, &data.Price, &data.UserID, &data.StartDate, &data.EndDate,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, fmt.Errorf("failed query rows: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return &data, nil
}

func (r *SubscriptionsRepository) DeleteSubscription(ctx context.Context, id int64) error {
	tx, err := r.p.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := tx.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed execute query: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrRecordNotFound
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r *SubscriptionsRepository) GetSubscriptionsSum(
	ctx context.Context, data *m.SubscriptionsSum,
) (*m.SubscriptionsSummary, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date,
			COALESCE(SUM(price) OVER(), 0)::BIGINT AS total_sum,
			COUNT(*) OVER() AS total_count
		FROM subscriptions
		WHERE
			start_date >= $1
			AND end_date <= $2
			AND user_id = $3
			AND (service_name = $4 OR $4 = '')
	`

	rows, err := r.p.Query(ctx, query, data.StartDate, data.EndDate, data.UserId, data.ServiceName)
	if err != nil {
		return nil, fmt.Errorf("failed executing window function query: %w", err)
	}
	defer rows.Close()

	summary := &m.SubscriptionsSummary{
		Sum:           0,
		Subscriptions: make([]m.Subscription, 0),
	}

	var sum int64
	var rowsCount int64
	isFirstRow := true
	for rows.Next() {
		var s m.Subscription
		err := rows.Scan(
			&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &sum, &rowsCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan matching subscription row: %w", err)
		}
		if isFirstRow {
			summary.Subscriptions = make([]m.Subscription, 0, rowsCount)
			isFirstRow = false
		}
		summary.Subscriptions = append(summary.Subscriptions, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database cursor streaming failure: %w", err)
	}
	summary.Sum = sum
	return summary, nil
}
