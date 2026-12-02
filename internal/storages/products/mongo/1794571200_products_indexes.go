package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	migrate "github.com/xakep666/mongo-migrate"
)

const (
	idxProductsSlugUnique       = "idx_products_slug_unique"
	idxProductsSKUUnique        = "idx_products_sku_unique"
	idxProductsCursorIDUnique   = "idx_products_cursor_id_unique"
	idxProductsPublishedCatSort = "idx_products_published_category_sort_position"
	idxProductsDeletedCreatedAt = "idx_products_deleted_at_created_at"
)

func init() {
	migrate.MustRegister(func(ctx context.Context, db *mongo.Database) error {
		_, err := db.Collection(collectionName).Indexes().CreateMany(ctx, []mongo.IndexModel{
			{
				// Partial on active rows so the slug frees on soft delete.
				Keys: bson.D{{Key: FieldSlug, Value: 1}},
				Options: options.Index().
					SetName(idxProductsSlugUnique).
					SetUnique(true).
					SetPartialFilterExpression(bson.M{FieldDeletedAt: nil}),
			},
			{
				// sku is optional: only string values of active rows take part.
				Keys: bson.D{{Key: FieldSKU, Value: 1}},
				Options: options.Index().
					SetName(idxProductsSKUUnique).
					SetUnique(true).
					SetPartialFilterExpression(bson.M{FieldDeletedAt: nil, FieldSKU: bson.M{"$type": "string"}}),
			},
			{
				Keys:    bson.D{{Key: FieldCursorId, Value: 1}},
				Options: options.Index().SetName(idxProductsCursorIDUnique).SetUnique(true),
			},
			{
				Keys: bson.D{
					{Key: FieldDeletedAt, Value: 1},
					{Key: FieldPublished, Value: 1},
					{Key: FieldCategory, Value: 1},
					{Key: FieldSortPosition, Value: 1},
				},
				Options: options.Index().SetName(idxProductsPublishedCatSort),
			},
			{
				Keys:    bson.D{{Key: FieldDeletedAt, Value: 1}, {Key: FieldCreatedAt, Value: -1}},
				Options: options.Index().SetName(idxProductsDeletedCreatedAt),
			},
		})
		return err
	}, func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		for _, name := range []string{
			idxProductsSlugUnique, idxProductsSKUUnique, idxProductsCursorIDUnique,
			idxProductsPublishedCatSort, idxProductsDeletedCreatedAt,
		} {
			if err := coll.Indexes().DropOne(ctx, name); err != nil {
				return err
			}
		}
		return nil
	})
}
