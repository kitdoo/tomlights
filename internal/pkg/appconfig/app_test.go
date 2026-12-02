package appconfig

import (
	"testing"
	"time"

	"github.com/altessa-s/go-atlas/core/types/redacted"
)

func TestAdminConfigValidate(t *testing.T) {
	const (
		goodPassword = "correct-horse-battery"
		goodSecret   = "Zq3v9mJx7L0kPa2Rw8YtN5cHs4Ud1EfG6iBo"
	)
	cases := []struct {
		name     string
		password string
		secret   string
		wantErr  bool
	}{
		{"valid", goodPassword, goodSecret, false},
		{"short password", "short-p", goodSecret, true},
		{"8-char password", "k9#Lm2qZ", goodSecret, false},
		{"placeholder password", "change-me", goodSecret, true},
		{"example secret", goodPassword, "replace-with-at-least-32-random-bytes-0000", true},
		{"short secret", goodPassword, "0123456789", true},
		{"secret equals password", goodSecret, goodSecret, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &AdminConfig{
				Username:      "admin",
				Password:      redacted.RedactedString(tc.password),
				SessionSecret: redacted.RedactedString(tc.secret),
				SessionTTL:    time.Hour,
			}
			if err := cfg.Validate(); (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
