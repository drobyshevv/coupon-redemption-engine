-- +goose Up
CREATE TABLE IF NOT EXISTS redemptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id UUID NOT NULL REFERENCES campaigns(id),
    user_id UUID NOT NULL,
    order_id UUID NOT NULL,
    status VARCHAR NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL default now(),
    cancelled_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS redemptions;
