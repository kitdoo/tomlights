// Package catalogpdf defines the printed-catalog service interface; the
// implementation lives in the catalogpdf subpackage.
package catalogpdf

import (
	"context"

	"github.com/kitdoo/tomlights/internal/entities"
)

// Service keeps the catalog PDF (internal/pkg/catalogpdf) on disk.
type Service interface {
	// Current returns the stored PDF, generating it first when there is none
	// or it is from an earlier month (the cover dates the edition).
	Current(ctx context.Context) (*entities.CatalogPDF, error)
	// Generate renders the PDF from the current catalog and replaces the file.
	Generate(ctx context.Context) (*entities.CatalogPDF, error)
}
