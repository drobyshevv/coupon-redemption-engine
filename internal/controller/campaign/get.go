package campaign

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"uuid"

	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
)

func (h *CampaignHandler) Get(w http.ResponseWriter, r *http.Request) {
	const op = "http.campaign.Get"

	log := h.log.With(slog.String("op", op))

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Error("failed to parse id", "err", err)
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	response, err := h.adapter.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, errs.ErrCampaignNotFound) {
			log.Info("campaign not found", "err", err)
			http.Error(w, "campaign not found", http.StatusNotFound)
			return
		}
		log.Error("failed to get campaign", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("failed to encode response", "err", err)
	}
}
