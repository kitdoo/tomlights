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

func TestSendEmailsShop(t *testing.T) {
	mail := &fakeMailer{}
	svc := New(mail, "shop@example.com")

	err := svc.Send(context.Background(), &entities.Inquiry{
		Name:    "  Ana\r\nBcc: x@evil  ",
		Email:   "ana@example.com",
		Phone:   "060 123",
		Message: "Stan od 80 m², dnevna soba i hodnik.",
		Items: []entities.InquiryItem{
			{SKU: " TL_MAG48_TRACK_2M_BLACK ", Quantity: "20 m"},
			{SKU: "TL_MAG48_LIGHT_SPOT_16W_3000K_WHITE", Quantity: "10\nkom."},
			{SKU: "TL_MAG48_POWER_200W"},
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
		"- TL_MAG48_TRACK_2M_BLACK — 20 m\n" +
		"- TL_MAG48_LIGHT_SPOT_16W_3000K_WHITE — 10 kom.\n" +
		"- TL_MAG48_POWER_200W\n\n" +
		"O projektu:\nStan od 80 m², dnevna soba i hodnik.\n"
	if !strings.Contains(msg.Body, want) {
		t.Errorf("body lacks\n%s\ngot:\n%s", want, msg.Body)
	}
}

func TestSendWithoutNameUsesEmailInSubject(t *testing.T) {
	mail := &fakeMailer{}
	err := New(mail, "shop@example.com").Send(context.Background(), &entities.Inquiry{
		Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X"}},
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
		"no email":  {Items: []entities.InquiryItem{{SKU: "TL_X"}}},
		"no items":  {Email: "ana@example.com"},
		"empty sku": {Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X"}, {SKU: "  ", Quantity: "2"}}},
	} {
		mail := &fakeMailer{}
		err := New(mail, "shop@example.com").Send(context.Background(), in)
		if !errors.Is(err, errs.ErrInvalidArgument) || len(mail.sent) != 0 {
			t.Errorf("%s: err = %v, sent = %d", name, err, len(mail.sent))
		}
	}
}

func TestSendWithoutRecipient(t *testing.T) {
	mail := &fakeMailer{}
	err := New(mail, "").Send(context.Background(), &entities.Inquiry{
		Email: "ana@example.com", Items: []entities.InquiryItem{{SKU: "TL_X"}},
	})
	if !errors.Is(err, errs.ErrMailerNotConfigured) || len(mail.sent) != 0 {
		t.Fatalf("err = %v, sent = %d", err, len(mail.sent))
	}
}
