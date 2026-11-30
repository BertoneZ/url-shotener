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
	h := handler.NewURLHandler(repo, "")
	r := setupRouter(h)

	// 1. Frontend en GET /
	reqHome := httptest.NewRequest(http.MethodGet, "/", nil)
	wHome := httptest.NewRecorder()
	r.ServeHTTP(wHome, reqHome)
	if wHome.Code != http.StatusOK || !strings.Contains(wHome.Body.String(), "Shorty") {
		t.Fatalf("expected frontend HTML 200, got %d", wHome.Code)
	}

	// 2. Creación de URL corta en Base62 + detección HTTPS tipo Render
	body := `{"original_url":"https://www.mercadolibre.com.ar/maceta-autorriego-grande"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewBufferString(body))
	req1.Host = "mi-app.onrender.com"
	req1.Header.Set("X-Forwarded-Proto", "https")
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w1.Code, w1.Body.String())
	}
	var resp models.CreateURLResponse
	_ = json.Unmarshal(w1.Body.Bytes(), &resp)
	if resp.ShortURL != "https://mi-app.onrender.com/q0V" {
		t.Fatalf("expected https://mi-app.onrender.com/q0V, got %s", resp.ShortURL)
	}

	// 3. Redirección en GET /q0V
	reqRedir := httptest.NewRequest(http.MethodGet, "/q0V", nil)
	wRedir := httptest.NewRecorder()
	r.ServeHTTP(wRedir, reqRedir)
	if wRedir.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", wRedir.Code)
	}

	// 4. Generación de código QR de enlace acortado (GET /api/v1/qr/q0V?download=1)
	reqQR := httptest.NewRequest(http.MethodGet, "/api/v1/qr/q0V?download=1", nil)
	wQR := httptest.NewRecorder()
	r.ServeHTTP(wQR, reqQR)
	if wQR.Code != http.StatusOK || wQR.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("expected 200 image/png, got %d (%s)", wQR.Code, wQR.Header().Get("Content-Type"))
	}
	if !bytes.HasPrefix(wQR.Body.Bytes(), []byte("\x89PNG")) {
		t.Fatalf("expected valid PNG signature in QR response")
	}

	// 5. Generación de código QR directo para cualquier URL sin acortar (GET /api/v1/qr?url=...)
	reqDirectQR := httptest.NewRequest(http.MethodGet, "/api/v1/qr?url=https://instagram.com/mitienda&download=1", nil)
	wDirectQR := httptest.NewRecorder()
	r.ServeHTTP(wDirectQR, reqDirectQR)
	if wDirectQR.Code != http.StatusOK || !bytes.HasPrefix(wDirectQR.Body.Bytes(), []byte("\x89PNG")) {
		t.Fatalf("expected 200 valid PNG for direct QR, got %d", wDirectQR.Code)
	}

	// 6. Estadísticas de clics en GET /api/v1/stats/q0V
	reqStats := httptest.NewRequest(http.MethodGet, "/api/v1/stats/q0V", nil)
	wStats := httptest.NewRecorder()
	r.ServeHTTP(wStats, reqStats)
	if wStats.Code != http.StatusOK || !strings.Contains(wStats.Body.String(), `"clicks":1`) {
		t.Fatalf("expected clicks:1, got %d: %s", wStats.Code, wStats.Body.String())
	}
}
