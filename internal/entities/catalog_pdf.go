package entities

import "time"

// CatalogPDF is the stored printed catalog with prices.
type CatalogPDF struct {
	// Path is the file on disk.
	Path string
	// FileName is the download name, e.g. "TOM-lights-katalog-2026-11.pdf".
	FileName    string
	GeneratedAt time.Time
	Size        int64
	// Pages is known right after generation; 0 for a file found on disk.
	Pages int
}
