package domain

import (
	"time"
	"uuid"
)

const (
	EventRedemptionCreated   = "redemption.created"
	EventRedemptionCancelled = "redemption.cancelled"
)

const (
	AggregateTypeRedemption = "redemption"
)

type Event struct {
	ID            uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	EventType     string
	Payload       any
	OccurredAt    time.Time
}

type CouponActivatedPayload struct {
	UserID       uuid.UUID `json:"user_id"`
	CampaignCode string    `json:"campaign_code"`
	OrderID      uuid.UUID `json:"order_id"`
}

type CouponCancelledPayload struct {
	UserID       uuid.UUID `json:"user_id"`
	CampaignCode string    `json:"campaign_code"`
	RedemptionID uuid.UUID `json:"redemption_id"`
	CancelledAt  time.Time `json:"cancelled_at"`
}
