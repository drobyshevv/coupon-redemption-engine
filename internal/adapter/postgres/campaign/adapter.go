package campaign

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/controller/pagination"
	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CompaignAdapter struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *CompaignAdapter {
	return &CompaignAdapter{
		pool: pool,
	}
}

func (a *CompaignAdapter) Get(ctx context.Context, id uuid.UUID) (*domain.Campaign, error) {
	const op = "postgres.campaign.Get"

	campaign := domain.Campaign{}

	err := a.pool.QueryRow(ctx, `
		SELECT 
			id,
			code,
			discount_percent,
			max_redemptions,
			redeemed_count,
			user_limit,
			created_at
		FROM campaigns
		WHERE id = $1;
	`, id).Scan(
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
			return nil, fmt.Errorf("%s: %w", op, errs.ErrCampaignNotFound)
		}
	}

	return &campaign, nil
}

func (a *CompaignAdapter) Create(ctx context.Context, input domain.CampaignCreateInput) (*domain.Campaign, error) {
	const op = "postgres.campaign.Create"

	campaign := domain.Campaign{}

	err := a.pool.QueryRow(ctx, `
		INSERT INTO campaigns (code, discount_percent, max_redemptions, user_limit)	
		VALUES ($1, $2, $3, $4)
		RETURNING id, code, discount_percent, max_redemptions, redeemed_count, user_limit, created_at
	`,
		input.Code,
		input.DiscountPercent,
		input.MaxRedemptions,
		input.UserLimit,
	).Scan(
		&campaign.ID,
		&campaign.Code,
		&campaign.DiscountPercent,
		&campaign.MaxRedemptions,
		&campaign.RedeemedCount,
		&campaign.UserLimit,
		&campaign.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &campaign, nil
}

func (a *CompaignAdapter) List(ctx context.Context, paginationParams pagination.PaginationParams) (pagination.PaginatedResponse[domain.Campaign], error) {
	const op = "postgres.campaign.List"

	campaigns := make([]domain.Campaign, 0)

	rows, err := a.pool.Query(ctx, `
		SELECT 
			id,
			code,
			discount_percent,
			max_redemptions,
			redeemed_count,
			user_limit,
			created_at
		FROM campaigns
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2;
	`, paginationParams.Limit, paginationParams.Offset())
	if err != nil {
		return pagination.PaginatedResponse[domain.Campaign]{}, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var campaign domain.Campaign
		err := rows.Scan(
			&campaign.ID,
			&campaign.Code,
			&campaign.DiscountPercent,
			&campaign.MaxRedemptions,
			&campaign.RedeemedCount,
			&campaign.UserLimit,
			&campaign.CreatedAt,
		)
		if err != nil {
			return pagination.PaginatedResponse[domain.Campaign]{}, fmt.Errorf("%s: %w", op, err)
		}
		campaigns = append(campaigns, campaign)
	}

	if err := rows.Err(); err != nil {
		return pagination.PaginatedResponse[domain.Campaign]{}, fmt.Errorf("%s: %w", op, err)
	}

	totalRecords := 0
	err = a.pool.QueryRow(ctx, `SELECT COUNT(*) FROM campaigns;`).Scan(&totalRecords)
	if err != nil {
		return pagination.PaginatedResponse[domain.Campaign]{}, fmt.Errorf("%s: %w", op, err)
	}

	return *pagination.NewPaginatedResponse(campaigns, totalRecords, &paginationParams), nil
}
