// Package httpauth holds what the admin HTTP routes share for auth: the
// session token from the Authorization header and the verifier interface.
package httpauth

import (
	"context"
	"net/http"
	"strings"
)

// TokenVerifier is the slice of auth.Service the admin HTTP routes need.
type TokenVerifier interface {
	Authenticate(ctx context.Context, token string) error
}

// BearerToken returns the token of an "Authorization: Bearer <token>"
// header, "" when there is none.
func BearerToken(r *http.Request) string {
	const prefix = "bearer "
	v := r.Header.Get("Authorization")
	if len(v) < len(prefix) || !strings.EqualFold(v[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(v[len(prefix):])
}
