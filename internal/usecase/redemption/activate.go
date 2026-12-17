package redemption

import (
	"context"
	"errors"
	"fmt"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
	"github.com/jackc/pgx/v5"
)

func (uc *RedemptionUseCase) Activate(ctx context.Context, input domain.ActivateRedemptionInput) (*domain.Redemption, error) {
	const op = "redemption.RedemptionUseCase.Activate"

	var redemption *domain.Redemption

	err := uc.uow.Do(ctx, func(tx pgx.Tx) error {
		r, err := uc.redemptionAdapter.Activate(ctx, tx, input)
		if err != nil {
			reason := "db_error"
			switch {
			case errors.Is(err, errs.ErrCampaignNotFound):
				reason = "not_found"
			case errors.Is(err, errs.ErrCampaignMaxRedemptionsReached):
				reason = "limit_reached"
			case errors.Is(err, errs.ErrCampaignUserLimitReached):
				reason = "user_limit"
			case errors.Is(err, errs.ErrRedemptionAlreadyExists):
				reason = "duplicate"
			}
			uc.metrics.RedemptionFailures.WithLabelValues(reason).Inc()
			return err
		}

		err = uc.outboxAdapter.Save(ctx, tx, domain.Event{
			AggregateType: domain.AggregateTypeRedemption,
			AggregateID:   r.ID,
			EventType:     domain.EventRedemptionCreated,
			Payload: domain.CouponActivatedPayload{
				UserID:       r.UserID,
				CampaignCode: input.Code,
				OrderID:      r.OrderID,
			},
		})
		if err != nil {
			uc.metrics.RedemptionFailures.WithLabelValues("outbox_save").Inc()
			return err
		}

		redemption = r
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	uc.metrics.RedemptionsTotal.WithLabelValues("created").Inc()

	return redemption, nil
}
