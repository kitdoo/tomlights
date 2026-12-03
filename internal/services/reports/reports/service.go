// Package reports implements the reports.Service interface over the order
// and catalog services.
package reports

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/services/svclog"

	coreerrs "github.com/altessa-s/go-atlas/core/errors"
	slogx "github.com/altessa-s/go-atlas/observability/slog"
	catalogrender "github.com/kitdoo/tomlights/internal/pkg/catalogpdf"
	render "github.com/kitdoo/tomlights/internal/pkg/reports"
	catalogsvc "github.com/kitdoo/tomlights/internal/services/catalog"
	ordersvc "github.com/kitdoo/tomlights/internal/services/order"
	reportssvc "github.com/kitdoo/tomlights/internal/services/reports"
)

var _ reportssvc.Service = (*Service)(nil)

const (
	// pageSize is the page read per List call; maxPages bounds the calls.
	pageSize = 500
	maxPages = 200
)

// uploadPath matches a product image path ("/uploads/<uuid>.<ext>").
var uploadPath = regexp.MustCompile(`^/uploads/([0-9a-f-]{36}\.(?:jpg|png|webp))$`)

// Service is the reports.Service implementation.
type Service struct {
	orders     ordersvc.Service
	catalog    catalogsvc.Service
	products   reportssvc.ProductGetter
	uploadsDir string
	now        func() time.Time
	// tags serializes price tag documents: decoding the photos is the
	// memory peak, so two downloads never decode at the same time.
	tags   sync.Mutex
	logger *slog.Logger
}

// New builds a Service reading product photos from uploadsDir.
func New(orders ordersvc.Service, catalog catalogsvc.Service, products reportssvc.ProductGetter, uploadsDir string) *Service {
	return &Service{
		orders:     orders,
		catalog:    catalog,
		products:   products,
		uploadsDir: uploadsDir,
		now:        time.Now,
		logger:     slog.Default().With(slogx.Module("service:reports")),
	}
}

func (s *Service) OrdersXLSX(ctx context.Context, filter *entities.OrdersList, w io.Writer) (err error) {
	defer svclog.OnError(ctx, s.logger, "orders xlsx", &err)
	in := *filter
	in.Sort = entities.OrdersListSort{Field: entities.OrdersListSortFieldOrderedAt, Direction: entities.SortDirectionDesc}
	in.IncludeTotalCount = false
	in.Pagination = entities.ListPagination{Limit: pageSize}

	var orders []*entities.Order
	var sum int64
	for range maxPages {
		page, err := s.orders.List(ctx, &in)
		if err != nil {
			return coreerrs.WrapOperation(err, "list orders")
		}
		orders = append(orders, page.Items...)
		sum = page.SumTotalAmount
		if in.Pagination.Cursor = page.NextCursor; in.Pagination.Cursor == "" {
			break
		}
	}
	return render.OrdersXLSX(w, orders, sum)
}

func (s *Service) PriceTagsDOCX(ctx context.Context, w io.Writer) (err error) {
	defer svclog.OnError(ctx, s.logger, "price tags docx", &err)
	var items []*entities.CatalogItem
	cursor := ""
	for range maxPages {
		page, listErr := s.catalog.List(ctx, &entities.CatalogList{Pagination: entities.ListPagination{Limit: pageSize, Cursor: cursor}})
		if listErr != nil {
			return coreerrs.WrapOperation(listErr, "list catalog")
		}
		items = append(items, page.Items...)
		if cursor = page.NextCursor; cursor == "" {
			break
		}
	}

	s.tags.Lock()
	defer s.tags.Unlock()
	// One photo is decoded at a time; give the peak back to the OS after.
	defer debug.FreeOSMemory()
	titles, err := catalogrender.CategoryTitles()
	if err != nil {
		return err
	}
	cats := render.PriceTagCategories(items, catalogrender.Categories, titles)
	company := strings.ToUpper(catalogrender.SiteContacts.Company)
	return render.PriceTagsDOCX(w, cats, company, s.now(), func(path string) []byte {
		data, err := s.image(path)
		if err != nil {
			return nil // a tag without its photo is still a tag
		}
		img, err := render.TagImage(data)
		if err != nil {
			s.logger.WarnContext(ctx, "price tag photo", slog.String("path", path), slogx.Error(err))
			return nil
		}
		return img
	})
}

func (s *Service) WarrantyDOCX(ctx context.Context, orderID string, w io.Writer) (_ string, err error) {
	defer svclog.OnError(ctx, s.logger, "warranty docx", &err, slog.String("id", orderID))
	o, err := s.orders.Get(ctx, orderID)
	if err != nil {
		return "", err
	}
	ct := catalogrender.SiteContacts
	wr := render.Warranty{
		Number:    o.Number,
		OrderedAt: o.OrderedAt,
		Customer:  o.Customer,
		Seller: render.WarrantySeller{
			Company: ct.Company, Address: ct.Address, Phone: ct.Phone, Email: ct.Email, Website: ct.Website,
			PIB: catalogrender.CompanyLegal.PIB, MB: catalogrender.CompanyLegal.MB,
		},
	}
	for _, it := range o.Items {
		item := render.WarrantyItem{Name: it.ProductName, Quantity: it.Quantity}
		// A product deleted since the sale keeps its line, without a SKU.
		if p, err := s.products.Get(ctx, it.ProductID); err == nil && p.SKU != nil {
			item.SKU = *p.SKU
		}
		wr.Items = append(wr.Items, item)
	}
	return o.Number, render.WarrantyDOCX(w, wr)
}

// image reads a product photo from the uploads directory.
func (s *Service) image(path string) ([]byte, error) {
	m := uploadPath.FindStringSubmatch(path)
	if m == nil {
		return nil, os.ErrNotExist
	}
	return os.ReadFile(filepath.Join(s.uploadsDir, m[1]))
}
