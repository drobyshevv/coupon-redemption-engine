package domain

import (
	"time"
	"uuid"
)

type Campaign struct {
	ID              uuid.UUID `json:"id"`
	Code            string    `json:"code"`
	DiscountPercent int16     `json:"discount_percent"`
	MaxRedemptions  int       `json:"max_redemptions"`
	RedeemedCount   int       `json:"redeemed_count"`
	UserLimit       int       `json:"user_limit"`
	CreatedAt       time.Time `json:"created_at"`
}

type CampaignCreateInput struct {
	Code            string `json:"code" validate:"required,min=4,max=15"`
	DiscountPercent int16  `json:"discount_percent" validate:"required,gt=0,lt=100"`
	MaxRedemptions  int    `json:"max_redemptions" validate:"required,gt=0"`
	UserLimit       int    `json:"user_limit" validate:"required,gt=0"`
}
