package domain

import (
	"time"
	"uuid"
)

type Redemption struct {
	ID              uuid.UUID  `json:"id"`
	CampaignID      uuid.UUID  `json:"campaign_id"`
	UserID          uuid.UUID  `json:"user_id"`
	OrderID         uuid.UUID  `json:"order_id"`
	DiscountPercent int16      `json:"discount_percent"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	CancelledAt     *time.Time `json:"cancelled_at,omitempty"`
}

type CreateRedemptionInput struct {
	Code    string    `json:"code" validate:"required,min=4,max=15"`
	UserID  uuid.UUID `json:"user_id" validate:"required,uuid"`
	OrderID uuid.UUID `json:"order_id" validate:"required,uuid"`
}

type CancelRedemptionOutput struct {
	ID          uuid.UUID  `json:"id"`
	Status      string     `json:"status"`
	CancelledAt *time.Time `json:"cancelled_at"`
}
