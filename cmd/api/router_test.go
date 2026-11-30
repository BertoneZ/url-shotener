package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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
	u.Clicks++
	m.urls[code] = u
	return &u, nil
}

func (m *mockRepo) GetByCode(_ context.Context, code string) (*models.URL, error) {
	u, ok := m.urls[code]
	if !ok {
		return nil, repository.ErrURLNotFound
	}
	return &u, nil
}

func TestRouterFrontendAndShortener(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockRepo{urls: make(map[string]models.URL)}
	h := handler.NewURLHandler(repo, "") // BaseURL vacío: prueba detección automática de host/HTTPS
	r := setupRouter(h)

	// 1. Frontend en GET /
	reqHome := httptest.NewRequest(http.MethodGet, "/", nil)
	wHome := httptest.NewRecorder()
	r.ServeHTTP(wHome, reqHome)
	if wHome.Code != http.StatusOK || !strings.Contains(wHome.Body.String(), "Shorty") {
		t.Fatalf("expected frontend HTML 200, got %d", wHome.Code)
	}

	// 2. Automático leyendo tema + detección HTTPS tipo Render
	bodyAuto := `{"original_url":"https://vivero.com/tienda/macetas-de-ceramica"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewBufferString(bodyAuto))
	req1.Host = "mi-app.onrender.com"
	req1.Header.Set("X-Forwarded-Proto", "https")
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w1.Code, w1.Body.String())
	}
	var resp1 models.CreateURLResponse
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	if resp1.ShortURL != "https://mi-app.onrender.com/macetas-q0V" {
		t.Fatalf("expected https://mi-app.onrender.com/macetas-q0V, got %s", resp1.ShortURL)
	}

	// 3. Alias manual personalizado + redirección + conteo de clics
	bodyCustom := `{"original_url":"https://vivero.com/catalogo","custom_alias":"mis macetas"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewBufferString(bodyCustom))
	req2.Host = "localhost:8080"
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w2.Code, w2.Body.String())
	}

	req3 := httptest.NewRequest(http.MethodGet, "/mis-macetas", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", w3.Code)
	}

	// 4. Estadísticas de clics en GET /api/v1/stats/mis-macetas
	reqStats := httptest.NewRequest(http.MethodGet, "/api/v1/stats/mis-macetas", nil)
	wStats := httptest.NewRecorder()
	r.ServeHTTP(wStats, reqStats)
	if wStats.Code != http.StatusOK || !strings.Contains(wStats.Body.String(), `"clicks":1`) {
		t.Fatalf("expected clicks:1, got %d: %s", wStats.Code, wStats.Body.String())
	}
}
