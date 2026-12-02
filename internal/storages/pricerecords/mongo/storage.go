package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/altessa-s/go-atlas/domain/converter"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/storages/mongoutil"
	"github.com/kitdoo/tomlights/internal/storages/pricerecords"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	datamongo "github.com/altessa-s/go-atlas/data/mongo"
)

const collectionName = "price_records"

const (
	FieldID        = "_id"
	FieldProductID = "product_id"
	FieldKind      = "kind"
	FieldStartsAt  = "starts_at"
	FieldCreatedAt = "created_at"
	FieldUpdatedAt = "updated_at"
	FieldDeletedAt = "deleted_at"
	FieldEtag      = "etag"
	FieldCursorId  = "cursor_id"
)

type model struct {
	ID                 string             `bson:"_id"`
	ProductID          string             `bson:"product_id"`
	Kind               entities.PriceKind `bson:"kind"`
	PriceAmount        int64              `bson:"price_amount"`
	DiscountPercentage int32              `bson:"discount_percentage"`
	StartsAt           time.Time          `bson:"starts_at"`
	EndsAt             *time.Time         `bson:"ends_at"`
	CreatedAt          time.Time          `bson:"created_at,omitonupdate"`
	UpdatedAt          time.Time          `bson:"updated_at"`
	DeletedAt          *time.Time         `bson:"deleted_at,omitonupdate"`
	Etag               string             `bson:"etag"`
	CursorId           bson.ObjectID      `bson:"cursor_id,omitonupdate"`
}

var _ pricerecords.Storage = (*Storage)(nil)

// Storage implements pricerecords.Storage against MongoDB.
type Storage struct {
	db         *datamongo.Mongo
	collection *mongo.Collection
}

// New builds a Storage backed by db's "price_records" collection.
func New(db *datamongo.Mongo) *Storage {
	return &Storage{
		db:         db,
		collection: db.Database().Collection(collectionName),
	}
}

var activeOnly = mongoutil.ActiveOnly

func toEntity(m *model) *entities.PriceRecord {
	return converter.Convert(m, &entities.PriceRecord{})
}

func (s *Storage) Insert(ctx context.Context, r *entities.PriceRecord) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	m := converter.Convert(r, &model{}, converter.WithHandleEmbeddedStructs(true))
	m.CursorId = bson.NewObjectID()
	doc, err := s.db.ConvertToNewDocument(ctx, m)
	if err != nil {
		return coreerrs.WrapOperation(err, "convert price record document")
	}
	if _, err := s.collection.InsertOne(ctx, doc); err != nil {
		return coreerrs.WrapOperation(err, "insert price record")
	}
	return nil
}

func (s *Storage) Get(ctx context.Context, id string) (*entities.PriceRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	var m model
	if err := s.collection.FindOne(ctx, activeOnly(bson.M{FieldID: id})).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errs.ErrPriceRecordNotFound
		}
		return nil, coreerrs.WrapOperation(err, "get price record")
	}
	return toEntity(&m), nil
}

func (s *Storage) Find(ctx context.Context, in *entities.PriceRecordsFind) ([]*entities.PriceRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	if len(in.ProductIDs) == 0 {
		return nil, nil
	}
	filter := activeOnly(bson.M{FieldProductID: bson.M{"$in": in.ProductIDs}})
	if len(in.Kinds) > 0 {
		filter[FieldKind] = bson.M{"$in": in.Kinds}
	}
	if in.StartsBefore != nil {
		filter[FieldStartsAt] = bson.M{"$lte": *in.StartsBefore}
	}
	opts := options.Find().SetSort(bson.D{{Key: FieldStartsAt, Value: 1}, {Key: FieldCreatedAt, Value: 1}})
	cur, err := s.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, coreerrs.WrapOperation(err, "find price records")
	}
	var models []model
	if err := cur.All(ctx, &models); err != nil {
		return nil, coreerrs.WrapOperation(err, "decode price records")
	}
	return coreslices.To(models, func(m model) *entities.PriceRecord { return toEntity(&m) }), nil
}

func (s *Storage) SoftDelete(ctx context.Context, in *entities.SoftDelete) error {
	return mongoutil.SoftDelete(ctx, s.collection, in, nil, errs.ErrPriceRecordNotFound)
}

func (s *Storage) List(ctx context.Context, in *entities.PriceRecordsList) (*entities.List[entities.PriceRecord], error) {
	filter := activeOnly(bson.M{FieldProductID: in.ProductID})
	if len(in.Kinds) > 0 {
		filter[FieldKind] = bson.M{"$in": in.Kinds}
	}
	mongoutil.SetRange(filter, FieldStartsAt, in.StartsAt)
	return mongoutil.List(ctx, s.collection, mongoutil.ListQuery{
		Filter:     filter,
		Sort:       listSortField(in.Sort),
		Pagination: in.Pagination,
		Total:      in.IncludeTotalCount,
	}, toEntity)
}

func listSortField(sort entities.PriceRecordsListSort) string {
	field := FieldCreatedAt
	if sort.Field == entities.PriceRecordsListSortFieldStartsAt {
		field = FieldStartsAt
	}
	return mongoutil.SortField(field, sort.Direction)
}
