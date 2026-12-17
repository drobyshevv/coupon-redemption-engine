package redemption

import (
	"context"
	"fmt"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (uc *RedemptionUseCase) Activate(ctx context.Context, input domain.ActivateRedemptionInput) (*domain.Redemption, error) {
	const op = "redemption.RedemptionUseCase.Activate"

	var redemption *domain.Redemption

	err := uc.uow.Do(ctx, func(tx pgx.Tx) error {
		r, err := uc.redemptionAdapter.Activate(ctx, tx, input)
		if err != nil {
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
			return err
		}

		redemption = r
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return redemption, nil
}
