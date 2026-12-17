package redemption

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
	"github.com/jackc/pgx/v5"
)

func (uc *RedemptionUseCase) Cancel(ctx context.Context, redemptionID uuid.UUID) (*domain.Redemption, error) {
	const op = "redemption.RedemptionUseCase.Cancel"

	var output *domain.Redemption

	err := uc.uow.Do(ctx, func(tx pgx.Tx) error {
		o, err := uc.redemptionAdapter.Cancel(ctx, tx, redemptionID)
		if err != nil {
			reason := "db_error"

			switch {
			case errors.Is(err, errs.ErrRedemptionNotFound):
				reason = "not_found"
			case errors.Is(err, errs.ErrRedemptionAlreadyCancelled):
				reason = "already_cancelled"
			case errors.Is(err, errs.ErrCampaignNotFound):
				reason = "campaign_not_found"
			case errors.Is(err, errs.ErrCampaignRedemptionCountInvalid):
				reason = "count_invalid"
			}

			uc.metrics.RedemptionFailures.WithLabelValues(reason).Inc()

			return err
		}

		err = uc.outboxAdapter.Save(ctx, tx, domain.Event{
			AggregateType: domain.AggregateTypeRedemption,
			AggregateID:   redemptionID,
			EventType:     domain.EventRedemptionCancelled,
			Payload: domain.CouponCancelledPayload{
				UserID:       o.UserID,
				CampaignCode: o.CampaignCode,
				RedemptionID: redemptionID,
				CancelledAt:  *o.CancelledAt,
			},
		})
		if err != nil {
			uc.metrics.RedemptionFailures.WithLabelValues("outbox_save").Inc()
			return err
		}

		output = o
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	uc.metrics.RedemptionsTotal.WithLabelValues("cancelled").Inc()

	return output, nil
}
