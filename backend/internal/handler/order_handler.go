package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"stockflow/backend/internal/model"
	"stockflow/backend/internal/repository"
	"stockflow/backend/internal/service"

	"github.com/go-chi/chi/v5"
)

type OrderHandler struct {
	Service *service.OrderService
}

func NewOrderHandler(s *service.OrderService) *OrderHandler {
	return &OrderHandler{Service: s}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "invalid JSON body")
		return
	}

	order, err := h.Service.Create(r.Context(), req)

	if errors.Is(err, service.ErrValidation) {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	var unknownSKU *repository.OrderSKUNotFoundError
	if errors.As(err, &unknownSKU) {
		writeError(w, http.StatusBadRequest, "UNKNOWN_SKU",
			"SKU "+unknownSKU.SKU+" does not exist")
		return
	}

	var insufficient *repository.OrderInsufficientStockError
	if errors.As(err, &insufficient) {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error": map[string]any{
				"code":      "INSUFFICIENT_STOCK",
				"sku":       insufficient.SKU,
				"available": insufficient.Available,
			},
		})
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create order")
		return
	}

	writeJSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "invalid order ID")
		return
	}

	order, err := h.Service.GetByID(r.Context(), id)

	if errors.Is(err, repository.ErrOrderNotFound) {
		writeError(w, http.StatusNotFound, "ORDER_NOT_FOUND", "order not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve order")
		return
	}

	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "invalid order ID")
		return
	}

	order, err := h.Service.Cancel(r.Context(), id)

	if errors.Is(err, repository.ErrOrderNotFound) {
		writeError(w, http.StatusNotFound, "ORDER_NOT_FOUND", "order not found")
		return
	}

	if errors.Is(err, repository.ErrOrderCancelled) {
		writeError(w, http.StatusConflict, "ORDER_ALREADY_CANCELLED", "order has already been cancelled")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to cancel order")
		return
	}

	writeJSON(w, http.StatusOK, order)
}
