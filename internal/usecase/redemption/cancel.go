package redemption

import (
	"context"
	"fmt"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (uc *RedemptionUseCase) Cancel(ctx context.Context, redemptionID uuid.UUID) (*domain.Redemption, error) {
	const op = "redemption.RedemptionUseCase.Cancel"

	var output *domain.Redemption

	err := uc.uow.Do(ctx, func(tx pgx.Tx) error {
		o, err := uc.redemptionAdapter.Cancel(ctx, tx, redemptionID)
		if err != nil {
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
			return err
		}

		output = o
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return output, nil
}
