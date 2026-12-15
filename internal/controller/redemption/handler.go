package redemption

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/go-playground/validator/v10"
)

type RedemptionHandler struct {
	log       *slog.Logger
	validator *validator.Validate
	adapter   RedemptionAdapter
}

func New(log *slog.Logger, validator *validator.Validate, usecase RedemptionAdapter) *RedemptionHandler {
	return &RedemptionHandler{
		log:       log,
		validator: validator,
		adapter:   usecase,
	}
}

type RedemptionAdapter interface {
	Create(ctx context.Context, input domain.CreateRedemptionInput) (*domain.Redemption, error)
	Cancel(ctx context.Context, redemptionID uuid.UUID) (*domain.CancelRedemptionOutput, error)
}
