-- +goose Up
CREATE TABLE IF NOT EXISTS campaigns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR NOT NULL UNIQUE,
    discount_percent SMALLINT CHECK (discount_percent BETWEEN 1 AND 100),
    max_redemptions INTEGER NOT NULL,
    redeemed_count INTEGER NOT NULL DEFAULT 0,
    user_limit SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ default now()
);

-- +goose Down
DROP TABLE IF EXISTS campaigns;
