package fx

import (
	"path/filepath"

	"go.uber.org/fx"

	"github.com/altessa-s/go-atlas/core/runtime/appinfo"

	"github.com/kitdoo/tomlights/internal/pkg/appconfig"
	"github.com/kitdoo/tomlights/internal/pkg/mailer"
	"github.com/kitdoo/tomlights/internal/services/auth"
	"github.com/kitdoo/tomlights/internal/services/catalog"
	"github.com/kitdoo/tomlights/internal/services/catalogpdf"
	"github.com/kitdoo/tomlights/internal/services/faq"
	"github.com/kitdoo/tomlights/internal/services/inquiry"
	"github.com/kitdoo/tomlights/internal/services/order"
	"github.com/kitdoo/tomlights/internal/services/price"
	"github.com/kitdoo/tomlights/internal/services/product"
	"github.com/kitdoo/tomlights/internal/services/reports"
	"github.com/kitdoo/tomlights/internal/storages/admins"
	"github.com/kitdoo/tomlights/internal/storages/faqs"
	"github.com/kitdoo/tomlights/internal/storages/orders"
	"github.com/kitdoo/tomlights/internal/storages/pricerecords"
	"github.com/kitdoo/tomlights/internal/storages/products"
	"github.com/kitdoo/tomlights/internal/transports/http/uploads"

	httpserver "github.com/altessa-s/go-atlas/transport/http/server"
	mailerservice "github.com/kitdoo/tomlights/internal/pkg/mailer/mailer"
	resendservice "github.com/kitdoo/tomlights/internal/pkg/mailer/resend"
	authservice "github.com/kitdoo/tomlights/internal/services/auth/auth"
	catalogservice "github.com/kitdoo/tomlights/internal/services/catalog/catalog"
	catalogpdfservice "github.com/kitdoo/tomlights/internal/services/catalogpdf/catalogpdf"
	faqservice "github.com/kitdoo/tomlights/internal/services/faq/faq"
	inquiryservice "github.com/kitdoo/tomlights/internal/services/inquiry/inquiry"
	orderservice "github.com/kitdoo/tomlights/internal/services/order/order"
	priceservice "github.com/kitdoo/tomlights/internal/services/price/price"
	productservice "github.com/kitdoo/tomlights/internal/services/product/product"
	reportsservice "github.com/kitdoo/tomlights/internal/services/reports/reports"
	adminsmongo "github.com/kitdoo/tomlights/internal/storages/admins/mongo"
	faqsmongo "github.com/kitdoo/tomlights/internal/storages/faqs/mongo"
	ordersmongo "github.com/kitdoo/tomlights/internal/storages/orders/mongo"
	pricerecordsmongo "github.com/kitdoo/tomlights/internal/storages/pricerecords/mongo"
	productsmongo "github.com/kitdoo/tomlights/internal/storages/products/mongo"
	authhandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/auth"
	cataloghandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/catalog"
	faqhandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/faq"
	inquiryhandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/inquiry"
	orderhandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/order"
	pricehandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/price"
	producthandler "github.com/kitdoo/tomlights/internal/transports/grpc/handlers/product"
	catalogpdfhandler "github.com/kitdoo/tomlights/internal/transports/http/catalogpdf"
	reportshandler "github.com/kitdoo/tomlights/internal/transports/http/reports"
)

// ServicesModule wires the domain layer: storage, service, and gRPC handler
// per aggregate, plus the uploads, catalog-PDF and reports HTTP handlers and the
// email sender.
func ServicesModule() fx.Option {
	return fx.Module("services",
		fx.Provide(fx.Annotate(productsmongo.New, fx.As(new(products.Storage)))),
		fx.Provide(fx.Annotate(productservice.New, fx.As(new(product.Service)))),
		fx.Provide(AsGRPCHandler(producthandler.New)),

		fx.Provide(fx.Annotate(pricerecordsmongo.New, fx.As(new(pricerecords.Storage)))),
		fx.Provide(fx.Annotate(newPriceService, fx.As(new(price.Service)))),
		fx.Provide(AsGRPCHandler(pricehandler.New)),

		fx.Provide(fx.Annotate(ordersmongo.New, fx.As(new(orders.Storage)))),
		fx.Provide(fx.Annotate(newOrderService, fx.As(new(order.Service)))),
		fx.Provide(AsGRPCHandler(orderhandler.New)),

		fx.Provide(fx.Annotate(faqsmongo.New, fx.As(new(faqs.Storage)))),
		fx.Provide(fx.Annotate(faqservice.New, fx.As(new(faq.Service)))),
		fx.Provide(AsGRPCHandler(faqhandler.New)),

		fx.Provide(fx.Annotate(newCatalogService, fx.As(new(catalog.Service)))),
		fx.Provide(AsGRPCHandler(cataloghandler.New)),

		fx.Provide(fx.Annotate(adminsmongo.New, fx.As(new(admins.Storage)))),
		fx.Provide(fx.Annotate(newAuthService, fx.As(new(auth.Service)))),
		fx.Provide(AsGRPCHandler(authhandler.New)),

		fx.Provide(newUploadsHandler),
		fx.Invoke(registerUploadsHandler),

		fx.Provide(fx.Annotate(newCatalogPDFService, fx.As(new(catalogpdf.Service)))),
		fx.Provide(newCatalogPDFHandler),
		fx.Invoke(registerCatalogPDFHandler),

		fx.Provide(fx.Annotate(newReportsService, fx.As(new(reports.Service)))),
		fx.Provide(newReportsHandler),
		fx.Invoke(registerReportsHandler),

		fx.Provide(fx.Annotate(newMailerService, fx.As(new(mailer.Service)))),

		fx.Provide(fx.Annotate(newInquiryService, fx.As(new(inquiry.Service)))),
		fx.Provide(AsGRPCHandler(inquiryhandler.New)),
	)
}

