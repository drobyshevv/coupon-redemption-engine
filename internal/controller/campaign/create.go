package campaign

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/drobyshevv/coupon-redemption-engine/internal/domain"
)

func (h *CampaignHandler) Create(w http.ResponseWriter, r *http.Request) {
	const op = "http.campaign.Create"

	log := h.log.With(slog.String("op", op))

	request := domain.CampaignCreateInput{}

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

	response, err := h.adapter.Create(r.Context(), request)
	if err != nil {
		log.Error("failed to create campaign", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("failed to encode response", "err", err)
	}
}
