package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	migrate "github.com/xakep666/mongo-migrate"
)

const (
	idxFaqsCursorIDUnique = "idx_faqs_cursor_id_unique"
	idxFaqsSort           = "idx_faqs_sort_position"
)

func init() {
	migrate.MustRegister(func(ctx context.Context, db *mongo.Database) error {
		_, err := db.Collection(collectionName).Indexes().CreateMany(ctx, []mongo.IndexModel{
			{
				Keys:    bson.D{{Key: FieldCursorId, Value: 1}},
				Options: options.Index().SetName(idxFaqsCursorIDUnique).SetUnique(true),
			},
			{
				// The admin's list: active, in order.
				Keys: bson.D{
					{Key: FieldDeletedAt, Value: 1},
					{Key: FieldSortPosition, Value: 1},
				},
				Options: options.Index().SetName(idxFaqsSort),
			},
		})
		return err
	}, func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		for _, name := range []string{idxFaqsCursorIDUnique, idxFaqsSort} {
			if err := coll.Indexes().DropOne(ctx, name); err != nil {
				return err
			}
		}
		return nil
	})
}
