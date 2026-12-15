package redemption

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"uuid"

	errs "github.com/drobyshevv/coupon-redemption-engine/internal/errors"
)

func (h *RedemptionHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	const op = "http.redemption.Cancel"

	log := h.log.With(slog.String("op", op))

	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		log.Error("failed to parse id", "err", err)
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	response, err := h.adapter.Cancel(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrRedemptionNotFound):
			log.Info("redemption not found", "err", err)
			http.Error(w, "redemption not found", http.StatusNotFound)
		case errors.Is(err, errs.ErrRedemptionAlreadyCancelled):
			log.Info("redemption already cancelled", "err", err)
			http.Error(w, "redemption already cancelled", http.StatusConflict)
		default:
			log.Error("failed to cancel redemption", "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Error("failed to encode response", "err", err)
	}
}
