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

type ProductHandler struct {
	Service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{Service: service}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	search := query.Get("search")

	page := 1
	limit := 10

	if value := query.Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "INVALID_PAGE", "page must be a positive integer")
			return
		}
		page = parsed
	}

	if value := query.Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be a positive integer")
			return
		}
		limit = parsed
	}

	result, err := h.Service.List(r.Context(), search, page, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve products")
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "invalid JSON body")
		return
	}

	product, err := h.Service.Create(r.Context(), req)

	if errors.Is(err, repository.ErrDuplicateSKU) {
		writeError(w, http.StatusConflict, "DUPLICATE_SKU", "SKU already exists")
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

	writeJSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
		return
	}

	var req model.UpdateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "invalid JSON body")
		return
	}

	product, err := h.Service.Update(r.Context(), id, req)

	if errors.Is(err, repository.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
		return
	}

	if errors.Is(err, repository.ErrDuplicateSKU) {
		writeError(w, http.StatusConflict, "DUPLICATE_SKU", "SKU already exists")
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

	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
		return
	}

	err = h.Service.Delete(r.Context(), id)

	if errors.Is(err, repository.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
		return
	}

	if errors.Is(err, repository.ErrProductHasHistory) {
		writeError(w, http.StatusConflict, "PRODUCT_HAS_HISTORY", "product has movement or sales history")
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
