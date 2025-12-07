package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"subscription-service/internal/domain"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter domain.SubscriptionFilter) ([]*domain.Subscription, error)
	GetSummary(ctx context.Context, filter domain.SummaryRequest) (*domain.SummaryResponse, error)
}