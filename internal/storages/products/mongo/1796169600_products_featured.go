package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	migrate "github.com/xakep666/mongo-migrate"
)

// Featured products (already ordered for realized projects) come first in
// the catalog: the lists sort by catalog_order (see catalogOrder) instead of
// sort_position. Rows without the flag are not featured.
const (
	idxProductsCatalogFamilyHeadOrder = "idx_products_published_family_head_category_catalog_order"
	idxProductsPublishedCatOrder      = "idx_products_published_category_catalog_order"
	idxProductsFamilyIDOrder          = "idx_products_family_id_catalog_order"
)

func init() {
	migrate.MustRegister(func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		featured := bson.M{"$ifNull": bson.A{"$" + FieldFeatured, false}}
		if _, err := coll.UpdateMany(ctx, bson.M{}, bson.A{
			bson.M{"$set": bson.M{
				FieldFeatured: featured,
				FieldCatalogOrder: bson.M{"$add": bson.A{
					bson.M{"$toLong": "$" + FieldSortPosition},
					bson.M{"$cond": bson.A{featured, int64(0), notFeaturedOffset}},
				}},
			}},
		}); err != nil {
			return err
		}
		for _, name := range []string{idxProductsCatalogFamilyHeadPos, idxProductsPublishedCatSort, idxProductsFamilyID} {
			if err := coll.Indexes().DropOne(ctx, name); err != nil {
				return err
			}
		}
		_, err := coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
			{
				// Public catalog: published family heads by category, featured first.
				Keys: bson.D{
					{Key: FieldDeletedAt, Value: 1},
					{Key: FieldPublished, Value: 1},
					{Key: FieldFamilyHead, Value: 1},
					{Key: FieldCategory, Value: 1},
					{Key: FieldCatalogOrder, Value: 1},
				},
				Options: options.Index().SetName(idxProductsCatalogFamilyHeadOrder),
			},
			{
				Keys: bson.D{
					{Key: FieldDeletedAt, Value: 1},
					{Key: FieldPublished, Value: 1},
					{Key: FieldCategory, Value: 1},
					{Key: FieldCatalogOrder, Value: 1},
				},
				Options: options.Index().SetName(idxProductsPublishedCatOrder),
			},
			{
				Keys: bson.D{{Key: FieldFamilyID, Value: 1}, {Key: FieldCatalogOrder, Value: 1}},
				Options: options.Index().
					SetName(idxProductsFamilyIDOrder).
					SetPartialFilterExpression(bson.M{FieldFamilyID: bson.M{"$type": "string"}}),
			},
		})
		return err
	}, func(ctx context.Context, db *mongo.Database) error {
		coll := db.Collection(collectionName)
		for _, name := range []string{idxProductsCatalogFamilyHeadOrder, idxProductsPublishedCatOrder, idxProductsFamilyIDOrder} {
			if err := coll.Indexes().DropOne(ctx, name); err != nil {
				return err
			}
		}
		_, err := coll.UpdateMany(ctx, bson.M{}, bson.M{"$unset": bson.M{FieldFeatured: "", FieldCatalogOrder: ""}})
		return err
	})
}
