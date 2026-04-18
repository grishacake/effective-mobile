package repository

import (
	"context"
	"fmt"
	"strings"

	"subscriptions-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.pool.Exec(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	)

	if err != nil {
		return fmt.Errorf("create subscription: %w", err)
	}

	return nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`

	var sub domain.Subscription
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &sub, nil
}

func (r *SubscriptionRepository) List(ctx context.Context, userID *uuid.UUID, serviceName *string, limit, offset int) ([]domain.Subscription, error) {
	var args []any
	var where []string

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
	`

	if userID != nil {
		args = append(args, *userID)
		where = append(where, fmt.Sprintf("user_id = $%d", len(args)))
	}

	if serviceName != nil && strings.TrimSpace(*serviceName) != "" {
		args = append(args, *serviceName)
		where = append(where, fmt.Sprintf("LOWER(service_name) = LOWER($%d)", len(args)))
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	args = append(args, limit, offset)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var result []domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}

		result = append(result, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", err)
	}

	return result, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *domain.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $2,
		    price = $3,
		    user_id = $4,
		    start_date = $5,
		    end_date = $6,
		    updated_at = NOW()
		WHERE id = $1
	`

	tag, err := r.pool.Exec(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	)
	if err != nil {
		return fmt.Errorf("update subscription: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SubscriptionRepository) CalculateTotal(ctx context.Context, req domain.TotalRequest) (int, error) {
	query := `
		SELECT COALESCE(SUM(s.price), 0)::int
		FROM subscriptions s
		JOIN generate_series(
			date_trunc('month', $1::date),
			date_trunc('month', $2::date),
			interval '1 month'
		) AS month_start
		ON month_start BETWEEN date_trunc('month', s.start_date)
		                  AND date_trunc('month', COALESCE(s.end_date, $2::date))
		WHERE ($3::uuid IS NULL OR s.user_id = $3)
		  AND ($4::text IS NULL OR LOWER(s.service_name) = LOWER($4))
	`

	var userID *uuid.UUID
	if req.UserID != nil {
		userID = req.UserID
	}

	var serviceName *string
	if req.ServiceName != nil && strings.TrimSpace(*req.ServiceName) != "" {
		serviceName = req.ServiceName
	}

	var total int
	err := r.pool.QueryRow(ctx, query, req.From, req.To, userID, serviceName).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("calculate total: %w", err)
	}

	return total, nil
}
