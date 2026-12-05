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

type StockHandler struct {
	Service *service.StockService
}

func NewStockHandler(service *service.StockService) *StockHandler {
	return &StockHandler{Service: service}
}

func (h *StockHandler) Adjust(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
		return
	}

	var req model.AdjustStockRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "invalid JSON body")
		return
	}

	product, movement, err := h.Service.AdjustStock(
		r.Context(),
		id,
		req,
	)

	if errors.Is(err, repository.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
		return
	}

	var stockErr *repository.InsufficientStockError

	if errors.As(err, &stockErr) {
		writeJSON(w, http.StatusConflict, ErrorEnvelope{
			Error: ErrorDetail{
				Code:      "INSUFFICIENT_STOCK",
				Message:   "insufficient stock",
				Available: &stockErr.Available,
			},
		})
		return
	}

	if errors.Is(err, service.ErrValidation) {
    writeError(
        w,
        http.StatusBadRequest,
        "VALIDATION_ERROR",
        err.Error(),
    )
    	return
	}

	if err != nil {
    writeError(
        w,
        http.StatusInternalServerError,
        "INTERNAL_ERROR",
        "failed to process product",
    )
    	return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"product":  product,
		"movement": movement,
	})
}

func (h *StockHandler) ListMovements(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
		return
	}

	movements, err := h.Service.GetMovements(r.Context(), id)

	if errors.Is(err, repository.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve movements")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": movements,
	})
}
