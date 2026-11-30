package models

import "time"

// URL representa el documento guardado en la colección "urls" de MongoDB.
type URL struct {
	SeqID       uint64    `bson:"seq_id,omitempty" json:"seq_id,omitempty"`
	Code        string    `bson:"code" json:"code"`
	OriginalURL string    `bson:"original_url" json:"original_url"`
	Clicks      int64     `bson:"clicks" json:"clicks"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
}

// CreateURLRequest estructura para recibir el JSON en POST /shorten.
type CreateURLRequest struct {
	OriginalURL string `json:"original_url" binding:"required" example:"https://vivero.com/tienda/macetas-de-ceramica"`
	CustomAlias string `json:"custom_alias,omitempty" example:"macetas"`
}

// CreateURLResponse estructura de respuesta al crear una URL corta.
type CreateURLResponse struct {
	Code        string `json:"code" example:"macetas"`
	ShortURL    string `json:"short_url" example:"http://localhost:8080/macetas"`
	OriginalURL string `json:"original_url" example:"https://vivero.com/tienda/macetas-de-ceramica"`
}
