package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/BertoneZ/url-shortener/internal/handler"
	"github.com/BertoneZ/url-shortener/internal/repository"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/BertoneZ/url-shortener/docs"
)

// @title           URL Shortener API
// @version         1.0
// @description     Servicio de acortamiento de URLs en Go con slugs personalizados, detección automática de tema y MongoDB.
// @host            localhost:8080
// @BasePath        /
func main() {
	loadDotEnv(".env")

	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")
	mongoDB := getEnv("MONGO_DB", "url_shortener")
	port := getEnv("PORT", "8080")
	baseURL := getEnv("BASE_URL", fmt.Sprintf("http://localhost:%s", port))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo, err := repository.NewMongoRepository(ctx, mongoURI, mongoDB)
	if err != nil {
		log.Fatalf("Error conectando a MongoDB (%s): %v", mongoURI, err)
	}
	defer func() {
		_ = repo.Close(context.Background())
	}()

	urlHandler := handler.NewURLHandler(repo, baseURL)
	r := setupRouter(urlHandler)

	log.Printf("Servidor corriendo en http://localhost:%s (Swagger en /swagger/index.html)", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

func setupRouter(urlHandler *handler.URLHandler) *gin.Engine {
	r := gin.Default()

	// Documentación Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Rutas de API para crear URLs
	v1 := r.Group("/api/v1")
	{
		v1.POST("/shorten", urlHandler.ShortenUrl)
		v1.GET("/:code", urlHandler.RedirectUrl) // Compatibilidad con enlaces anteriores
	}

	// Ruta limpia en la raíz (ej: http://localhost:8080/macetas o /macetas-q0V)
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
