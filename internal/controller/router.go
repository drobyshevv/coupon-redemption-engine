package controller

import (
	"net/http"

	"github.com/drobyshevv/coupon-redemption-engine/internal/controller/campaign"
	"github.com/drobyshevv/coupon-redemption-engine/internal/controller/redemption"
	"github.com/drobyshevv/coupon-redemption-engine/internal/metrics"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(
	campaignHandler *campaign.CampaignHandler,
	redemptionHandler *redemption.RedemptionHandler,
	metricsCol *metrics.Collector,
) http.Handler {
	router := chi.NewRouter()

	router.Use(chimiddleware.Logger)

	router.Use(metrics.MetricsMiddleware(metricsCol))

	router.Handle("/metrics", promhttp.Handler())

	router.Route("/campaigns", func(r chi.Router) {
		r.Post("/", campaignHandler.Create)
		r.Get("/", campaignHandler.List)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", campaignHandler.Get)
		})
	})

	router.Route("/redemptions", func(r chi.Router) {
		r.Post("/", redemptionHandler.Activate)
		r.Route("/{id}", func(r chi.Router) {
			r.Post("/cancel", redemptionHandler.Cancel)
		})
	})

	return router
}
