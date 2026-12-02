// Package catalogpdf serves the printed catalog PDF over HTTP: the public
// file and the admin "generate again" action. The Nuxt BFF proxies both.
package catalogpdf

import (
	"context"
	"errors"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/altessa-s/go-atlas/transport/http/server/writer"

	"github.com/kitdoo/tomlights/internal/errs"

	httpserver "github.com/altessa-s/go-atlas/transport/http/server"
	catalogpdfsvc "github.com/kitdoo/tomlights/internal/services/catalogpdf"
)

const (
	// PublicPath serves the current PDF (generated first when missing or
	// from an earlier month).
	PublicPath = "/catalog/katalog.pdf"
	// AdminPath generates the PDF again from the current catalog.
	AdminPath = "/v1/admin/catalog-pdf"
)

// TokenVerifier is the slice of auth.Service this handler needs.
type TokenVerifier interface {
	Authenticate(ctx context.Context, token string) error
}

// Handler implements httpserver.Handler.
type Handler struct {
	svc      catalogpdfsvc.Service
	verifier TokenVerifier
}

var _ httpserver.Handler = (*Handler)(nil)

// New builds a Handler.
func New(svc catalogpdfsvc.Service, verifier TokenVerifier) *Handler {
	return &Handler{svc: svc, verifier: verifier}
}

// Register attaches the routes.
func (h *Handler) Register(r httpserver.RouteRegistrar, _ <-chan struct{}) {
	r.Handle(PublicPath, h.serve).Methods(http.MethodGet, http.MethodHead)
	r.Handle(AdminPath, h.generate).Methods(http.MethodPost)
}

func (h *Handler) serve(rw writer.ReadWriter) {
	r := rw.Request()
	pdf, err := h.svc.Current(r.Context())
	if err != nil {
		writeError(rw, err)
		return
	}
	w := rw.ResponseWriter()
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": pdf.FileName}))
	// Revalidate every time: a regenerated file must show at once.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, pdf.Path)
}

type generated struct {
	GeneratedAt time.Time `json:"generatedAt"`
	Pages       int       `json:"pages"`
	Size        int64     `json:"size"`
	FileName    string    `json:"fileName"`
}

func (h *Handler) generate(rw writer.ReadWriter) {
	r := rw.Request()
	if err := h.verifier.Authenticate(r.Context(), bearerToken(r)); err != nil {
		writeError(rw, err)
		return
	}
	pdf, err := h.svc.Generate(r.Context())
	if err != nil {
		writeError(rw, err)
		return
	}
	_ = rw.Write(generated{GeneratedAt: pdf.GeneratedAt, Pages: pdf.Pages, Size: pdf.Size, FileName: pdf.FileName}) //nolint:errcheck // client gone
}

func bearerToken(r *http.Request) string {
	const prefix = "bearer "
	v := r.Header.Get("Authorization")
	if len(v) < len(prefix) || !strings.EqualFold(v[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(v[len(prefix):])
}

// writeError is this transport's single error mapping.
func writeError(rw writer.ReadWriter, err error) {
	if errors.Is(err, errs.ErrUnauthenticated) {
		_ = rw.WriteError(errs.ErrUnauthenticated, http.StatusUnauthorized) //nolint:errcheck // client gone
		return
	}
	_ = rw.WriteError(errors.New("internal error"), http.StatusInternalServerError) //nolint:errcheck // client gone
}
