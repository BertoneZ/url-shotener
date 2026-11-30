package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/BertoneZ/url-shortener/internal/models"
	"github.com/BertoneZ/url-shortener/internal/repository"
	"github.com/BertoneZ/url-shortener/internal/shortener"
	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
)

// URLRepository define las operaciones de almacenamiento que necesita el handler.
type URLRepository interface {
	NextID(ctx context.Context) (uint64, error)
	Save(ctx context.Context, u models.URL) error
	FindByCode(ctx context.Context, code string) (*models.URL, error)
	GetByCode(ctx context.Context, code string) (*models.URL, error)
}

type URLHandler struct {
	repo    URLRepository
	baseURL string
}

func NewURLHandler(repo URLRepository, baseURL string) *URLHandler {
	return &URLHandler{
		repo:    repo,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// ShortenUrl crea una URL corta a partir de un ID numérico único codificado en Base62
// @Summary      Crear URL corta
// @Description  Recibe una URL larga, genera un ID único en Base62, la guarda en MongoDB y devuelve el enlace corto
// @Tags         urls
// @Accept       json
// @Produce      json
// @Param        request  body      models.CreateURLRequest   true  "URL a acortar"
// @Success      201      {object}  models.CreateURLResponse
// @Failure      400      {object}  map[string]string
// @Failure      500      {object}  map[string]string
// @Router       /api/v1/shorten [post]
func (h *URLHandler) ShortenUrl(c *gin.Context) {
	var req models.CreateURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Debes enviar un JSON válido con 'original_url'"})
		return
	}

	if !isValidHTTPURL(req.OriginalURL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "La URL debe ser válida y comenzar con http:// o https://"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	seqID, err := h.repo.NextID(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el ID único"})
		return
	}

	code := shortener.Encode(seqID)

	urlDoc := models.URL{
		SeqID:       seqID,
		Code:        code,
		OriginalURL: req.OriginalURL,
		Clicks:      0,
		CreatedAt:   time.Now().UTC(),
	}

	if err := h.repo.Save(ctx, urlDoc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo guardar la URL"})
		return
	}

	baseURL := h.resolveBaseURL(c)

	c.JSON(http.StatusCreated, models.CreateURLResponse{
		Code:        code,
		ShortURL:    fmt.Sprintf("%s/%s", baseURL, code),
		OriginalURL: req.OriginalURL,
	})
}

// GenerateDirectQR genera un código QR en PNG para cualquier URL enviada por query param, sin acortarla ni guardarla
// @Summary      Generar QR de cualquier enlace
// @Description  Recibe cualquier URL válida por parámetro 'url' y devuelve su código QR en formato PNG sin necesidad de acortarla
// @Tags         qr
// @Produce      png
// @Param        url       query  string  true   "Enlace completo para convertir en QR"
// @Param        download  query  bool    false  "Forzar descarga del archivo PNG"
// @Success      200       {file} file
// @Failure      400       {object} map[string]string
// @Failure      500       {object} map[string]string
// @Router       /api/v1/qr [get]
func (h *URLHandler) GenerateDirectQR(c *gin.Context) {
	targetURL := strings.TrimSpace(c.Query("url"))
	if !isValidHTTPURL(targetURL) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Debes enviar una URL válida que comience con http:// o https://"})
		return
	}

	pngBytes, err := qrcode.Encode(targetURL, qrcode.Medium, 280)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el código QR"})
		return
	}

	if c.Query("download") == "1" || c.Query("download") == "true" {
		c.Header("Content-Disposition", `attachment; filename="codigo-qr.png"`)
	}
	c.Data(http.StatusOK, "image/png", pngBytes)
}

// GetURLQR genera y devuelve la imagen PNG del código QR para una URL corta existente
// @Summary      Generar QR de una URL acortada
// @Description  Genera en memoria una imagen PNG con el código QR que apunta al enlace corto guardado
// @Tags         qr
// @Produce      png
// @Param        code      path   string  true   "Código de la URL corta"
// @Param        download  query  bool    false  "Forzar descarga del archivo PNG"
// @Success      200       {file} file
// @Failure      404       {object} map[string]string
// @Failure      500       {object} map[string]string
// @Router       /api/v1/qr/{code} [get]
func (h *URLHandler) GetURLQR(c *gin.Context) {
	code := c.Param("code")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	urlDoc, err := h.repo.GetByCode(ctx, code)
	if errors.Is(err, repository.ErrURLNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "El enlace corto no existe"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar la URL"})
		return
	}

	shortURL := fmt.Sprintf("%s/%s", h.resolveBaseURL(c), urlDoc.Code)

	pngBytes, err := qrcode.Encode(shortURL, qrcode.Medium, 280)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el código QR"})
		return
	}

	if c.Query("download") == "1" || c.Query("download") == "true" {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="qr-%s.png"`, urlDoc.Code))
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, "image/png", pngBytes)
}

// GetURLStats devuelve la información y cantidad de clics de un enlace corto
// @Summary      Estadísticas de una URL corta
// @Description  Devuelve la URL original, fecha de creación y cantidad de clics acumulados
// @Tags         urls
// @Produce      json
// @Param        code  path      string      true  "Código de la URL"
// @Success      200   {object}  models.URL
// @Failure      404   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /api/v1/stats/{code} [get]
func (h *URLHandler) GetURLStats(c *gin.Context) {
	code := c.Param("code")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	urlDoc, err := h.repo.GetByCode(ctx, code)
	if errors.Is(err, repository.ErrURLNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "El enlace corto no existe"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener estadísticas"})
		return
	}

	c.JSON(http.StatusOK, urlDoc)
}

// RedirectUrl busca el código en MongoDB y redirige a la URL original
// @Summary      Redireccionar
// @Description  Recibe el código corto y redirige al sitio original
// @Tags         urls
// @Produce      json
// @Param        code  path  string  true  "Código de la URL"
// @Success      307
// @Failure      404   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /{code} [get]
func (h *URLHandler) RedirectUrl(c *gin.Context) {
	code := c.Param("code")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	urlDoc, err := h.repo.FindByCode(ctx, code)
	if errors.Is(err, repository.ErrURLNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "El enlace corto no existe"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar la URL"})
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, urlDoc.OriginalURL)
}

// resolveBaseURL usa BASE_URL si fue configurada; si no, detecta automáticamente el esquema (http/https) y dominio actual.
func (h *URLHandler) resolveBaseURL(c *gin.Context) string {
	if h.baseURL != "" {
		return h.baseURL
	}
	scheme := "http"
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	} else if c.Request.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, c.Request.Host)
}

func isValidHTTPURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
