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
	usecase   RedemptionUseCase
}

func New(log *slog.Logger, validator *validator.Validate, usecase RedemptionUseCase) *RedemptionHandler {
	return &RedemptionHandler{
		log:       log,
		validator: validator,
		usecase:   usecase,
	}
}

type RedemptionUseCase interface {
	Activate(ctx context.Context, input domain.ActivateRedemptionInput) (*domain.Redemption, error)
	Cancel(ctx context.Context, redemptionID uuid.UUID) (*domain.Redemption, error)
}
