package main

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/BertoneZ/url-shortener/internal/handler"
	"github.com/BertoneZ/url-shortener/internal/repository"
	"github.com/BertoneZ/url-shortener/web"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/BertoneZ/url-shortener/docs"
)

// @title           URL Shortener API
// @version         1.0
// @description     Servicio de acortamiento de URLs en Go con IDs únicos Base62 y MongoDB.
// @BasePath        /
func main() {
	loadDotEnv(".env")

	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	mongoDB := getEnv("MONGO_DB", "url_shortener")
	port := getEnv("PORT", "8080")
	baseURL := os.Getenv("BASE_URL") // Si está vacío, se detecta automáticamente desde el host/HTTPS actual

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	repo, err := repository.NewMongoRepository(ctx, mongoURI, mongoDB)
	if err != nil {
		log.Fatalf("Error conectando a MongoDB: %v", err)
	}
	defer func() {
		_ = repo.Close(context.Background())
	}()

	urlHandler := handler.NewURLHandler(repo, baseURL)
	r := setupRouter(urlHandler)

	log.Printf("Servidor corriendo en http://localhost:%s (Web en / | Swagger en /swagger/index.html)", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

func setupRouter(urlHandler *handler.URLHandler) *gin.Engine {
	r := gin.Default()

	// Frontend Web (embebido dentro del binario de Go)
	r.GET("/", func(c *gin.Context) {
		data, err := web.Files.ReadFile("index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "Error cargando la página")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
	r.StaticFS("/static", http.FS(web.Files))

	// Healthcheck para Render y cron-job.org
	r.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})
	r.HEAD("/health", func(c *gin.Context) {
		c.Header("Content-Length", "0")
		c.Status(http.StatusOK)
		c.Writer.WriteHeaderNow()
	})

	// Documentación Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Rutas de API
	v1 := r.Group("/api/v1")
	{
		v1.POST("/shorten", urlHandler.ShortenUrl)
		v1.GET("/qr/:code", urlHandler.GetURLQR)
		v1.GET("/stats/:code", urlHandler.GetURLStats)
		v1.GET("/:code", urlHandler.RedirectUrl)
	}

	// Ruta limpia en la raíz (ej: https://tudominio.com/macetas)
	r.GET("/:code", urlHandler.RedirectUrl)

	return r
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// loadDotEnv carga variables desde un archivo .env si existe, sin pisar variables ya definidas en el entorno.
func loadDotEnv(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
