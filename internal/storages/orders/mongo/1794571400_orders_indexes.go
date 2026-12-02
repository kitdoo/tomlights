package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	migrate "github.com/xakep666/mongo-migrate"
)

const (
	idxOrdersNumberUnique   = "idx_orders_number_unique"
	idxOrdersCursorIDUnique = "idx_orders_cursor_id_unique"
	idxOrdersOrderedAt      = "idx_orders_deleted_at_ordered_at"
	idxOrdersStatus         = "idx_orders_deleted_at_status"
	idxOrdersItemsProductID = "idx_orders_items_product_id"
)

func init() {
	migrate.MustRegister(func(ctx context.Context, db *mongo.Database) error {
		_, err := db.Collection(collectionName).Indexes().CreateMany(ctx, []mongo.IndexModel{
			{
				Keys: bson.D{{Key: FieldNumber, Value: 1}},
				Options: options.Index().
					SetName(idxOrdersNumberUnique).
					SetUnique(true).
					SetPartialFilterExpression(bson.M{FieldDeletedAt: nil}),
			},
			{
				Keys:    bson.D{{Key: FieldCursorId, Value: 1}},
				Options: options.Index().SetName(idxOrdersCursorIDUnique).SetUnique(true),
			},
			{
				Keys:    bson.D{{Key: FieldDeletedAt, Value: 1}, {Key: FieldOrderedAt, Value: -1}},
				Options: options.Index().SetName(idxOrdersOrderedAt),
			},
			{
				Keys:    bson.D{{Key: FieldDeletedAt, Value: 1}, {Key: FieldStatus, Value: 1}},
				Options: options.Index().SetName(idxOrdersStatus),
			},
			{
				Keys:    bson.D{{Key: FieldItemsProductID, Value: 1}},
				Options: options.Index().SetName(idxOrdersItemsProductID),
			},
		})
		return err
	}, func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		for _, name := range []string{
			idxOrdersNumberUnique, idxOrdersCursorIDUnique, idxOrdersOrderedAt, idxOrdersStatus, idxOrdersItemsProductID,
		} {
			if err := coll.Indexes().DropOne(ctx, name); err != nil {
				return err
			}
		}
		return nil
	})
}
