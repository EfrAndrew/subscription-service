package domain

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ServiceName string     `json:"service_name" db:"service_name"`
	Price       int        `json:"price" db:"price"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	StartDate   time.Time  `json:"start_date" db:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type CreateSubscriptionRequest struct {
	ServiceName string  `json:"service_name" validate:"required,min=1,max=100"`
	Price       int     `json:"price" validate:"required,min=1"`
	UserID      string  `json:"user_id" validate:"required,uuid4"`
	StartDate   string  `json:"start_date" validate:"required"`
	EndDate     *string `json:"end_date,omitempty"`
}

type UpdateSubscriptionRequest struct {
	ServiceName *string `json:"service_name,omitempty" validate:"omitempty,min=1,max=100"`
	Price       *int    `json:"price,omitempty" validate:"omitempty,min=1"`
	EndDate     *string `json:"end_date,omitempty"`
}

type SubscriptionFilter struct {
	UserID      *string `json:"user_id,omitempty" form:"user_id"`
	ServiceName *string `json:"service_name,omitempty" form:"service_name"`
	StartDate   *string `json:"start_date,omitempty" form:"start_date"`
	EndDate     *string `json:"end_date,omitempty" form:"end_date"`
	Limit       *int    `json:"limit,omitempty" form:"limit"`
	Offset      *int    `json:"offset,omitempty" form:"offset"`
}

type SummaryRequest struct {
	UserID      *string `json:"user_id,omitempty" form:"user_id"`
	ServiceName *string `json:"service_name,omitempty" form:"service_name"`
	Month       *string `json:"month,omitempty" form:"month" validate:"omitempty"`
	Year        *int    `json:"year,omitempty" form:"year" validate:"omitempty,min=2000,max=2100"`
}

type SummaryResponse struct {
	TotalAmount int `json:"total_amount"`
	Count       int `json:"count"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}