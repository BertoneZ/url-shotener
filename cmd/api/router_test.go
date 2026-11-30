package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BertoneZ/url-shortener/internal/handler"
	"github.com/BertoneZ/url-shortener/internal/models"
	"github.com/BertoneZ/url-shortener/internal/repository"
	"github.com/gin-gonic/gin"
)

type mockRepo struct {
	seq  uint64
	urls map[string]models.URL
}

func (m *mockRepo) NextID(_ context.Context) (uint64, error) {
	m.seq++
	return 100000 + m.seq, nil
}

func (m *mockRepo) Save(_ context.Context, u models.URL) error {
	if _, exists := m.urls[u.Code]; exists {
		return repository.ErrCodeAlreadyExists
	}
	m.urls[u.Code] = u
	return nil
}

func (m *mockRepo) FindByCode(_ context.Context, code string) (*models.URL, error) {
	u, ok := m.urls[code]
	if !ok {
		return nil, repository.ErrURLNotFound
	}
	return &u, nil
}

func TestRouterCustomAndSmartSlugs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockRepo{urls: make(map[string]models.URL)}
	h := handler.NewURLHandler(repo, "http://localhost:8080")
	r := setupRouter(h)

	// 1. Automático leyendo tema de la URL
	bodyAuto := `{"original_url":"https://vivero.com/tienda/macetas-de-ceramica"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewBufferString(bodyAuto))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w1.Code, w1.Body.String())
	}
	var resp1 models.CreateURLResponse
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	if resp1.ShortURL != "http://localhost:8080/macetas-q0V" {
		t.Fatalf("expected http://localhost:8080/macetas-q0V, got %s", resp1.ShortURL)
	}

	// 2. Alias manual personalizado
	bodyCustom := `{"original_url":"https://vivero.com/catalogo","custom_alias":"mis macetas"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewBufferString(bodyCustom))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}
	var resp2 models.CreateURLResponse
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp2.ShortURL != "http://localhost:8080/mis-macetas" {
		t.Fatalf("expected http://localhost:8080/mis-macetas, got %s", resp2.ShortURL)
	}

	// 3. Redirección directa desde la raíz /:code
	req3 := httptest.NewRequest(http.MethodGet, "/mis-macetas", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", w3.Code)
	}
	if loc := w3.Header().Get("Location"); loc != "https://vivero.com/catalogo" {
		t.Fatalf("expected redirect to https://vivero.com/catalogo, got %s", loc)
	}
}
