package mongo

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/altessa-s/go-atlas/domain/converter"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/storages/mongoutil"
	"github.com/kitdoo/tomlights/internal/storages/products"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	datamongo "github.com/altessa-s/go-atlas/data/mongo"
)

const collectionName = "products"

const (
	FieldID           = "_id"
	FieldSlug         = "slug"
	FieldSKU          = "sku"
	FieldName         = "name"
	FieldCategory     = "category"
	FieldSystem       = "system"
	FieldType         = "type"
	FieldModel        = "model"
	FieldDetails      = "details"
	FieldPublished    = "published"
	FieldSortPosition = "sort_position"
	FieldFeatured     = "featured"
	FieldCatalogOrder = "catalog_order"
	FieldCreatedAt    = "created_at"
	FieldUpdatedAt    = "updated_at"
	FieldDeletedAt    = "deleted_at"
	FieldEtag         = "etag"
	FieldCursorId     = "cursor_id"
	FieldFamilyID     = "family_id"
	FieldFamilyHead   = "family_head"
)

type imageModel struct {
	Path string `bson:"path"`
	Alt  string `bson:"alt"`
}

type detailModel struct {
	Label string `bson:"label"`
	Value string `bson:"value"`
}

type model struct {
	ID               string                   `bson:"_id"`
	Slug             string                   `bson:"slug"`
	SKU              *string                  `bson:"sku"`
	Name             string                   `bson:"name"`
	ShortDescription string                   `bson:"short_description"`
	Category         entities.ProductCategory `bson:"category"`
	System           entities.ProductSystem   `bson:"system"`
	Type             entities.ProductType     `bson:"type"`
	Model            string                   `bson:"model"`
	Images           []imageModel             `bson:"images"`
	Details          []detailModel            `bson:"details"`
	PriceOnRequest   bool                     `bson:"price_on_request"`
	Published        bool                     `bson:"published"`
	SortPosition     int32                    `bson:"sort_position"`
	Featured         bool                     `bson:"featured"`
	CatalogOrder     int64                    `bson:"catalog_order"` // derived, see catalogOrder
	FamilyID         *string                  `bson:"family_id"`
	VariantAxes      []string                 `bson:"variant_axes"`
	FamilyHead       bool                     `bson:"family_head"`
	CreatedAt        time.Time                `bson:"created_at,omitonupdate"`
	UpdatedAt        time.Time                `bson:"updated_at"`
	DeletedAt        *time.Time               `bson:"deleted_at,omitonupdate"`
	Etag             string                   `bson:"etag"`
	CursorId         bson.ObjectID            `bson:"cursor_id,omitonupdate"`
}

var _ products.Storage = (*Storage)(nil)

// Storage implements products.Storage against MongoDB.
type Storage struct {
	db         *datamongo.Mongo
	collection *mongo.Collection
}

// New builds a Storage backed by db's "products" collection.
func New(db *datamongo.Mongo) *Storage {
	return &Storage{
		db:         db,
		collection: db.Database().Collection(collectionName),
	}
}

var activeOnly = mongoutil.ActiveOnly

func classifyDuplicate(err error) error {
	isDup, fields := datamongo.IsErrorDuplicate(err)
	if !isDup || fields == nil {
		return nil
	}
	switch {
	case fields.Contains(FieldSlug):
		return errs.ErrProductSlugConflict
	case fields.Contains(FieldSKU):
		return errs.ErrProductSKUConflict
	default:
		return nil
	}
}

// catalogOrder is the list sort key, stored on every write: featured
// products before all others, each group by sort position. One field,
// because cursor pagination sorts by a single field; ties fall back to
// cursor_id, i.e. creation order (oldest first).
func catalogOrder(featured bool, sortPosition int32) int64 {
	order := int64(sortPosition)
	if !featured {
		order += notFeaturedOffset
	}
	return order
}

// notFeaturedOffset puts every product that is not featured after all
// featured ones: it exceeds any int32 sort position.
const notFeaturedOffset int64 = 1 << 32

func toModel(p *entities.Product, opts ...converter.Option) *model {
	m := converter.Convert(p, &model{}, opts...)
	m.CatalogOrder = catalogOrder(p.Featured, p.SortPosition)
	return m
}

func toEntity(m *model) *entities.Product {
	p := converter.Convert(m, &entities.Product{})
	if p.Images == nil {
		p.Images = []entities.ProductImage{}
	}
	if p.Details == nil {
		p.Details = []entities.ProductDetail{}
	}
	if p.VariantAxes == nil {
		p.VariantAxes = []string{}
	}
	return p
}

func (s *Storage) Insert(ctx context.Context, p *entities.Product) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	m := toModel(p, converter.WithHandleEmbeddedStructs(true))
	m.CursorId = bson.NewObjectID()
	doc, err := s.db.ConvertToNewDocument(ctx, m)
	if err != nil {
		return coreerrs.WrapOperation(err, "convert product document")
	}
	if _, err := s.collection.InsertOne(ctx, doc); err != nil {
		if dupErr := classifyDuplicate(err); dupErr != nil {
			return dupErr
		}
		return coreerrs.WrapOperation(err, "insert product")
	}
	return nil
}

func (s *Storage) Get(ctx context.Context, id string) (*entities.Product, error) {
	return s.findOne(ctx, activeOnly(bson.M{FieldID: id}))
}

