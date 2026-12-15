package campaign

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/controller/pagination"
	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/go-playground/validator/v10"
)

type CampaignHandler struct {
	log       *slog.Logger
	validator *validator.Validate
	adapter   CampaignAdapter
}

func New(log *slog.Logger, validator *validator.Validate, adapter CampaignAdapter) *CampaignHandler {
	return &CampaignHandler{
		log:       log,
		validator: validator,
		adapter:   adapter,
	}
}

type CampaignAdapter interface {
	Get(ctx context.Context, id uuid.UUID) (*domain.Campaign, error)
	Create(ctx context.Context, input domain.CampaignCreateInput) (*domain.Campaign, error)
	List(ctx context.Context, paginationParams pagination.PaginationParams) (pagination.PaginatedResponse[domain.Campaign], error)
}
