// Package auth defines the admin Auth service interface; the implementation
// lives in the auth subpackage.
package auth

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service authenticates the single admin configured in app.admin.
type Service interface {
	// Login returns errs.ErrInvalidCredentials on a wrong username/password.
	Login(ctx context.Context, in *entities.AuthLogin) (*entities.AuthSession, error)
	// Authenticate returns errs.ErrUnauthenticated for a malformed, forged,
	// or expired token.
	Authenticate(ctx context.Context, token string) error
}
