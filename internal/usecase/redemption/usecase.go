package redemption

import (
	"context"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/drobyshevv/coupon-redemption-engine/internal/metrics"
	"github.com/drobyshevv/coupon-redemption-engine/internal/uow"
	"github.com/jackc/pgx/v5"
)

type RedemptionUseCase struct {
	uow               *uow.UnitOfWork
	metrics           *metrics.Collector
	redemptionAdapter RedemptionAdapter
	outboxAdapter     OutBoxAdapter
}

func NewUseCase(uow *uow.UnitOfWork, metrics *metrics.Collector, redemptionAdapter RedemptionAdapter, outboxAdapter OutBoxAdapter) *RedemptionUseCase {
	return &RedemptionUseCase{
		uow:               uow,
		metrics:           metrics,
		redemptionAdapter: redemptionAdapter,
		outboxAdapter:     outboxAdapter,
	}
}

type RedemptionAdapter interface {
	Activate(ctx context.Context, tx pgx.Tx, input domain.ActivateRedemptionInput) (*domain.Redemption, error)
	Cancel(ctx context.Context, tx pgx.Tx, redemptionID uuid.UUID) (*domain.Redemption, error)
}

type OutBoxAdapter interface {
	Save(ctx context.Context, tx pgx.Tx, event domain.Event) error
}
