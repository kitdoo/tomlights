package inquiry

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/pkg/mailer"
)

type fakeMailer struct{ sent []mailer.Message }

func (f *fakeMailer) Send(_ context.Context, msg mailer.Message) error {
	f.sent = append(f.sent, msg)
	return nil
}

// fakeProducts knows two products; anything else is not found.
type fakeProducts struct{ err error }

func (f fakeProducts) List(_ context.Context, in *entities.ProductsList) (*entities.List[entities.Product], error) {
	if f.err != nil {
		return nil, f.err
	}
	family := "f"
	known := []*entities.Product{
		{Name: "Magnetna šina 48V", SKU: ptr("TL_MAG48_TRACK_2M_BLACK"), FamilyID: &family, VariantAxes: []string{"Dužina"},
			Details: []entities.ProductDetail{{Label: "Sistem", Value: "Magnetni 48 V, šina 20 mm"}, {Label: "Dužina", Value: "2 m"}}},
		{Name: "LED ugradna svetiljka", SKU: ptr("TL_NS_LIGHT_DOWN_5W"),
			Details: []entities.ProductDetail{{Label: "Snaga", Value: "5 W"}, {Label: "Napon", Value: "AC 85 V–248 V"}}},
	}
	var out []*entities.Product
	for _, p := range known {
		for _, sku := range in.SKUs {
			if *p.SKU == sku {
				out = append(out, p)
			}
		}
	}
	return &entities.List[entities.Product]{Items: out}, nil
}

func ptr[T any](v T) *T { return &v }

var products = fakeProducts{}

func TestSendEmailsShop(t *testing.T) {
	mail := &fakeMailer{}
	svc := New(mail, products, "shop@example.com")

	err := svc.Send(context.Background(), &entities.Inquiry{
		Name:    "  Ana\r\nBcc: x@evil  ",
		Email:   "ana@example.com",
		Phone:   "060 123",
		Message: "Stan od 80 m², dnevna soba i hodnik.",
		Items: []entities.InquiryItem{
			{SKU: " TL_MAG48_TRACK_2M_BLACK ", Quantity: 20},
			{SKU: "TL_MAG48_LIGHT_SPOT_16W_3000K_WHITE", Quantity: 10},
			{SKU: "TL_MAG48_POWER_200W", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if len(mail.sent) != 1 {
		t.Fatalf("sent %d emails, want 1", len(mail.sent))
	}
	msg := mail.sent[0]
	if msg.To != "shop@example.com" || msg.ReplyTo != "ana@example.com" {
		t.Fatalf("to/replyTo = %q/%q", msg.To, msg.ReplyTo)
	}
	if msg.Subject != "Upit sa sajta: Ana Bcc: x@evil (proizvoda: 3)" {
		t.Fatalf("subject = %q", msg.Subject)
	}
	want := "Ime: Ana Bcc: x@evil\nEmail: ana@example.com\nTelefon: 060 123\n\n" +
		"Proizvodi:\n" +
		"- Magnetna šina 48V · 2 m · 48 V — 20 kom\n  šifra: TL_MAG48_TRACK_2M_BLACK\n" +
		"- TL_MAG48_LIGHT_SPOT_16W_3000K_WHITE — 10 kom\n" +
		"- TL_MAG48_POWER_200W — 1 kom\n\n" +
		"O projektu:\nStan od 80 m², dnevna soba i hodnik.\n"
	if !strings.Contains(msg.Body, want) {
		t.Errorf("body lacks\n%s\ngot:\n%s", want, msg.Body)
	}
}

func TestSendWithoutNameUsesEmailInSubject(t *testing.T) {
	mail := &fakeMailer{}
	err := New(mail, products, "shop@example.com").Send(context.Background(), &entities.Inquiry{
		Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X", Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got := mail.sent[0].Subject; got != "Upit sa sajta: ana@example.com (proizvoda: 1)" {
		t.Fatalf("subject = %q", got)
	}
	if strings.Contains(mail.sent[0].Body, "Ime:") || strings.Contains(mail.sent[0].Body, "O projektu:") {
		t.Fatalf("empty fields rendered:\n%s", mail.sent[0].Body)
	}
}

func TestSendRejectsInvalid(t *testing.T) {
	for name, in := range map[string]*entities.Inquiry{
		"no email":      {Items: []entities.InquiryItem{{SKU: "TL_X", Quantity: 1}}},
		"no items":      {Email: "ana@example.com"},
		"empty sku":     {Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X", Quantity: 1}, {SKU: "  ", Quantity: 2}}},
		"zero quantity": {Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X"}}},
		"too many":      {Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X", Quantity: entities.InquiryMaxQuantity + 1}}},
	} {
		mail := &fakeMailer{}
		err := New(mail, products, "shop@example.com").Send(context.Background(), in)
		if !errors.Is(err, errs.ErrInvalidArgument) || len(mail.sent) != 0 {
			t.Errorf("%s: err = %v, sent = %d", name, err, len(mail.sent))
		}
	}
}

func TestSendWithoutRecipient(t *testing.T) {
	mail := &fakeMailer{}
	err := New(mail, products, "").Send(context.Background(), &entities.Inquiry{
		Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X", Quantity: 1}},
	})
	if !errors.Is(err, errs.ErrMailerNotConfigured) || len(mail.sent) != 0 {
		t.Fatalf("err = %v, sent = %d", err, len(mail.sent))
	}
}

func TestSendNamesProductsWithVoltage(t *testing.T) {
	mail := &fakeMailer{}
	err := New(mail, products, "shop@example.com").Send(context.Background(), &entities.Inquiry{
		Email: "ana@example.com",
		Items: []entities.InquiryItem{{SKU: "TL_NS_LIGHT_DOWN_5W", Quantity: 4}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "- LED ugradna svetiljka · AC 85 V–248 V — 4 kom\n  šifra: TL_NS_LIGHT_DOWN_5W\n"; !strings.Contains(mail.sent[0].Body, want) {
		t.Errorf("body lacks %q:\n%s", want, mail.sent[0].Body)
	}
}

func TestSendWithBareSKUsWhenLookupFails(t *testing.T) {
	mail := &fakeMailer{}
	err := New(mail, fakeProducts{err: errors.New("db down")}, "shop@example.com").Send(context.Background(), &entities.Inquiry{
		Email: "ana@example.com",
		Items: []entities.InquiryItem{{SKU: "TL_NS_LIGHT_DOWN_5W", Quantity: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mail.sent[0].Body, "- TL_NS_LIGHT_DOWN_5W — 1 kom\n") {
		t.Errorf("body:\n%s", mail.sent[0].Body)
	}
}
