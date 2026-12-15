package redemption

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RedemptionAdapter struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *RedemptionAdapter {
	return &RedemptionAdapter{
		pool: pool,
	}
}

func (a *RedemptionAdapter) Create(ctx context.Context, input domain.CreateRedemptionInput) (*domain.Redemption, error) {
	const op = "postgres.redemption.Create"

	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback(ctx)

	campaign := domain.Campaign{}

	err = tx.QueryRow(ctx, `
		SELECT 
			id,
			code,
			discount_percent,
			max_redemptions,
			redeemed_count,
			user_limit,
			created_at
		FROM campaigns
		WHERE code = $1
		FOR UPDATE;
	`, input.Code).Scan(
		&campaign.ID,
		&campaign.Code,
		&campaign.DiscountPercent,
		&campaign.MaxRedemptions,
		&campaign.RedeemedCount,
		&campaign.UserLimit,
		&campaign.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrCampaignNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if campaign.RedeemedCount >= campaign.MaxRedemptions {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrCampaignMaxRedemptionsReached)
	}

	count := 0

	err = tx.QueryRow(ctx, `
	SELECT COUNT(*) FROM redemptions
	WHERE campaign_id = $1
		AND user_id = $2
		AND status = 'active';`,
		campaign.ID, input.UserID).Scan(
		&count,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if count >= campaign.UserLimit {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrCampaignUserLimitReached)
	}

	redemption := &domain.Redemption{}
	redemption.DiscountPercent = campaign.DiscountPercent

	err = tx.QueryRow(ctx, `
	INSERT INTO redemptions (campaign_id, user_id, order_id)
	VALUES ($1, $2, $3)
	RETURNING id, campaign_id, user_id, order_id, status, created_at, cancelled_at;
	`, campaign.ID, input.UserID, input.OrderID).Scan(
		&redemption.ID,
		&redemption.CampaignID,
		&redemption.UserID,
		&redemption.OrderID,
		&redemption.Status,
		&redemption.CreatedAt,
		&redemption.CancelledAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("%s: %w", op, errs.ErrRedemptionAlreadyExists)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tag, err := tx.Exec(ctx, `
	UPDATE campaigns
	SET redeemed_count = redeemed_count + 1
	WHERE id = $1;
	`, campaign.ID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrCampaignNotFound)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return redemption, nil
}

func (a *RedemptionAdapter) Cancel(ctx context.Context, id uuid.UUID) (*domain.CancelRedemptionOutput, error) {
	const op = "postgres.redemption.Cancel"

	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback(ctx)

	cancelRedemption := domain.CancelRedemptionOutput{}
	var campaignID uuid.UUID

	err = tx.QueryRow(ctx, `
	SELECT id, campaign_id, status, cancelled_at FROM redemptions
	WHERE id = $1
	FOR UPDATE;
	`, id).Scan(
		&cancelRedemption.ID,
		&campaignID,
		&cancelRedemption.Status,
		&cancelRedemption.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrRedemptionNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if cancelRedemption.Status == "cancelled" || cancelRedemption.CancelledAt != nil {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrRedemptionAlreadyCancelled)
	}

	err = tx.QueryRow(ctx, `
	UPDATE redemptions
	SET status = 'cancelled', cancelled_at = now()
	WHERE id = $1
	RETURNING status, cancelled_at`,
		cancelRedemption.ID,
	).Scan(
		&cancelRedemption.Status,
		&cancelRedemption.CancelledAt,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tag, err := tx.Exec(ctx, `
	UPDATE campaigns
	SET redeemed_count = redeemed_count - 1
	WHERE id = $1 AND redeemed_count > 0;`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		var exists bool

		err := tx.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1 FROM campaigns WHERE id = $1
        );
    `, campaignID).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		if !exists {
			return nil, errs.ErrCampaignNotFound
		}

		return nil, errs.ErrCampaignRedemptionCountInvalid
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &cancelRedemption, nil
}
