package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/ealia28/avito-merch2025internship/internal/domain"
)

type Buyer interface {
	Buy(ctx context.Context, userID int64, item string) error
}

type BuyHandler struct {
	buyer Buyer
}

func (h *BuyHandler) Buy(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	item := r.PathValue("item")
	if item == "" {
		writeError(w, http.StatusBadRequest, "item is required")
		return
	}

	if err := h.buyer.Buy(r.Context(), userID, item); err != nil {
		if errors.Is(err, domain.ErrInsufficientFunds) {
			writeError(w, http.StatusBadRequest, "insufficient funds")
			return
		}
		if errors.Is(err, domain.ErrItemNotFound) {
			writeError(w, http.StatusBadRequest, "item not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("purchase successful"))
}

func NewBuyHandler(buyer Buyer) *BuyHandler {
	return &BuyHandler{
		buyer: buyer,
	}
}
