package models

import "time"

// URL representa el documento guardado en la colección "urls" de MongoDB.
type URL struct {
	SeqID       uint64    `bson:"seq_id" json:"seq_id"`
	Code        string    `bson:"code" json:"code"`
	OriginalURL string    `bson:"original_url" json:"original_url"`
	Clicks      int64     `bson:"clicks" json:"clicks"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
}

// CreateURLRequest estructura para recibir el JSON en POST /api/v1/shorten.
type CreateURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required" example:"https://www.mercadolibre.com.ar/maceta-autorriego-grande"`
}

// CreateURLResponse estructura de respuesta al crear una URL corta.
type CreateURLResponse struct {
	Code        string `json:"code" example:"q0V"`
	ShortURL    string `json:"short_url" example:"http://localhost:8080/q0V"`
	QRURL       string `json:"qr_url" example:"http://localhost:8080/api/v1/qr/q0V"`
	OriginalURL string `json:"original_url" example:"https://www.mercadolibre.com.ar/maceta-autorriego-grande"`
}
