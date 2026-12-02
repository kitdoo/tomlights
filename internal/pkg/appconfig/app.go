package appconfig

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-ozzo/ozzo-validation/v4/is"

	"github.com/altessa-s/go-atlas/config"
	"github.com/altessa-s/go-atlas/core/types/redacted"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// maxPort is the highest valid TCP port number.
const maxPort = 65535

// minSessionSecretLen is the minimum token-signing secret length in bytes.
const minSessionSecretLen = 32

// minAdminPasswordLen is the minimum admin password length in characters.
const minAdminPasswordLen = 8

// placeholderPasswords and placeholderSecretPrefixes are the values shipped
// in .env.example / configs. The repository is public, so booting with any
// of them would hand out the admin login or the token-signing key.
var (
	placeholderPasswords      = []string{"change-me", "changeme", "admin", "password"}
	placeholderSecretPrefixes = []string{"replace-with", "change-me", "changeme"}
)

// AppConfig holds business-domain configuration that has no go-atlas infra
// counterpart.
type AppConfig struct {
	// Admin is the single admin account and its session settings. Required.
	Admin *AdminConfig `yaml:"admin" default:"-"`

	// Uploads configures product-image storage on local disk.
	Uploads UploadsConfig `yaml:"uploads"`

	// Prices configures price computation.
	Prices PricesConfig `yaml:"prices"`

	// Smtp configures the outbound mail server the email sender delivers
	// through (internal/pkg/mailer) when Resend is absent. Optional: when
	// both are absent, sending returns errs.ErrMailerNotConfigured instead
	// of failing app boot.
	Smtp *SMTPConfig `yaml:"smtp" default:"-"`

	// Resend configures delivery through the Resend HTTP API
	// (internal/pkg/mailer/resend). Takes precedence over Smtp when both
	// are set — direct SMTP from cloud/VPS IPs is often blackholed, an
	// HTTPS API call is not.
	Resend *ResendConfig `yaml:"resend" default:"-"`

	// Inquiries configures where order inquiries from the site form are emailed.
	// Optional: when absent, sending an inquiry returns
	// errs.ErrMailerNotConfigured instead of failing app boot.
	Inquiries *InquiriesConfig `yaml:"inquiries" default:"-"`
}

// Validate cascades into the configured sub-sections.
func (c *AppConfig) Validate() error {
	return config.ValidateStruct(c,
		validation.Field(&c.Admin, validation.Required),
		validation.Field(&c.Prices),
		validation.Field(&c.Smtp, validation.NilOrNotEmpty),
		validation.Field(&c.Resend, validation.NilOrNotEmpty),
		validation.Field(&c.Inquiries, validation.NilOrNotEmpty),
	)
}

// SMTPConfig configures the outbound SMTP server.
type SMTPConfig struct {
	// Host is the SMTP server hostname (e.g. "smtp.gmail.com").
	Host string `yaml:"host"`
	// Port is the SMTP server port. 587 (STARTTLS) and 465 (implicit TLS)
	// are both supported.
	Port int `yaml:"port" default:"587"`
	// Username authenticates to the SMTP server. Empty disables auth.
	Username string `yaml:"username"`
	// Password authenticates to the SMTP server alongside Username.
	Password redacted.RedactedString `yaml:"password"`
	// From is the envelope/header From address emails are sent as.
	From string `yaml:"from"`
}

// Validate requires Host, Port, and From.
func (s *SMTPConfig) Validate() error {
	return config.ValidateStruct(s,
		validation.Field(&s.Host, validation.Required),
		validation.Field(&s.Port, validation.Required, validation.Min(1), validation.Max(maxPort)),
		validation.Field(&s.From, validation.Required),
	)
}

// ResendConfig configures outbound mail delivery through the Resend HTTP API.
type ResendConfig struct {
	// APIKey authenticates to the Resend API.
	APIKey redacted.RedactedString `yaml:"apiKey"`
	// From is the header From address. Must be on a domain verified with Resend.
	From string `yaml:"from"`
}

// Validate requires APIKey and From.
func (r *ResendConfig) Validate() error {
	return config.ValidateStruct(r,
		validation.Field(&r.APIKey, validation.Required),
		validation.Field(&r.From, validation.Required),
	)
}

// InquiriesConfig configures order inquiries sent from the site form.
type InquiriesConfig struct {
	// To is the shop mailbox inquiries are sent to.
	To string `yaml:"to"`
}

// Validate requires To to be an email address.
func (i *InquiriesConfig) Validate() error {
	return config.ValidateStruct(i,
		validation.Field(&i.To, validation.Required, is.EmailFormat),
	)
}

// AdminConfig is the single admin login.
type AdminConfig struct {
	// Username is the admin login name.
	Username string `yaml:"username"`
	// Password is the admin password in plain text. Only its bcrypt hash is
	// stored (MongoDB "admins"), re-synced on every boot.
	Password redacted.RedactedString `yaml:"password"`
	// SessionSecret signs session tokens (HMAC-SHA256); rotating it logs
	// the admin out.
	SessionSecret redacted.RedactedString `yaml:"sessionSecret"`
	// SessionTTL is how long a session token stays valid.
	SessionTTL time.Duration `yaml:"sessionTtl" default:"12h"`
}

// Validate requires the credentials, a password of at least 8 characters
// and a secret of at least 32 bytes, and rejects the published placeholders.
func (a *AdminConfig) Validate() error {
	return config.ValidateStruct(a,
		validation.Field(&a.Username, validation.Required),
		validation.Field(&a.Password, validation.Required, validation.By(func(any) error {
			pw := a.Password.Expose()
			if utf8.RuneCountInString(pw) < minAdminPasswordLen {
				return validation.NewError("validation_password_length", "must be at least 8 characters")
			}
			for _, p := range placeholderPasswords {
				if strings.EqualFold(pw, p) {
					return validation.NewError("validation_password_placeholder", "must not be a placeholder value")
				}
			}
			return nil
		})),
		validation.Field(&a.SessionSecret, validation.Required, validation.By(func(any) error {
			secret := a.SessionSecret.Expose()
			if len(secret) < minSessionSecretLen {
				return validation.NewError("validation_secret_length", "must be at least 32 bytes")
			}
			for _, p := range placeholderSecretPrefixes {
				if strings.HasPrefix(strings.ToLower(secret), p) {
					return validation.NewError("validation_secret_placeholder", "must not be a placeholder value; generate one with `openssl rand -base64 48`")
				}
			}
			if secret == a.Password.Expose() {
				return validation.NewError("validation_secret_reused", "must differ from the admin password")
			}
			return nil
		})),
		validation.Field(&a.SessionTTL, validation.Min(time.Minute)),
	)
}

// UploadsConfig configures product-image storage.
type UploadsConfig struct {
	// Dir is where uploaded files are stored. Empty = "<var-dir>/uploads".
	Dir string `yaml:"dir"`
	// MaxSizeBytes caps one uploaded image.
	MaxSizeBytes int64 `yaml:"maxSizeBytes" default:"5242880"`
}

// PricesConfig configures price computation.
type PricesConfig struct {
	// LowestPriceWindow is the look-back for the lowest price shown next to
	// an active discount.
	LowestPriceWindow time.Duration `yaml:"lowestPriceWindow" default:"720h"`
}

// Validate rejects a non-positive window.
func (p PricesConfig) Validate() error {
	return config.ValidateStruct(&p,
		validation.Field(&p.LowestPriceWindow, validation.Min(time.Hour)),
	)
}
