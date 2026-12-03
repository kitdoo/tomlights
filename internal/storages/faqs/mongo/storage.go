package mongo

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/altessa-s/go-atlas/domain/converter"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/pkg/searchtext"
	"github.com/kitdoo/tomlights/internal/storages/faqs"
	"github.com/kitdoo/tomlights/internal/storages/mongoutil"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	datamongo "github.com/altessa-s/go-atlas/data/mongo"
)

const collectionName = "faqs"

const (
	FieldID             = "_id"
	FieldSortPosition   = "sort_position"
	FieldQuestionSearch = "question_search"
	FieldCreatedAt      = "created_at"
	FieldDeletedAt      = "deleted_at"
	FieldEtag           = "etag"
	FieldCursorId       = "cursor_id"
)

type model struct {
	ID       string `bson:"_id"`
	Question string `bson:"question"`
	// QuestionSearch is derived on every write: searchtext.Fold(Question).
	QuestionSearch string        `bson:"question_search"`
	Answer         string        `bson:"answer"`
	SortPosition   int32         `bson:"sort_position"`
	CreatedAt      time.Time     `bson:"created_at,omitonupdate"`
	UpdatedAt      time.Time     `bson:"updated_at"`
	DeletedAt      *time.Time    `bson:"deleted_at,omitonupdate"`
	Etag           string        `bson:"etag"`
	CursorId       bson.ObjectID `bson:"cursor_id,omitonupdate"`
}

var _ faqs.Storage = (*Storage)(nil)

// Storage implements faqs.Storage against MongoDB.
type Storage struct {
	db         *datamongo.Mongo
	collection *mongo.Collection
}

// New builds a Storage backed by db's "faqs" collection.
func New(db *datamongo.Mongo) *Storage {
	return &Storage{db: db, collection: db.Database().Collection(collectionName)}
}

var activeOnly = mongoutil.ActiveOnly

func toModel(f *entities.Faq) *model {
	m := converter.Convert(f, &model{})
	m.QuestionSearch = searchtext.Fold(f.Question)
	return m
}

func toEntity(m *model) *entities.Faq { return converter.Convert(m, &entities.Faq{}) }

func (s *Storage) Insert(ctx context.Context, f *entities.Faq) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	m := toModel(f)
	m.CursorId = bson.NewObjectID()
	doc, err := s.db.ConvertToNewDocument(ctx, m)
	if err != nil {
		return coreerrs.WrapOperation(err, "convert faq document")
	}
	if _, err := s.collection.InsertOne(ctx, doc); err != nil {
		return coreerrs.WrapOperation(err, "insert faq")
	}
	return nil
}

func (s *Storage) Get(ctx context.Context, id string) (*entities.Faq, error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	var m model
	if err := s.collection.FindOne(ctx, activeOnly(bson.M{FieldID: id})).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errs.ErrFaqNotFound
		}
		return nil, coreerrs.WrapOperation(err, "get faq")
	}
	return toEntity(&m), nil
}

func (s *Storage) Update(ctx context.Context, f *entities.Faq, oldEtag string) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	update, err := s.db.ConvertToUpdateDocument(ctx, toModel(f))
	if err != nil {
		return coreerrs.WrapOperation(err, "build update document")
	}
	filter := activeOnly(bson.M{FieldID: f.ID})
	if oldEtag != "" {
		filter[FieldEtag] = oldEtag
	}
	res, err := s.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return coreerrs.WrapOperation(err, "update faq")
	}
	if res.MatchedCount == 0 {
		return errs.ErrStaleEntity
	}
	return nil
}

func (s *Storage) SoftDelete(ctx context.Context, in *entities.SoftDelete) error {
	return mongoutil.SoftDelete(ctx, s.collection, in, nil, errs.ErrFaqNotFound)
}

// listFilter: a search query keeps the questions containing every one of
// its folded words.
func listFilter(in *entities.FaqsList) bson.M {
	filter := activeOnly(bson.M{})
	if in.SearchQuery != nil {
		var words bson.A
		for _, w := range searchtext.Words(*in.SearchQuery) {
			words = append(words, bson.M{FieldQuestionSearch: bson.Regex{Pattern: regexp.QuoteMeta(w)}})
		}
		if len(words) > 0 {
			filter["$and"] = words
		}
	}
	return filter
}

func (s *Storage) List(ctx context.Context, in *entities.FaqsList) (*entities.List[entities.Faq], error) {
	return mongoutil.List(ctx, s.collection, mongoutil.ListQuery{
		Filter:     listFilter(in),
		Sort:       listSortField(in.Sort),
		Pagination: in.Pagination,
		Total:      in.IncludeTotalCount,
	}, toEntity)
}

// listSortField: ties fall back to cursor_id, i.e. creation order.
func listSortField(sort entities.FaqsListSort) string {
	field := FieldSortPosition
	if sort.Field == entities.FaqsListSortFieldCreatedAt {
		field = FieldCreatedAt
	}
	return mongoutil.SortField(field, sort.Direction)
}
