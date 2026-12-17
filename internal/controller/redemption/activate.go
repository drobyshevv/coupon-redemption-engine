package redemption

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
)

func (h *RedemptionHandler) Activate(w http.ResponseWriter, r *http.Request) {
	const op = "http.redemption.Activate"

	log := h.log.With(slog.String("op", op))

	request := domain.ActivateRedemptionInput{}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		log.Error("failed to decode request body", "err", err)
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err = h.validator.Struct(request)
	if err != nil {
		log.Info("validation failed", "err", err)
		http.Error(w, "validation failed", http.StatusBadRequest)
		return
	}

	response, err := h.usecase.Activate(r.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrCampaignNotFound):
			log.Info("campaign not found", "err", err)
			http.Error(w, "campaign not found", http.StatusNotFound)
		case errors.Is(err, errs.ErrCampaignMaxRedemptionsReached):
			log.Info("campaign max redemptions reached", "err", err)
			http.Error(w, "campaign max redemptions reached", http.StatusConflict)
		case errors.Is(err, errs.ErrCampaignUserLimitReached):
			log.Info("campaign user limit reached", "err", err)
			http.Error(w, "campaign user limit reached", http.StatusConflict)
		case errors.Is(err, errs.ErrRedemptionAlreadyExists):
			log.Info("redemption already exists", "err", err)
			http.Error(w, "redemption already exists", http.StatusConflict)
		default:
			log.Error("failed to create redemption", "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("failed to encode response", "err", err)
	}
}
