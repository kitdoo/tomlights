package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	migrate "github.com/xakep666/mongo-migrate"
)

const (
	idxProductsFamilyID             = "idx_products_family_id"
	idxProductsCatalogFamilyHeadPos = "idx_products_published_family_head_category_sort_position"
)

func init() {
	migrate.MustRegister(func(ctx context.Context, db *mongo.Database) error {
		_, err := db.Collection(collectionName).Indexes().CreateMany(ctx, []mongo.IndexModel{
			{
				// Family members lookup; sparse-ish via partial on rows that have one.
				Keys: bson.D{{Key: FieldFamilyID, Value: 1}, {Key: FieldSortPosition, Value: 1}},
				Options: options.Index().
					SetName(idxProductsFamilyID).
					SetPartialFilterExpression(bson.M{FieldFamilyID: bson.M{"$type": "string"}}),
			},
			{
				// Public catalog: published family heads by category and position.
				Keys: bson.D{
					{Key: FieldDeletedAt, Value: 1},
					{Key: FieldPublished, Value: 1},
					{Key: FieldFamilyHead, Value: 1},
					{Key: FieldCategory, Value: 1},
					{Key: FieldSortPosition, Value: 1},
				},
				Options: options.Index().SetName(idxProductsCatalogFamilyHeadPos),
			},
		})
		return err
	}, func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		for _, name := range []string{idxProductsFamilyID, idxProductsCatalogFamilyHeadPos} {
			if err := coll.Indexes().DropOne(ctx, name); err != nil {
				return err
			}
		}
		return nil
	})
}
