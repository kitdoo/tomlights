package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	migrate "github.com/xakep666/mongo-migrate"
)

const (
	idxPriceRecordsProductStartsAt = "idx_price_records_product_id_starts_at"
	idxPriceRecordsCursorIDUnique  = "idx_price_records_cursor_id_unique"
)

func init() {
	migrate.MustRegister(func(ctx context.Context, db *mongo.Database) error {
		_, err := db.Collection(collectionName).Indexes().CreateMany(ctx, []mongo.IndexModel{
			{
				Keys:    bson.D{{Key: FieldProductID, Value: 1}, {Key: FieldStartsAt, Value: 1}},
				Options: options.Index().SetName(idxPriceRecordsProductStartsAt),
			},
			{
				Keys:    bson.D{{Key: FieldCursorId, Value: 1}},
				Options: options.Index().SetName(idxPriceRecordsCursorIDUnique).SetUnique(true),
			},
		})
		return err
	}, func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		if err := coll.Indexes().DropOne(ctx, idxPriceRecordsProductStartsAt); err != nil {
			return err
		}
		return coll.Indexes().DropOne(ctx, idxPriceRecordsCursorIDUnique)
	})
}
