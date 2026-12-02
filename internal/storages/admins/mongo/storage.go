package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/storages/admins"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	datamongo "github.com/altessa-s/go-atlas/data/mongo"
)

const collectionName = "admins"

const (
	FieldID           = "_id"
	FieldPasswordHash = "password_hash"
	FieldUpdatedAt    = "updated_at"
)

// model keys the document by username, so it needs no extra index.
type model struct {
	Username     string    `bson:"_id"`
	PasswordHash string    `bson:"password_hash"`
	UpdatedAt    time.Time `bson:"updated_at"`
}

var _ admins.Storage = (*Storage)(nil)

// Storage implements admins.Storage against MongoDB.
type Storage struct {
	collection *mongo.Collection
}

// New builds a Storage backed by db's "admins" collection.
func New(db *datamongo.Mongo) *Storage {
	return &Storage{collection: db.Database().Collection(collectionName)}
}

func (s *Storage) Get(ctx context.Context, username string) (*entities.AdminCredentials, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	var m model
	if err := s.collection.FindOne(ctx, bson.M{FieldID: username}).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errs.ErrAdminNotFound
		}
		return nil, coreerrs.WrapOperation(err, "get admin")
	}
	return &entities.AdminCredentials{Username: m.Username, PasswordHash: m.PasswordHash, UpdatedAt: m.UpdatedAt}, nil
}

func (s *Storage) Upsert(ctx context.Context, c *entities.AdminCredentials) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	_, err := s.collection.UpdateOne(ctx,
		bson.M{FieldID: c.Username},
		bson.M{"$set": bson.M{FieldPasswordHash: c.PasswordHash, FieldUpdatedAt: c.UpdatedAt}},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return coreerrs.WrapOperation(err, "upsert admin")
	}
	return nil
}
