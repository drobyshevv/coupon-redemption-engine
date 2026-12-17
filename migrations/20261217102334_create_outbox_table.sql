-- +goose Up
CREATE TABLE outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type VARCHAR NOT NULL, 
    aggregate_id UUID NOT NULL,
    event_type VARCHAR NOT NULL,  
    payload JSONB NOT NULL,       
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at TIMESTAMPTZ   
);

CREATE INDEX idx_outbox_unprocessed ON outbox_events (created_at) 
WHERE processed_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS outbox_events;
DROP INDEX IF EXISTS idx_outbox_unprocessed;