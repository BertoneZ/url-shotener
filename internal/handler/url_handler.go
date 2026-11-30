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
)

// URLRepository define las operaciones de almacenamiento que necesita el handler.
type URLRepository interface {
	NextID(ctx context.Context) (uint64, error)
	Save(ctx context.Context, u models.URL) error
	FindByCode(ctx context.Context, code string) (*models.URL, error)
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

// ShortenUrl crea una URL corta personalizada o con palabra clave automática + ID Base62
// @Summary      Crear URL corta
// @Description  Si se envía 'custom_alias' usa ese nombre (ej: /macetas); si no, extrae automáticamente el tema de la URL + ID único (ej: /macetas-q0V)
// @Tags         urls
// @Accept       json
// @Produce      json
// @Param        request  body      models.CreateURLRequest   true  "URL a acortar y alias opcional"
// @Success      201      {object}  models.CreateURLResponse
// @Failure      400      {object}  map[string]string
// @Failure      409      {object}  map[string]string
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

	var (
		seqID uint64
		code  string
		err   error
	)

	if strings.TrimSpace(req.CustomAlias) != "" {
		// Caso 1: El usuario eligió su propio alias personalizado (ej: "macetas")
		code, err = shortener.SanitizeAlias(req.CustomAlias)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	} else {
		// Caso 2: Automático eficiente (palabra clave de la URL + ID único Base62, ej: "macetas-q0V")
		seqID, err = h.repo.NextID(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo generar el ID único"})
			return
		}
		code = shortener.BuildSmartCode(req.OriginalURL, seqID)
	}

	urlDoc := models.URL{
		SeqID:       seqID,
		Code:        code,
		OriginalURL: req.OriginalURL,
		Clicks:      0,
		CreatedAt:   time.Now().UTC(),
	}

	err = h.repo.Save(ctx, urlDoc)
	if errors.Is(err, repository.ErrCodeAlreadyExists) {
		// Si era un alias manual elegido por el usuario, avisamos que ya está ocupado
		if seqID == 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Ese alias personalizado ya está en uso, probá con otro"})
			return
		}
		// Si justo chocó con un alias manual previo, usamos el código Base62 puro garantizado único
		urlDoc.Code = shortener.Encode(seqID)
		code = urlDoc.Code
		err = h.repo.Save(ctx, urlDoc)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo guardar la URL"})
		return
	}

	c.JSON(http.StatusCreated, models.CreateURLResponse{
		Code:        code,
		ShortURL:    fmt.Sprintf("%s/%s", h.baseURL, code),
		OriginalURL: req.OriginalURL,
	})
}

// RedirectUrl busca el código en MongoDB y redirige a la URL original
// @Summary      Redireccionar
// @Description  Recibe el código o alias corto y redirige al sitio original
// @Tags         urls
// @Produce      json
// @Param        code  path  string  true  "Código o alias de la URL"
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

func isValidHTTPURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
