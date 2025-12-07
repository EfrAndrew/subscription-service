package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"subscription-service/internal/domain"
	"subscription-service/pkg/database"
)

type subscriptionRepo struct {
	db *database.Postgres
}

func NewSubscriptionRepository(db *database.Postgres) *subscriptionRepo {
	return &subscriptionRepo{db: db}
}

func (r *subscriptionRepo) Create(ctx context.Context, sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Pool.Exec(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.CreatedAt,
		sub.UpdatedAt,
	)

	if err != nil {
		zap.L().Error("Failed to create subscription",
			zap.Error(err),
			zap.String("user_id", sub.UserID.String()),
			zap.String("service", sub.ServiceName),
		)
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	zap.L().Info("Subscription created",
		zap.String("id", sub.ID.String()),
		zap.String("user_id", sub.UserID.String()),
		zap.String("service", sub.ServiceName),
	)

	return nil
}

func (r *subscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	var sub domain.Subscription
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("subscription not found: %w", err)
		}
		zap.L().Error("Failed to get subscription by ID",
			zap.Error(err),
			zap.String("id", id.String()),
		)
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &sub, nil
}

func (r *subscriptionRepo) Update(ctx context.Context, sub *domain.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, end_date = $3, updated_at = $4
		WHERE id = $5
	`

	result, err := r.db.Pool.Exec(ctx, query,
		sub.ServiceName,
		sub.Price,
		sub.EndDate,
		sub.UpdatedAt,
		sub.ID,
	)

	if err != nil {
		zap.L().Error("Failed to update subscription",
			zap.Error(err),
			zap.String("id", sub.ID.String()),
		)
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("subscription not found")
	}

	zap.L().Info("Subscription updated",
		zap.String("id", sub.ID.String()),
		zap.String("service", sub.ServiceName),
	)

	return nil
}

func (r *subscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		zap.L().Error("Failed to delete subscription",
			zap.Error(err),
			zap.String("id", id.String()),
		)
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("subscription not found")
	}

	zap.L().Info("Subscription deleted",
		zap.String("id", id.String()),
	)

	return nil
}

func (r *subscriptionRepo) List(ctx context.Context, filter domain.SubscriptionFilter) ([]*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.UserID != nil {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		userID, err := uuid.Parse(*filter.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid user_id format: %w", err)
		}
		args = append(args, userID)
	}

	if filter.ServiceName != nil {
		argCount++
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argCount)
		args = append(args, "%"+*filter.ServiceName+"%")
	}

	if filter.StartDate != nil {
		argCount++
		query += fmt.Sprintf(" AND start_date >= $%d", argCount)
		startDate, err := parseDate(*filter.StartDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start_date format: %w", err)
		}
		args = append(args, startDate)
	}

	if filter.EndDate != nil {
		argCount++
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", argCount)
		endDate, err := parseDate(*filter.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date format: %w", err)
		}
		args = append(args, endDate)
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit != nil {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, *filter.Limit)
	} else {
		query += " LIMIT 100"
	}

	if filter.Offset != nil {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, *filter.Offset)
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		zap.L().Error("Failed to list subscriptions",
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []*domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, &sub)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	zap.L().Debug("List subscriptions",
		zap.Int("count", len(subscriptions)),
	)

	return subscriptions, nil
}

func (r *subscriptionRepo) GetSummary(ctx context.Context, filter domain.SummaryRequest) (*domain.SummaryResponse, error) {
	query := `
		SELECT COALESCE(SUM(price), 0) as total_amount, COUNT(*) as count
		FROM subscriptions
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.UserID != nil {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		userID, err := uuid.Parse(*filter.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid user_id format: %w", err)
		}
		args = append(args, userID)
	}

	if filter.ServiceName != nil {
		argCount++
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argCount)
		args = append(args, "%"+*filter.ServiceName+"%")
	}

	if filter.Month != nil && filter.Year != nil {
		argCount++
		query += fmt.Sprintf(`
			AND (
				(start_date <= make_date($%d, %s::int, 1) + interval '1 month' - interval '1 day')
				AND (end_date IS NULL OR end_date >= make_date($%d, %s::int, 1))
			)
		`, argCount, *filter.Month, argCount, *filter.Month)
		args = append(args, *filter.Year)
	} else if filter.Year != nil {
		argCount++
		query += fmt.Sprintf(`
			AND EXTRACT(YEAR FROM start_date) = $%d
			AND (end_date IS NULL OR EXTRACT(YEAR FROM end_date) >= $%d)
		`, argCount, argCount)
		args = append(args, *filter.Year)
	}

	var summary domain.SummaryResponse
	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&summary.TotalAmount, &summary.Count)
	if err != nil {
		zap.L().Error("Failed to get summary",
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	zap.L().Debug("Summary calculated",
		zap.Int("total_amount", summary.TotalAmount),
		zap.Int("count", summary.Count),
	)

	return &summary, nil
}

func parseDate(dateStr string) (time.Time, error) {
	layouts := []string{
		"2025-12-07",
		"07-12-2025",
		"12-2025",
		"2025-12",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid date format: %s, expected formats: YYYY-MM-DD, DD-MM-YYYY, MM-YYYY, YYYY-MM", dateStr)
}