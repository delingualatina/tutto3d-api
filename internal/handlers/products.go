package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"tutto3d-api/internal/middleware"
	"tutto3d-api/internal/models"
	"tutto3d-api/internal/repository"
)

type ProductHandler struct {
	repo        repository.ProductRepository
	adminAPIKey string
}

func NewProductHandler(repo repository.ProductRepository, adminAPIKey string) *ProductHandler {
	return &ProductHandler{
		repo:        repo,
		adminAPIKey: adminAPIKey,
	}
}

func (h *ProductHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /api/auth/verify", middleware.RequireAdminKey(h.adminAPIKey, h.VerifyAuth))

	mux.HandleFunc("GET /api/products", h.ListProducts)
	mux.HandleFunc("GET /api/products/{id}", h.GetProduct)
	mux.HandleFunc("POST /api/products", middleware.RequireAdminKey(h.adminAPIKey, h.CreateProduct))
	mux.HandleFunc("PUT /api/products/{id}", middleware.RequireAdminKey(h.adminAPIKey, h.UpdateProduct))
	mux.HandleFunc("POST /api/products/{id}/set-hero", middleware.RequireAdminKey(h.adminAPIKey, h.SetHeroProduct))
	mux.HandleFunc("POST /api/products/{id}/toggle-pause", middleware.RequireAdminKey(h.adminAPIKey, h.TogglePauseProduct))
	mux.HandleFunc("DELETE /api/products/{id}", middleware.RequireAdminKey(h.adminAPIKey, h.DeleteProduct))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (h *ProductHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.repo.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status":   "degraded",
			"database": "unreachable",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "ok",
		"database": "connected",
	})
}

func (h *ProductHandler) VerifyAuth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": true})
}

func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := repository.ProductFilter{
		Category:      strings.TrimSpace(q.Get("category")),
		StockStatus:   strings.TrimSpace(q.Get("stockStatus")),
		IncludePaused: strings.EqualFold(strings.TrimSpace(q.Get("includePaused")), "true"),
		Search:        strings.TrimSpace(q.Get("search")),
	}
	if rawFeatured := strings.TrimSpace(q.Get("featured")); rawFeatured != "" {
		parsed, err := strconv.ParseBool(rawFeatured)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid featured query parameter")
			return
		}
		filter.Featured = &parsed
	}

	products, err := h.repo.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load products")
		return
	}
	writeJSON(w, http.StatusOK, products)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	idOrSlug := strings.TrimSpace(r.PathValue("id"))
	if idOrSlug == "" {
		writeError(w, http.StatusBadRequest, "product id or slug is required")
		return
	}

	product, err := h.repo.GetByIDOrSlug(r.Context(), idOrSlug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to load product")
		return
	}
	includePaused := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("includePaused")), "true")
	if product.IsPaused && !includePaused {
		writeError(w, http.StatusNotFound, "product not found")
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	var payload models.Product
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if err := payload.NormalizeAndValidate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.repo.Create(r.Context(), &payload)
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		log.Printf("create product error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create product: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "product id is required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var payload models.Product
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if payload.ID == "" {
		payload.ID = id
	}
	if err := payload.NormalizeAndValidate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := h.repo.Update(r.Context(), id, &payload)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		if errors.Is(err, repository.ErrConflict) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		log.Printf("update product %q error: %v", id, err)
		writeError(w, http.StatusInternalServerError, "failed to update product: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ProductHandler) SetHeroProduct(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "product id is required")
		return
	}

	updated, err := h.repo.SetHero(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to set hero product")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ProductHandler) TogglePauseProduct(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "product id is required")
		return
	}

	updated, err := h.repo.TogglePause(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to toggle pause")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "product id is required")
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "product not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
