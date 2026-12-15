package campaign

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/drobyshevv/coupon-redemption-engine/internal/controller/pagination"
)

func (h *CampaignHandler) List(w http.ResponseWriter, r *http.Request) {
	const op = "handler.campaign.List"

	log := h.log.With(slog.String("op", op))

	paginationParams := pagination.NewPagination(r, pagination.DefaultPageSize, pagination.MaxPageSize)

	campaigns, err := h.adapter.List(r.Context(), *paginationParams)
	if err != nil {
		log.Error("failed to list campaigns", "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(campaigns); err != nil {
		log.Error("failed to encode response", "err", err)
	}
}
