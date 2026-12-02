// Package mongoutil holds the query patterns every MongoDB storage repeats:
// the active-row filter, inclusive time ranges, OCC soft delete, and cursor
// pagination over go-atlas' datamongo.ListCursor.
package mongoutil

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"

	coreslices "github.com/altessa-s/go-atlas/core/collections/slices"
	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	datamongo "github.com/altessa-s/go-atlas/data/mongo"
)

// Field names shared by every soft-deletable collection.
const (
	FieldDeletedAt = "deleted_at"
	FieldUpdatedAt = "updated_at"
	FieldEtag      = "etag"
)

// ActiveOnly restricts filter to rows that are not soft-deleted
// (deleted_at null), matching the partial indexes, and returns it.
func ActiveOnly(filter bson.M) bson.M {
	filter[FieldDeletedAt] = nil
	return filter
}

// SetRange adds an inclusive [From, To] condition on field; a nil period or
// one with neither bound leaves filter unchanged.
func SetRange(filter bson.M, field string, period *entities.PeriodFilter) {
	if period == nil {
		return
	}
	rng := bson.M{}
	if period.From != nil {
		rng["$gte"] = *period.From
	}
	if period.To != nil {
		rng["$lte"] = *period.To
	}
	if len(rng) > 0 {
		filter[field] = rng
	}
}

// SoftDelete stamps deleted_at, updated_at and etag (plus extraSet) on one
// active row with a targeted $set, guarded by in.Etag when non-empty. A miss
// is errs.ErrStaleEntity under an etag guard, notFound otherwise.
func SoftDelete(ctx context.Context, coll *mongo.Collection, in *entities.SoftDelete, extraSet bson.M, notFound error) error {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	filter := ActiveOnly(bson.M{"_id": in.ID})
	if in.Etag != "" {
		filter[FieldEtag] = in.Etag
	}
	set := bson.M{
		FieldDeletedAt: in.NewUpdatedAt,
		FieldUpdatedAt: in.NewUpdatedAt,
		FieldEtag:      in.NewEtag,
	}
	for k, v := range extraSet {
		set[k] = v
	}
	res, err := coll.UpdateOne(ctx, filter, bson.M{"$set": set})
	if err != nil {
		return coreerrs.WrapOperation(err, "soft delete "+coll.Name())
	}
	if res.MatchedCount == 0 {
		if in.Etag != "" {
			return errs.ErrStaleEntity
		}
		return notFound
	}
	return nil
}

// ListQuery is one cursor-paginated List call.
type ListQuery struct {
	Filter     bson.M
	Sort       string // datamongo sort string, "-field" for descending
	Pagination entities.ListPagination
	Total      bool
}

// List runs q over coll with datamongo.ListCursor, converting each document
// with toEntity. Every cursor validation failure becomes
// errs.ErrInvalidListCursor.
func List[M, E any](ctx context.Context, coll *mongo.Collection, q ListQuery, toEntity func(*M) *E) (*entities.List[E], error) {
	ctx, cancel := context.WithTimeout(ctx, datamongo.DefaultQueryTimeout)
	defer cancel()

	limit := q.Pagination.Limit
	if limit <= 0 {
		limit = datamongo.DefaultListLimit
	}
	opts := []datamongo.ListCursorOption{
		datamongo.WithListCursorFilter(q.Filter),
		datamongo.WithListCursorSort(q.Sort),
		datamongo.WithListCursorLimit(limit),
		datamongo.WithListCursorTotal(q.Total),
	}
	if q.Pagination.Cursor != "" {
		opts = append(opts, datamongo.WithListCursorCursor(q.Pagination.Cursor))
	}

	result, err := datamongo.ListCursor[M](ctx, coll, opts...)
	if err != nil {
		if errors.Is(err, datamongo.ErrInvalidCursor) ||
			errors.Is(err, datamongo.ErrCursorChecksumMismatch) ||
			errors.Is(err, datamongo.ErrCursorFilterMismatch) {
			return nil, errs.ErrInvalidListCursor
		}
		return nil, coreerrs.WrapOperation(err, "list "+coll.Name())
	}

	out := &entities.List[E]{
		Items: coreslices.To(result.Items, func(m M) *E { return toEntity(&m) }),
		Total: result.Total,
	}
	if result.NextCursor != nil {
		out.NextCursor = *result.NextCursor
	}
	return out, nil
}

// SortField prefixes field with "-" for a descending sort.
func SortField(field string, dir entities.SortDirection) string {
	if dir == entities.SortDirectionDesc {
		return "-" + field
	}
	return field
}
