package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres"
	campaignadapter "github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres/campaign"
	redemptionadapter "github.com/drobyshevv/coupon-redemption-engine/internal/adapter/postgres/redemption"
	"github.com/drobyshevv/coupon-redemption-engine/internal/config"
	"github.com/drobyshevv/coupon-redemption-engine/internal/controller"
	campaignhandler "github.com/drobyshevv/coupon-redemption-engine/internal/controller/campaign"
	redemptionhandler "github.com/drobyshevv/coupon-redemption-engine/internal/controller/redemption"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	server *http.Server
	pool   *pgxpool.Pool
}

func NewApp(log *slog.Logger, cfg config.Config) (*App, error) {
	pool, err := postgres.New(context.TODO(), cfg.DB)
	if err != nil {
		return nil, err
	}

	campaignAdapter := campaignadapter.New(pool)
	redemptionAdapter := redemptionadapter.New(pool)

	validator := validator.New()

	campaignHandler := campaignhandler.New(log, validator, campaignAdapter)
	redemptionHanderl := redemptionhandler.New(log, validator, redemptionAdapter)

	router := controller.NewRouter(campaignHandler, redemptionHanderl)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	return &App{
		server: server,
		pool:   pool,
	}, nil
}

func (a *App) Run() error {
	const op = "app.Run"
	err := a.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *App) Stop(ctx context.Context) error {
	const op = "app.Stop"

	err := a.server.Shutdown(ctx)
	if err != nil {
		a.server.Close()
		a.pool.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	a.pool.Close()

	return nil
}
