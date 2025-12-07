package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"subscription-service/internal/domain"
	"subscription-service/internal/repository"
)

type SubscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, req domain.CreateSubscriptionRequest) (*domain.Subscription, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id format: %w", err)
	}

	startDate, err := parseDateString(req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date format: %w", err)
	}

	var endDate *time.Time
	if req.EndDate != nil {
		ed, err := parseDateString(*req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date format: %w", err)
		}
		endDate = &ed
	}

	// Валидация дат
	if endDate != nil && endDate.Before(startDate) {
		return nil, fmt.Errorf("end_date cannot be before start_date")
	}

	sub := &domain.Subscription{
		ID:          uuid.New(),
		ServiceName: strings.TrimSpace(req.ServiceName),
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	zap.L().Info("Subscription created via service",
		zap.String("id", sub.ID.String()),
		zap.String("user_id", sub.UserID.String()),
	)

	return sub, nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid subscription id format: %w", err)
	}

	sub, err := s.repo.GetByID(ctx, subscriptionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return sub, nil
}

func (s *SubscriptionService) Update(ctx context.Context, id string, req domain.UpdateSubscriptionRequest) (*domain.Subscription, error) {
	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid subscription id format: %w", err)
	}

	sub, err := s.repo.GetByID(ctx, subscriptionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	// Обновляем поля, если они предоставлены
	if req.ServiceName != nil {
		sub.ServiceName = strings.TrimSpace(*req.ServiceName)
	}
	if req.Price != nil {
		sub.Price = *req.Price
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			sub.EndDate = nil
		} else {
			ed, err := parseDateString(*req.EndDate)
			if err != nil {
				return nil, fmt.Errorf("invalid end_date format: %w", err)
			}
			sub.EndDate = &ed
		}
	}

	sub.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, sub); err != nil {
		return nil, fmt.Errorf("failed to update subscription: %w", err)
	}

	zap.L().Info("Subscription updated via service",
		zap.String("id", sub.ID.String()),
	)

	return sub, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	subscriptionID, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid subscription id format: %w", err)
	}

	if err := s.repo.Delete(ctx, subscriptionID); err != nil {
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	zap.L().Info("Subscription deleted via service",
		zap.String("id", id),
	)

	return nil
}

func (s *SubscriptionService) List(ctx context.Context, filter domain.SubscriptionFilter) ([]*domain.Subscription, error) {
	subscriptions, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (s *SubscriptionService) GetSummary(ctx context.Context, filter domain.SummaryRequest) (*domain.SummaryResponse, error) {
	summary, err := s.repo.GetSummary(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	return summary, nil
}

func parseDateString(dateStr string) (time.Time, error) {
	// Пытаемся распарсить разные форматы дат
	layouts := []string{
		"2025-12-07",
		"07-12-2025",
		"12-2025",
		"2025-12",
		"07.12.2025",
		"2025.12.07",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			// Если указан только месяц и год, устанавливаем первый день месяца
			if layout == "12-2025" || layout == "2025-12" {
				return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
			}
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid date format: %s", dateStr)
}