// newPriceService passes product.Service as the ProductGetter and the
// configured lowest-price window.
func newPriceService(storage pricerecords.Storage, products product.Service, cfg *appconfig.Config) *priceservice.Service {
	return priceservice.New(storage, products, cfg.App.Prices.LowestPriceWindow)
}

func newOrderService(storage orders.Storage, products product.Service, prices price.Service) *orderservice.Service {
	return orderservice.New(storage, products, prices)
}

func newCatalogService(products product.Service, prices price.Service) *catalogservice.Service {
	return catalogservice.New(products, prices)
}

// newInquiryService emails inquiries to app.inquiries.to; without it Send
// reports errs.ErrMailerNotConfigured.
func newInquiryService(mail mailer.Service, products product.Service, cfg *appconfig.Config) *inquiryservice.Service {
	to := ""
	if cfg.App != nil && cfg.App.Inquiries != nil {
		to = cfg.App.Inquiries.To
	}
	return inquiryservice.New(mail, products, to)
}

// newAuthService fails app boot when app.admin is incomplete, rather than
// starting with a login nobody can use. It stores the bcrypt hash of the
// configured password in MongoDB before the app starts serving.
func newAuthService(cfg *appconfig.Config, storage admins.Storage) (*authservice.Service, error) {
	admin := cfg.App.Admin
	svc, err := authservice.New(storage, admin.Username, admin.SessionSecret.Expose(), admin.SessionTTL)
	if err != nil {
		return nil, err
	}
	ctx, cancel := initContext()
	defer cancel()
	if err := svc.SyncPassword(ctx, admin.Password.Expose()); err != nil {
		return nil, err
	}
	return svc, nil
}

// uploadsDir is app.uploads.dir, defaulting to "<var-dir>/uploads".
func uploadsDir(cfg *appconfig.Config) string {
	if cfg.App.Uploads.Dir != "" {
		return cfg.App.Uploads.Dir
	}
	return filepath.Join(appinfo.VarDir(), "uploads")
}

func newUploadsHandler(cfg *appconfig.Config, verifier auth.Service) (*uploads.Handler, error) {
	return uploads.New(uploadsDir(cfg), cfg.App.Uploads.MaxSizeBytes, verifier)
}

// newCatalogPDFService keeps the PDF in "<uploads>/catalog": the uploads
// directory is the backend's persistent volume, and the uploads handler
// serves only image files from it.
func newCatalogPDFService(cfg *appconfig.Config, catalogSvc catalog.Service) (*catalogpdfservice.Service, error) {
	dir := uploadsDir(cfg)
	return catalogpdfservice.New(catalogSvc, dir, filepath.Join(dir, "catalog"))
}

func newCatalogPDFHandler(svc catalogpdf.Service, verifier auth.Service) *catalogpdfhandler.Handler {
	return catalogpdfhandler.New(svc, verifier)
}

func registerCatalogPDFHandler(srv *httpserver.Server, h *catalogpdfhandler.Handler) {
	if srv == nil {
		return
	}
	srv.RegisterHandlers(h)
}

func newReportsService(cfg *appconfig.Config, orders order.Service, catalogSvc catalog.Service, products product.Service) *reportsservice.Service {
	return reportsservice.New(orders, catalogSvc, products, uploadsDir(cfg))
}

func newReportsHandler(svc reports.Service, verifier auth.Service) *reportshandler.Handler {
	return reportshandler.New(svc, verifier)
}

func registerReportsHandler(srv *httpserver.Server, h *reportshandler.Handler) {
	if srv == nil {
		return
	}
	srv.RegisterHandlers(h)
}

func registerUploadsHandler(srv *httpserver.Server, h *uploads.Handler) {
	if srv == nil {
		return
	}
	srv.RegisterHandlers(h)
}

// newMailerService resolves the mailer provider from cfg.App: Resend takes
// precedence over Smtp when both are set. Neither configured yields a
// Service whose Send always fails with errs.ErrMailerNotConfigured, rather
// than failing app boot.
func newMailerService(cfg *appconfig.Config) mailer.Service {
	if cfg.App == nil {
		return mailerservice.New(nil)
	}
	if resend := cfg.App.Resend; resend != nil {
		return resendservice.New(&resendservice.Config{
			APIKey: resend.APIKey.Expose(),
			From:   resend.From,
		})
	}
	if smtp := cfg.App.Smtp; smtp != nil {
		return mailerservice.New(&mailerservice.Config{
			Host:     smtp.Host,
			Port:     smtp.Port,
			Username: smtp.Username,
			Password: smtp.Password.Expose(),
			From:     smtp.From,
		})
	}
	return mailerservice.New(nil)
}
