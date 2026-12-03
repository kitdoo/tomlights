// Package faqs defines the Faq storage interface; the MongoDB
// implementation lives in the mongo subpackage.
package faqs

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Storage persists FAQ entries. All reads filter out soft-deleted rows.
type Storage interface {
	Insert(ctx context.Context, f *entities.Faq) error
	Get(ctx context.Context, id string) (*entities.Faq, error)
	List(ctx context.Context, in *entities.FaqsList) (*entities.List[entities.Faq], error)
	// Update writes f, guarding on oldEtag when non-empty.
	Update(ctx context.Context, f *entities.Faq, oldEtag string) error
	SoftDelete(ctx context.Context, in *entities.SoftDelete) error
}
