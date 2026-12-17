package outboxprocessor

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"
	"uuid"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OutboxProcessor struct {
	log           *slog.Logger
	pool          *pgxpool.Pool
	outboxAdapter OutboxAdapter
	publisher     EventPublisher
	interval      time.Duration
	batchSize     int
	cancel        context.CancelFunc
}

type OutboxAdapter interface {
	FetchUnprocessed(ctx context.Context, limit int) ([]domain.Event, error)
	MarkAsProcessed(ctx context.Context, eventID []uuid.UUID) error
}

type EventPublisher interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
}

func NewOutboxProcessor(log *slog.Logger, pool *pgxpool.Pool, outboxAdapter OutboxAdapter, publisher EventPublisher, interval time.Duration, batchSize int) *OutboxProcessor {
	return &OutboxProcessor{
		pool:          pool,
		outboxAdapter: outboxAdapter,
		publisher:     publisher,
		interval:      interval,
		batchSize:     batchSize,
	}
}

func (op *OutboxProcessor) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	op.cancel = cancel

	ticker := time.NewTicker(op.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			op.log.Info("Outbox processor stopped")
			return
		case <-ticker.C:
			op.processOutbox(ctx)
		}
	}
}

func (op *OutboxProcessor) Stop() {
	if op.cancel != nil {
		op.cancel()
	}
}

func (op *OutboxProcessor) processOutbox(ctx context.Context) {
	events, err := op.outboxAdapter.FetchUnprocessed(ctx, op.batchSize)
	if err != nil {
		op.log.Error("Failed to fetch unprocessed events", "error", err)
		return
	}

	if len(events) == 0 {
		return
	}

	processedIDs := make([]uuid.UUID, 0, len(events))
	for _, event := range events {
		payloadBytes, err := json.Marshal(event.Payload)
		if err != nil {
			op.log.Error("Failed to marshal payload for publishing", "event_id", event.ID, "error", err)
			continue
		}

		err = op.publisher.Publish(ctx, event.EventType, payloadBytes)
		if err != nil {
			op.log.Error("Failed to publish event", "event_id", event.ID, "error", err)
			continue
		}

		processedIDs = append(processedIDs, event.ID)
	}

	if len(processedIDs) > 0 {
		err := op.outboxAdapter.MarkAsProcessed(ctx, processedIDs)
		if err != nil {
			op.log.Error("Failed to mark event as processed", "error", err)
		}
	}
}
