package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Outbox struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Outbox {
	return &Outbox{
		pool: pool,
	}
}

func (o *Outbox) Save(ctx context.Context, tx pgx.Tx, event domain.Event) error {
	const op = "postgres.outbox.Save"

	payloadBytes, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("%s: marshal payload: %w", op, err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload)
		VALUES ($1, $2, $3, $4)
	`, event.AggregateType, event.AggregateID, event.EventType, payloadBytes)
	if err != nil {
		return fmt.Errorf("%s: insert into outbox_events: %w", op, err)
	}

	return nil
}

func (o *Outbox) FetchUnprocessed(ctx context.Context, limit int) ([]domain.Event, error) {
	const op = "postgres.outbox.FetchUnprocessed"

	rows, err := o.pool.Query(ctx, `
		SELECT id, aggregate_type, aggregate_id, event_type, payload, created_at
		FROM outbox_events
		WHERE processed_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1;
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var event domain.Event
		if err := rows.Scan(&event.ID, &event.AggregateType, &event.AggregateID, &event.EventType, &event.Payload, &event.OccurredAt); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return events, nil
}

func (o *Outbox) MarkAsProcessed(ctx context.Context, eventIDs []uuid.UUID) error {
	const op = "postgres.outbox.MarkAsProcessed"

	_, err := o.pool.Exec(ctx, `
		UPDATE outbox_events
		SET processed_at = NOW()
		WHERE id = ANY($1);
	`, eventIDs)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
