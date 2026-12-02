// Package pricerecords defines the PriceRecord storage interface; the
// MongoDB implementation lives in the mongo subpackage.
package pricerecords

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Storage persists price records. Records are never updated; all reads
// filter out soft-deleted (canceled) rows.
type Storage interface {
	Insert(ctx context.Context, r *entities.PriceRecord) error
	Get(ctx context.Context, id string) (*entities.PriceRecord, error)
	List(ctx context.Context, in *entities.PriceRecordsList) (*entities.List[entities.PriceRecord], error)
	// Find returns every matching active record, unpaginated, ordered by
	// starts_at then created_at ascending.
	Find(ctx context.Context, in *entities.PriceRecordsFind) ([]*entities.PriceRecord, error)
	// SoftDelete cancels a record; the caller supplies the new timestamp and
	// etag, so this method generates nothing.
	SoftDelete(ctx context.Context, in *entities.SoftDelete) error
}
