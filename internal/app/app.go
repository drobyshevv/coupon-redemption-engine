package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres"
	campaignadapter "github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres/campaign"
	"github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres/outbox"
	redemptionadapter "github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres/redemption"
	"github.com/drobyshevv/coupon-redemption-engine/internal/adapter/rabbitmq"
	"github.com/drobyshevv/coupon-redemption-engine/internal/config"
	"github.com/drobyshevv/coupon-redemption-engine/internal/controller"
	campaignhandler "github.com/drobyshevv/coupon-redemption-engine/internal/controller/campaign"
	redemptionhandler "github.com/drobyshevv/coupon-redemption-engine/internal/controller/redemption"
	"github.com/drobyshevv/coupon-redemption-engine/internal/metrics"
	outboxprocessor "github.com/drobyshevv/coupon-redemption-engine/internal/outbox"
	"github.com/drobyshevv/coupon-redemption-engine/internal/uow"
	redemptionusecase "github.com/drobyshevv/coupon-redemption-engine/internal/usecase/redemption"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	server    *http.Server
	pool      *pgxpool.Pool
	processor *outboxprocessor.OutboxProcessor
}

func NewApp(log *slog.Logger, cfg config.Config) (*App, error) {
	pool, err := postgres.New(context.TODO(), cfg.DB)
	if err != nil {
		return nil, err
	}

	rbmq, err := rabbitmq.NewPublisher(cfg.RMQ)
	if err != nil {
		return nil, err
	}

	campaignAdapter := campaignadapter.New(pool)
	redemptionAdapter := redemptionadapter.New(pool)
	outboxAdapter := outbox.New(pool)

	uow := uow.NewUnitOfWork(pool)
	mtrx := metrics.NewCollector()

	redemptionUseCase := redemptionusecase.NewUseCase(uow, mtrx, redemptionAdapter, outboxAdapter)

	validator := validator.New()

	campaignHandler := campaignhandler.New(log, validator, campaignAdapter)
	redemptionHanderl := redemptionhandler.New(log, validator, redemptionUseCase)

	router := controller.NewRouter(campaignHandler, redemptionHanderl, mtrx)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	processor := outboxprocessor.NewOutboxProcessor(log, pool, outboxAdapter, rbmq, time.Second*30, 20)

	return &App{
		server:    server,
		pool:      pool,
		processor: processor,
	}, nil
}

func (a *App) Run() error {
	const op = "app.Run"
	go a.processor.Start()
	err := a.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *App) Stop(ctx context.Context) error {
	const op = "app.Stop"

	a.processor.Stop()

	err := a.server.Shutdown(ctx)
	if err != nil {
		a.server.Close()
		a.pool.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	a.pool.Close()

	return nil
}
