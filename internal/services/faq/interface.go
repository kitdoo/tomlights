// Package faq defines the FAQ service interface; the implementation lives
// in the faq subpackage.
package faq

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service manages the frequently asked questions: an internal answer base
// for consulting customers by mail, phone or Instagram (admin only).
type Service interface {
	Create(ctx context.Context, in *entities.FaqCreate) (*entities.Faq, error)
	Get(ctx context.Context, id string) (*entities.Faq, error)
	Update(ctx context.Context, in *entities.FaqUpdate) (*entities.Faq, error)
	Delete(ctx context.Context, in *entities.FaqDelete) error
	List(ctx context.Context, in *entities.FaqsList) (*entities.List[entities.Faq], error)
}
