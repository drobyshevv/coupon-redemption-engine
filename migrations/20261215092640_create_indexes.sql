-- +goose Up
CREATE INDEX idx_redemptions_campaign_user
ON redemptions (campaign_id, user_id)
WHERE status = 'active';

CREATE UNIQUE INDEX idx_redemptions_order_campaign
ON redemptions (order_id, campaign_id)
WHERE status = 'active';

-- +goose Down
DROP INDEX IF EXISTS idx_redemptions_campaign_user;
DROP INDEX IF EXISTS idx_redemptions_order_campaign;