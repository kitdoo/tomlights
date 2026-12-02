// Package admins defines the admin-credentials storage interface; the
// MongoDB implementation lives in the mongo subpackage.
package admins

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Storage persists admin credentials, one document per username.
type Storage interface {
	// Get returns errs.ErrAdminNotFound when no credentials are stored for
	// username.
	Get(ctx context.Context, username string) (*entities.AdminCredentials, error)
	// Upsert creates or replaces the credentials for c.Username.
	Upsert(ctx context.Context, c *entities.AdminCredentials) error
}
