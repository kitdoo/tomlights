// Package inquiry implements the inquiry.Service interface: it turns a
// visitor's order inquiry into a plain-text email to the shop.
package inquiry

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/altessa-s/go-atlas/domain/normalizer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/pkg/mailer"
	"github.com/kitdoo/tomlights/internal/services/svclog"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
	inquirysvc "github.com/kitdoo/tomlights/internal/services/inquiry"
)

var _ inquirysvc.Service = (*Service)(nil)

// fromName is the display name on the shop's copy.
const fromName = "TOM lights sajt"

// Service is the inquiry.Service implementation.
type Service struct {
	mail     mailer.Service
	products inquirysvc.ProductsLister
	to       string
	logger   *slog.Logger
}

// New builds a Service that emails inquiries to `to`; an empty `to` makes
// Send fail with errs.ErrMailerNotConfigured. products names the requested
// SKUs in the email.
func New(mail mailer.Service, products inquirysvc.ProductsLister, to string) *Service {
	return &Service{
		mail:     mail,
		products: products,
		to:       to,
		logger:   slog.Default().With(slogx.Module("service:inquiry")),
	}
}

func (s *Service) Send(ctx context.Context, in *entities.Inquiry) (err error) {
	defer svclog.OnError(ctx, s.logger, "send inquiry", &err, slog.Int("items", len(in.Items)))
	if s.to == "" {
		return errs.ErrMailerNotConfigured
	}
	_ = normalizer.Normalize(in) //nolint:errcheck
	if in.Email == "" || len(in.Items) == 0 {
		return errs.ErrInvalidArgument
	}
	for i := range in.Items {
		_ = normalizer.Normalize(&in.Items[i]) //nolint:errcheck
		if it := in.Items[i]; it.SKU == "" || it.Quantity < 1 || it.Quantity > entities.InquiryMaxQuantity {
			return errs.ErrInvalidArgument
		}
	}

	return s.mail.Send(ctx, mailer.Message{
		To:       s.to,
		Subject:  subject(in),
		Body:     body(in, s.describe(ctx, in.Items)),
		FromName: fromName,
		ReplyTo:  in.Email,
	})
}

func subject(in *entities.Inquiry) string {
	who := in.Name
	if who == "" {
		who = in.Email
	}
	return oneLine(fmt.Sprintf("Upit sa sajta: %s (proizvoda: %d)", who, len(in.Items)))
}

// describe names each requested SKU ("Magnetni spot 48V · 20 W · 48 V"),
// from the catalog, not from the visitor. A failed lookup leaves the email
// with the bare SKUs: the inquiry is still sent.
func (s *Service) describe(ctx context.Context, items []entities.InquiryItem) map[string]string {
	skus := make([]string, 0, len(items))
	for _, it := range items {
		skus = append(skus, it.SKU)
	}
	page, err := s.products.List(ctx, &entities.ProductsList{
		SKUs:       skus,
		Pagination: entities.ListPagination{Limit: int64(len(skus))},
	})
	if err != nil {
		s.logger.WarnContext(ctx, "inquiry products lookup", slogx.Error(err))
		return nil
	}
	out := make(map[string]string, len(page.Items))
	for _, p := range page.Items {
		if p.SKU != nil {
			out[*p.SKU] = productLabel(p)
		}
	}
	return out
}

// voltageInSystem finds the voltage in the Sistem detail ("Magnetni 48 V").
var voltageInSystem = regexp.MustCompile(`\d+\s?V\b`)

// productLabel is the name, the variant values and the voltage: the Napon
// detail, else the one in Sistem.
func productLabel(p *entities.Product) string {
	parts := append([]string{p.Name}, p.VariantValues()...)
	voltage := ""
	for _, d := range p.Details {
		switch d.Label {
		case "Napon":
			voltage = d.Value
		case "Sistem":
			if voltage == "" {
				voltage = voltageInSystem.FindString(d.Value)
			}
		}
	}
	if voltage != "" {
		parts = append(parts, voltage)
	}
	return oneLine(strings.Join(parts, " · "))
}

// body is the contact details, per product a "- name · variant · voltage
// — N kom" line with its SKU below, then the project text.
func body(in *entities.Inquiry, names map[string]string) string {
	var b strings.Builder
	b.WriteString("Novi upit za porudžbinu sa sajta.\n\n")
	if in.Name != "" {
		fmt.Fprintf(&b, "Ime: %s\n", oneLine(in.Name))
	}
	fmt.Fprintf(&b, "Email: %s\n", oneLine(in.Email))
	if in.Phone != "" {
		fmt.Fprintf(&b, "Telefon: %s\n", oneLine(in.Phone))
	}

	b.WriteString("\nProizvodi:\n")
	for _, it := range in.Items {
		sku := oneLine(it.SKU)
		name, known := names[it.SKU]
		if !known {
			name = sku
		}
		fmt.Fprintf(&b, "- %s — %d kom", name, it.Quantity)
		if known {
			fmt.Fprintf(&b, "\n  šifra: %s", sku)
		}
		b.WriteString("\n")
	}

	if in.Message != "" {
		b.WriteString("\nO projektu:\n")
		b.WriteString(in.Message)
		b.WriteString("\n")
	}
	b.WriteString("\nOdgovorom na ovaj mejl pišete direktno kupcu.\n")
	return b.String()
}

// oneLine keeps visitor input on a single line (headers, labeled fields).
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
