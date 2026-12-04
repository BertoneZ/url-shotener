package repository

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/BertoneZ/url-shortener/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// idOffset hace que el primer ID arranque en 100001 ("q0V" en Base62)
// para evitar códigos de un solo carácter como "1" o "2".
const idOffset uint64 = 100000

var (
	ErrURLNotFound       = errors.New("url no encontrada")
	ErrCodeAlreadyExists = errors.New("ese alias ya está en uso")
)

type counterDoc struct {
	ID  string `bson:"_id"`
	Seq uint64 `bson:"seq"`
}

type MongoRepository struct {
	client   *mongo.Client
	urlsColl *mongo.Collection
	cntColl  *mongo.Collection
}

// NewMongoRepository inicializa el cliente de MongoDB sin bloquear el arranque HTTP
// y verifica la conexión e índices en segundo plano.
func NewMongoRepository(ctx context.Context, uri, dbName string) (*MongoRepository, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	db := client.Database(dbName)
	urlsColl := db.Collection("urls")
	cntColl := db.Collection("counters")

	go func() {
		initCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := client.Ping(initCtx, nil); err != nil {
			log.Printf("Aviso: MongoDB tardó en responder al iniciar (se reconectará automáticamente): %v", err)
			return
		}

		indexModel := mongo.IndexModel{
			Keys:    bson.D{{Key: "code", Value: 1}},
			Options: options.Index().SetUnique(true),
		}
		if _, err := urlsColl.Indexes().CreateOne(initCtx, indexModel); err != nil {
			log.Printf("Aviso creando índice en MongoDB: %v", err)
		}
	}()

	return &MongoRepository{
		client:   client,
		urlsColl: urlsColl,
		cntColl:  cntColl,
	}, nil
}

// Close cierra la conexión con MongoDB.
func (r *MongoRepository) Close(ctx context.Context) error {
	return r.client.Disconnect(ctx)
}

// NextID incrementa atómicamente el contador en MongoDB y devuelve un ID único.
func (r *MongoRepository) NextID(ctx context.Context) (uint64, error) {
	filter := bson.M{"_id": "url_id"}
	update := bson.M{"$inc": bson.M{"seq": uint64(1)}}
	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var counter counterDoc
	if err := r.cntColl.FindOneAndUpdate(ctx, filter, update, opts).Decode(&counter); err != nil {
		return 0, err
	}

	return idOffset + counter.Seq, nil
}

// Save guarda un nuevo registro de URL corta en la colección "urls".
func (r *MongoRepository) Save(ctx context.Context, u models.URL) error {
	_, err := r.urlsColl.InsertOne(ctx, u)
	if mongo.IsDuplicateKeyError(err) {
		return ErrCodeAlreadyExists
	}
	return err
}

// FindByCode busca la URL por su código corto e incrementa su contador de clics.
func (r *MongoRepository) FindByCode(ctx context.Context, code string) (*models.URL, error) {
	filter := bson.M{"code": code}
	update := bson.M{"$inc": bson.M{"clicks": int64(1)}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var u models.URL
	err := r.urlsColl.FindOneAndUpdate(ctx, filter, update, opts).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrURLNotFound
	}
	if err != nil {
		return nil, err
	}

	return &u, nil
}

// GetByCode obtiene la información de una URL sin incrementar el contador de clics (para estadísticas).
func (r *MongoRepository) GetByCode(ctx context.Context, code string) (*models.URL, error) {
	var u models.URL
	err := r.urlsColl.FindOne(ctx, bson.M{"code": code}).Decode(&u)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrURLNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
