// Package inquiry implements the inquiry.Service interface: it turns a
// visitor's order inquiry into a plain-text email to the shop.
package inquiry

import (
	"context"
	"fmt"
	"log/slog"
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
	mail   mailer.Service
	to     string
	logger *slog.Logger
}

// New builds a Service that emails inquiries to `to`; an empty `to` makes
// Send fail with errs.ErrMailerNotConfigured.
func New(mail mailer.Service, to string) *Service {
	return &Service{
		mail:   mail,
		to:     to,
		logger: slog.Default().With(slogx.Module("service:inquiry")),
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
		if in.Items[i].SKU == "" {
			return errs.ErrInvalidArgument
		}
	}

	return s.mail.Send(ctx, mailer.Message{
		To:       s.to,
		Subject:  subject(in),
		Body:     body(in),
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

// body is the contact details, one "- SKU — qty" line per product, then
// the project text.
func body(in *entities.Inquiry) string {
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
		fmt.Fprintf(&b, "- %s", oneLine(it.SKU))
		if it.Quantity != "" {
			fmt.Fprintf(&b, " — %s", oneLine(it.Quantity))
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
