package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tutto3d-api/internal/models"
	"tutto3d-api/internal/repository"
)

type mockRepo struct {
	items map[string]models.Product
}

func newMockRepo() *mockRepo {
	return &mockRepo{items: make(map[string]models.Product)}
}

func (m *mockRepo) Ping(ctx context.Context) error { return nil }

func (m *mockRepo) List(ctx context.Context, filter repository.ProductFilter) ([]models.Product, error) {
	out := make([]models.Product, 0, len(m.items))
	for _, p := range m.items {
		if filter.Category != "" && p.Category != filter.Category {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (m *mockRepo) GetByIDOrSlug(ctx context.Context, idOrSlug string) (*models.Product, error) {
	for _, p := range m.items {
		if p.ID == idOrSlug || p.Slug == idOrSlug {
			cp := p
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *mockRepo) Create(ctx context.Context, p *models.Product) (*models.Product, error) {
	if _, exists := m.items[p.ID]; exists {
		return nil, repository.ErrConflict
	}
	m.items[p.ID] = *p
	cp := *p
	return &cp, nil
}

func (m *mockRepo) Update(ctx context.Context, id string, p *models.Product) (*models.Product, error) {
	if _, exists := m.items[id]; !exists {
		return nil, repository.ErrNotFound
	}
	p.ID = id
	m.items[id] = *p
	cp := *p
	return &cp, nil
}

func (m *mockRepo) Upsert(ctx context.Context, p *models.Product) (*models.Product, error) {
	m.items[p.ID] = *p
	cp := *p
	return &cp, nil
}

func (m *mockRepo) SetHero(ctx context.Context, id string) (*models.Product, error) {
	target, exists := m.items[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	for k, v := range m.items {
		v.IsHero = false
		m.items[k] = v
	}
	target.IsHero = true
	m.items[id] = target
	cp := target
	return &cp, nil
}

func (m *mockRepo) TogglePause(ctx context.Context, id string) (*models.Product, error) {
	target, exists := m.items[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	target.IsPaused = !target.IsPaused
	if target.IsPaused {
		target.IsHero = false
	}
	m.items[id] = target
	cp := target
	return &cp, nil
}

func (m *mockRepo) Delete(ctx context.Context, id string) error {
	if _, exists := m.items[id]; !exists {
		return repository.ErrNotFound
	}
	delete(m.items, id)
	return nil
}

func TestProductCRUDAndAuth(t *testing.T) {
	repo := newMockRepo()
	h := NewProductHandler(repo, "super-secret-key")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// 1. Unauthorized POST should fail with 401
	body, _ := json.Marshal(models.Product{
		Name:     "Lámpara Test",
		Category: "Lámparas (Línea Lumina)",
		Price:    45000,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without admin key, got %d", rec.Code)
	}

	// 2. Authorized POST should create product and auto-slugify
	req = httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer super-secret-key")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create, got %d: %s", rec.Code, rec.Body.String())
	}

	var created models.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.Slug != "lampara-test" || created.ID != "lampara-test" {
		t.Fatalf("expected slug/id 'lampara-test', got slug=%q id=%q", created.Slug, created.ID)
	}

	// 3. Public GET by slug should succeed
	req = httptest.NewRequest(http.MethodGet, "/api/products/lampara-test", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on get, got %d", rec.Code)
	}

	// 4. Authorized PUT should update product
	created.Price = 52000
	updateBody, _ := json.Marshal(created)
	req = httptest.NewRequest(http.MethodPut, "/api/products/lampara-test", bytes.NewReader(updateBody))
	req.Header.Set("X-Admin-Key", "super-secret-key")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", rec.Code)
	}

	// 5. Authorized DELETE should remove product
	req = httptest.NewRequest(http.MethodDelete, "/api/products/lampara-test", nil)
	req.Header.Set("Authorization", "Bearer super-secret-key")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete, got %d", rec.Code)
	}
}
