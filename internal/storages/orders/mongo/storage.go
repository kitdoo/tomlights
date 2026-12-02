package mongo

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/altessa-s/go-atlas/domain/converter"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/storages/mongoutil"
	"github.com/kitdoo/tomlights/internal/storages/orders"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	datamongo "github.com/altessa-s/go-atlas/data/mongo"
)

const collectionName = "orders"

// countersCollectionName holds one sequence document per year
// ("orders-2026"), incremented atomically by NextNumber.
const countersCollectionName = "counters"

const (
	FieldID             = "_id"
	FieldNumber         = "number"
	FieldOrderedAt      = "ordered_at"
	FieldStatus         = "status"
	FieldCustomer       = "customer"
	FieldNote           = "note"
	FieldItemsProductID = "items.product_id"
	FieldTotalAmount    = "total_amount"
	FieldCreatedAt      = "created_at"
	FieldUpdatedAt      = "updated_at"
	FieldDeletedAt      = "deleted_at"
	FieldEtag           = "etag"
	FieldCursorId       = "cursor_id"
	fieldSeq            = "seq"
)

type itemModel struct {
	ProductID       string `bson:"product_id"`
	ProductName     string `bson:"product_name"`
	Quantity        int64  `bson:"quantity"`
	UnitPriceAmount int64  `bson:"unit_price_amount"`
	LineTotalAmount int64  `bson:"line_total_amount"`
}

type model struct {
	ID          string               `bson:"_id"`
	Number      string               `bson:"number,omitonupdate"`
	OrderedAt   time.Time            `bson:"ordered_at"`
	Status      entities.OrderStatus `bson:"status"`
	FinishedAt  *time.Time           `bson:"finished_at"`
	Customer    string               `bson:"customer"`
	Items       []itemModel          `bson:"items"`
	TotalAmount int64                `bson:"total_amount"`
	Note        string               `bson:"note"`
	CreatedAt   time.Time            `bson:"created_at,omitonupdate"`
	UpdatedAt   time.Time            `bson:"updated_at"`
	DeletedAt   *time.Time           `bson:"deleted_at,omitonupdate"`
	Etag        string               `bson:"etag"`
	CursorId    bson.ObjectID        `bson:"cursor_id,omitonupdate"`
}

var _ orders.Storage = (*Storage)(nil)

// Storage implements orders.Storage against MongoDB.
type Storage struct {
	db         *datamongo.Mongo
	collection *mongo.Collection
	counters   *mongo.Collection
}

// New builds a Storage backed by db's "orders" and "counters" collections.
func New(db *datamongo.Mongo) *Storage {
	return &Storage{
		db:         db,
		collection: db.Database().Collection(collectionName),
		counters:   db.Database().Collection(countersCollectionName),
	}
}

var activeOnly = mongoutil.ActiveOnly

func toEntity(m *model) *entities.Order {
	o := converter.Convert(m, &entities.Order{}, converter.WithHandleEmbeddedStructs(true))
	if o.Items == nil {
		o.Items = []entities.OrderItem{}
	}
	return o
}

func (s *Storage) NextNumber(ctx context.Context, year int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	var doc struct {
		Seq int64 `bson:"seq"`
	}
	err := s.counters.FindOneAndUpdate(
		ctx,
		bson.M{FieldID: fmt.Sprintf("%s-%d", collectionName, year)},
		bson.M{"$inc": bson.M{fieldSeq: 1}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
	).Decode(&doc)
	if err != nil {
		return "", coreerrs.WrapOperation(err, "increment order number counter")
	}
	return fmt.Sprintf("%d-%04d", year, doc.Seq), nil
}

func (s *Storage) Insert(ctx context.Context, o *entities.Order) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	m := converter.Convert(o, &model{}, converter.WithHandleEmbeddedStructs(true))
	m.CursorId = bson.NewObjectID()
	doc, err := s.db.ConvertToNewDocument(ctx, m)
	if err != nil {
		return coreerrs.WrapOperation(err, "convert order document")
	}
	if _, err := s.collection.InsertOne(ctx, doc); err != nil {
		return coreerrs.WrapOperation(err, "insert order")
	}
	return nil
}

func (s *Storage) Get(ctx context.Context, id string) (*entities.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	var m model
	if err := s.collection.FindOne(ctx, activeOnly(bson.M{FieldID: id})).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errs.ErrOrderNotFound
		}
		return nil, coreerrs.WrapOperation(err, "get order")
	}
	return toEntity(&m), nil
}

func (s *Storage) Update(ctx context.Context, o *entities.Order, oldEtag string) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	update, err := s.db.ConvertToUpdateDocument(ctx, converter.Convert(o, &model{}, converter.WithHandleEmbeddedStructs(true)))
	if err != nil {
		return coreerrs.WrapOperation(err, "build update document")
	}
	filter := activeOnly(bson.M{FieldID: o.ID})
	if oldEtag != "" {
		filter[FieldEtag] = oldEtag
	}
	res, err := s.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return coreerrs.WrapOperation(err, "update order")
	}
	if res.MatchedCount == 0 {
		return errs.ErrStaleEntity
	}
	return nil
}

func (s *Storage) SoftDelete(ctx context.Context, in *entities.SoftDelete) error {
	return mongoutil.SoftDelete(ctx, s.collection, in, nil, errs.ErrOrderNotFound)
}

func listFilter(in *entities.OrdersList) bson.M {
	filter := activeOnly(bson.M{})
	if len(in.Statuses) > 0 {
		filter[FieldStatus] = bson.M{"$in": in.Statuses}
	}
	if len(in.ProductIDs) > 0 {
		filter[FieldItemsProductID] = bson.M{"$in": in.ProductIDs}
	}
	if in.SearchQuery != nil {
		rx := bson.Regex{Pattern: regexp.QuoteMeta(*in.SearchQuery), Options: "i"}
		filter["$or"] = bson.A{bson.M{FieldNumber: rx}, bson.M{FieldCustomer: rx}, bson.M{FieldNote: rx}}
	}
	mongoutil.SetRange(filter, FieldOrderedAt, in.OrderedAt)
	return filter
}

func (s *Storage) List(ctx context.Context, in *entities.OrdersList) (*entities.List[entities.Order], error) {
	return mongoutil.List(ctx, s.collection, mongoutil.ListQuery{
		Filter:     listFilter(in),
		Sort:       listSortField(in.Sort),
		Pagination: in.Pagination,
		Total:      in.IncludeTotalCount,
	}, toEntity)
}

func (s *Storage) SumTotalAmount(ctx context.Context, in *entities.OrdersList) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: listFilter(in)}},
		{{Key: "$group", Value: bson.M{"_id": nil, "sum": bson.M{"$sum": "$" + FieldTotalAmount}}}},
	}
	cur, err := s.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, coreerrs.WrapOperation(err, "sum order totals")
	}
	var rows []struct {
		Sum int64 `bson:"sum"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return 0, coreerrs.WrapOperation(err, "decode order totals")
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0].Sum, nil
}

func listSortField(sort entities.OrdersListSort) string {
	var field string
	switch sort.Field {
	case entities.OrdersListSortFieldOrderedAt:
		field = FieldOrderedAt
	case entities.OrdersListSortFieldCreatedAt:
		field = FieldCreatedAt
	case entities.OrdersListSortFieldNumber:
		field = FieldNumber
	default:
		field = FieldOrderedAt
	}
	return mongoutil.SortField(field, sort.Direction)
}
