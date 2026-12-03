// Package catalogpdf implements the catalogpdf.Service interface: it renders
// the published catalog with internal/pkg/catalogpdf and keeps the result as
// one file, replaced atomically on every generation.
package catalogpdf

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"sync"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/services/svclog"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	slogx "github.com/altessa-s/go-atlas/observability/slog"
	catalogrender "github.com/kitdoo/tomlights/internal/pkg/catalogpdf"
	catalogsvc "github.com/kitdoo/tomlights/internal/services/catalog"
	catalogpdfsvc "github.com/kitdoo/tomlights/internal/services/catalogpdf"
)

var _ catalogpdfsvc.Service = (*Service)(nil)

const (
	fileName = "katalog.pdf"
	// pageSize is the catalog page read per List call.
	pageSize = 100
	// maxPages bounds the List calls of one generation.
	maxPages = 40
	dirPerm  = 0o750
	filePerm = 0o640
)

// uploadPath matches a product image path ("/uploads/<uuid>.<ext>").
var uploadPath = regexp.MustCompile(`^/uploads/([0-9a-f-]{36}\.(?:jpg|png|webp))$`)

// Service is the catalogpdf.Service implementation.
type Service struct {
	catalog    catalogsvc.Service
	uploadsDir string
	dir        string
	now        func() time.Time
	// started is when this process built the Service: a file older than
	// that was made by a previous build, whose texts, images or layout may
	// differ, so the first request after a restart regenerates it.
	started time.Time
	mu      sync.Mutex // one generation at a time
	logger  *slog.Logger
}

// New builds a Service that reads product images from uploadsDir and keeps
// the PDF in dir (created when missing).
func New(catalog catalogsvc.Service, uploadsDir, dir string) (*Service, error) {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return nil, fmt.Errorf("create catalog pdf directory: %w", err)
	}
	return &Service{
		catalog:    catalog,
		uploadsDir: uploadsDir,
		dir:        dir,
		now:        time.Now,
		started:    time.Now(),
		logger:     slog.Default().With(slogx.Module("service:catalogpdf")),
	}, nil
}

func (s *Service) path() string { return filepath.Join(s.dir, fileName) }

func (s *Service) Current(ctx context.Context) (_ *entities.CatalogPDF, err error) {
	defer svclog.OnError(ctx, s.logger, "get catalog pdf", &err)
	s.mu.Lock()
	defer s.mu.Unlock()
	fi, err := os.Stat(s.path())
	if err == nil && fi.ModTime().After(s.started) &&
		catalogrender.EditionStamp(fi.ModTime()) == catalogrender.EditionStamp(s.now()) {
		return s.describe(fi, 0), nil
	}
	return s.generate(ctx)
}

func (s *Service) Generate(ctx context.Context) (_ *entities.CatalogPDF, err error) {
	defer svclog.OnError(ctx, s.logger, "generate catalog pdf", &err)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.generate(ctx)
}

func (s *Service) generate(ctx context.Context) (*entities.CatalogPDF, error) {
	var items []*entities.CatalogItem
	cursor := ""
	for range maxPages {
		page, err := s.catalog.List(ctx, &entities.CatalogList{Pagination: entities.ListPagination{Limit: pageSize, Cursor: cursor}})
		if err != nil {
			return nil, coreerrs.WrapOperation(err, "list catalog")
		}
		items = append(items, page.Items...)
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}

	tmp, err := os.CreateTemp(s.dir, "katalog-*.pdf")
	if err != nil {
		return nil, coreerrs.WrapOperation(err, "create catalog pdf")
	}
	defer func() { _ = os.Remove(tmp.Name()) }() //nolint:errcheck // gone after the rename
	pages, err := catalogrender.Render(catalogrender.Catalog{Items: items, Images: s.image, Now: s.now()}, tmp)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, coreerrs.WrapOperation(err, "render catalog pdf")
	}
	if err = os.Chmod(tmp.Name(), filePerm); err != nil {
		return nil, coreerrs.WrapOperation(err, "chmod catalog pdf")
	}
	if err = os.Rename(tmp.Name(), s.path()); err != nil {
		return nil, coreerrs.WrapOperation(err, "store catalog pdf")
	}
	fi, err := os.Stat(s.path())
	if err != nil {
		return nil, coreerrs.WrapOperation(err, "stat catalog pdf")
	}
	out := s.describe(fi, pages)
	// Decoding the product photos peaks the heap; hand it back to the OS
	// instead of keeping it until the next generation.
	debug.FreeOSMemory()
	s.logger.InfoContext(ctx, "catalog pdf generated", slog.Int("families", len(items)), slog.Int("pages", pages), slog.Int64("bytes", out.Size))
	return out, nil
}

func (s *Service) describe(fi os.FileInfo, pages int) *entities.CatalogPDF {
	return &entities.CatalogPDF{
		Path:        s.path(),
		FileName:    "TOM-lights-katalog-" + catalogrender.EditionStamp(fi.ModTime()) + ".pdf",
		GeneratedAt: fi.ModTime(),
		Size:        fi.Size(),
		Pages:       pages,
	}
}

// image reads a product image from the uploads directory.
func (s *Service) image(path string) ([]byte, error) {
	m := uploadPath.FindStringSubmatch(path)
	if m == nil {
		return nil, fmt.Errorf("not an upload path: %q", path)
	}
	return os.ReadFile(filepath.Join(s.uploadsDir, m[1]))
}
