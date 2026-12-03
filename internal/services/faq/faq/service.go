// Package faq implements the faq.Service interface.
package faq

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/altessa-s/go-atlas/domain/normalizer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/services/svclog"
	"github.com/kitdoo/tomlights/internal/storages/faqs"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
	faqsvc "github.com/kitdoo/tomlights/internal/services/faq"
)

var _ faqsvc.Service = (*Service)(nil)

// Service is the faq.Service implementation.
type Service struct {
	storage faqs.Storage
	logger  *slog.Logger
}

// New builds a Service.
func New(storage faqs.Storage) *Service {
	return &Service{storage: storage, logger: slog.Default().With(slogx.Module("service:faq"))}
}

func validate(f *entities.Faq) error {
	if f.Question == "" {
		return fmt.Errorf("%w: question is required", errs.ErrInvalidArgument)
	}
	if f.Answer == "" {
		return fmt.Errorf("%w: answer is required", errs.ErrInvalidArgument)
	}
	return nil
}

func (s *Service) Create(ctx context.Context, in *entities.FaqCreate) (_ *entities.Faq, err error) {
	defer svclog.OnError(ctx, s.logger, "create faq", &err)
	_ = normalizer.Normalize(in) //nolint:errcheck

	f := in.Merge(entities.FaqNew())
	if err := validate(f); err != nil {
		return nil, err
	}
	if err := s.storage.Insert(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) Get(ctx context.Context, id string) (_ *entities.Faq, err error) {
	defer svclog.OnError(ctx, s.logger, "get faq", &err, slog.String("id", id))
	return s.storage.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, in *entities.FaqUpdate) (_ *entities.Faq, err error) {
	defer svclog.OnError(ctx, s.logger, "update faq", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	f, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if in.Etag != nil && *in.Etag != f.Etag {
		return nil, errs.ErrStaleEntity
	}
	oldEtag := f.Etag
	in.Merge(f)
	if err := validate(f); err != nil {
		return nil, err
	}
	f.BeforeUpdate()
	if err := s.storage.Update(ctx, f, oldEtag); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Service) Delete(ctx context.Context, in *entities.FaqDelete) (err error) {
	defer svclog.OnError(ctx, s.logger, "delete faq", &err, slog.String("id", in.ID))
	_ = normalizer.Normalize(in) //nolint:errcheck

	f, err := s.storage.Get(ctx, in.ID)
	if err != nil {
		return err
	}
	if in.Etag != nil && *in.Etag != f.Etag {
		return errs.ErrStaleEntity
	}
	oldEtag := f.Etag
	now := time.Now().UTC()
	f.DeletedAt = &now
	f.BeforeUpdate()
	return s.storage.SoftDelete(ctx, &entities.SoftDelete{
		ID: f.ID, Etag: oldEtag,
		NewUpdatedAt: now, NewEtag: f.Etag,
	})
}

func (s *Service) List(ctx context.Context, in *entities.FaqsList) (_ *entities.List[entities.Faq], err error) {
	defer svclog.OnError(ctx, s.logger, "list faqs", &err)
	_ = normalizer.Normalize(in) //nolint:errcheck
	return s.storage.List(ctx, in)
}