func (s *Storage) GetBatch(ctx context.Context, ids []string) ([]*entities.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	cur, err := s.collection.Find(ctx, activeOnly(bson.M{FieldID: bson.M{"$in": ids}}))
	if err != nil {
		return nil, coreerrs.WrapOperation(err, "get products batch")
	}
	var models []model
	if err := cur.All(ctx, &models); err != nil {
		return nil, coreerrs.WrapOperation(err, "decode products batch")
	}
	return coreslices.To(models, func(m model) *entities.Product { return toEntity(&m) }), nil
}

func (s *Storage) GetIncludingDeleted(ctx context.Context, id string) (*entities.Product, error) {
	return s.findOne(ctx, bson.M{FieldID: id})
}

func (s *Storage) findOne(ctx context.Context, filter bson.M) (*entities.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	var m model
	if err := s.collection.FindOne(ctx, filter).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errs.ErrProductNotFound
		}
		return nil, coreerrs.WrapOperation(err, "get product")
	}
	return toEntity(&m), nil
}

func (s *Storage) Update(ctx context.Context, p *entities.Product, oldEtag string) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	update, err := s.db.ConvertToUpdateDocument(ctx, toModel(p))
	if err != nil {
		return coreerrs.WrapOperation(err, "build update document")
	}
	filter := activeOnly(bson.M{FieldID: p.ID})
	if oldEtag != "" {
		filter[FieldEtag] = oldEtag
	}
	res, err := s.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		if dupErr := classifyDuplicate(err); dupErr != nil {
			return dupErr
		}
		return coreerrs.WrapOperation(err, "update product")
	}
	if res.MatchedCount == 0 {
		return errs.ErrStaleEntity
	}
	return nil
}

func (s *Storage) SoftDelete(ctx context.Context, in *entities.ProductSoftDelete) error {
	var extra bson.M
	if in.NewSKU != nil {
		extra = bson.M{FieldSKU: *in.NewSKU}
	}
	return mongoutil.SoftDelete(ctx, s.collection, &in.SoftDelete, extra, errs.ErrProductNotFound)
}

func (s *Storage) SetFamilyHead(ctx context.Context, familyID, headID string) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	// Pipeline update: family_head = (_id == headID) for every active member.
	// A derived flag, so etag and updated_at stay untouched.
	_, err := s.collection.UpdateMany(ctx,
		activeOnly(bson.M{FieldFamilyID: familyID}),
		bson.A{bson.M{"$set": bson.M{FieldFamilyHead: bson.M{"$eq": bson.A{"$" + FieldID, headID}}}}},
	)
	if err != nil {
		return coreerrs.WrapOperation(err, "set product family head")
	}
	return nil
}

func (s *Storage) SKUExists(ctx context.Context, code string) (bool, error) {
	return s.exists(ctx, activeOnly(bson.M{FieldSKU: code}), "check product sku")
}

func (s *Storage) SlugExists(ctx context.Context, slug, excludeID string) (bool, error) {
	filter := activeOnly(bson.M{FieldSlug: slug})
	if excludeID != "" {
		filter[FieldID] = bson.M{"$ne": excludeID}
	}
	return s.exists(ctx, filter, "check product slug")
}

func (s *Storage) exists(ctx context.Context, filter bson.M, op string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	count, err := s.collection.CountDocuments(ctx, filter, options.Count().SetLimit(1))
	if err != nil {
		return false, coreerrs.WrapOperation(err, op)
	}
	return count > 0, nil
}

func (s *Storage) List(ctx context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error) {
	filter := activeOnly(bson.M{})
	if len(in.Categories) > 0 {
		filter[FieldCategory] = bson.M{"$in": in.Categories}
	}
	if in.Published != nil {
		filter[FieldPublished] = *in.Published
	}
	if in.SearchQuery != nil {
		rx := bson.Regex{Pattern: regexp.QuoteMeta(*in.SearchQuery), Options: "i"}
		filter["$or"] = bson.A{bson.M{FieldName: rx}, bson.M{FieldSKU: rx}}
	}
	mongoutil.SetRange(filter, FieldCreatedAt, in.CreatedAt)
	if len(in.FamilyIDs) > 0 {
		filter[FieldFamilyID] = bson.M{"$in": in.FamilyIDs}
	}
	if len(in.SKUs) > 0 {
		filter[FieldSKU] = bson.M{"$in": in.SKUs}
	}
	if in.FamilyHeadsOnly {
		// Rows written before families existed have no family_head: heads.
		filter[FieldFamilyHead] = bson.M{"$ne": false}
	}
	return mongoutil.List(ctx, s.collection, mongoutil.ListQuery{
		Filter:     filter,
		Sort:       listSortField(in.Sort),
		Pagination: in.Pagination,
		Total:      in.IncludeTotalCount,
	}, toEntity)
}

func listSortField(sort entities.ProductsListSort) string {
	var field string
	switch sort.Field {
	case entities.ProductsListSortFieldSortPosition:
		field = FieldCatalogOrder
	case entities.ProductsListSortFieldCreatedAt:
		field = FieldCreatedAt
	case entities.ProductsListSortFieldName:
		field = FieldName
	default:
		field = FieldCatalogOrder
	}
	return mongoutil.SortField(field, sort.Direction)
}
