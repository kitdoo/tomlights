package uploads

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/altessa-s/go-atlas/transport/http/server/writer"

	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/pkg/imgmeta"
	"github.com/kitdoo/tomlights/internal/services/svclog"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
	httpserver "github.com/altessa-s/go-atlas/transport/http/server"
)

const (
	// UploadPath accepts a multipart "file" field.
	UploadPath = "/v1/admin/uploads"
	// PublicPrefix is where stored files are served.
	PublicPrefix = "/uploads/"
	// DefaultMaxSizeBytes caps one image.
	DefaultMaxSizeBytes int64 = 5 << 20
)

// extensions maps the sniffed content type to the stored file extension.
var extensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

const (
	dirPerm  = 0o750
	filePerm = 0o640
	// multipartOverhead is headroom over maxSize for boundaries and headers.
	multipartOverhead = 1 << 20
)

var fileNamePattern = regexp.MustCompile(`^[0-9a-f-]{36}\.(jpg|png|webp)$`)

var (
	errBadUpload       = errors.New("invalid multipart upload")
	errMissingFile     = errors.New(`missing "file" field`)
	errTooLarge        = errors.New("file too large")
	errUnsupportedType = errors.New("unsupported image type")
)

// TokenVerifier is the slice of auth.Service this handler needs.
type TokenVerifier interface {
	Authenticate(ctx context.Context, token string) error
}

// Handler implements httpserver.Handler.
type Handler struct {
	dir      string
	maxSize  int64
	verifier TokenVerifier
	logger   *slog.Logger
}

var _ httpserver.Handler = (*Handler)(nil)

// New builds a Handler, creating dir when missing. maxSize <= 0 falls back
// to DefaultMaxSizeBytes.
func New(dir string, maxSize int64, verifier TokenVerifier) (*Handler, error) {
	if maxSize <= 0 {
		maxSize = DefaultMaxSizeBytes
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return nil, fmt.Errorf("create uploads directory: %w", err)
	}
	return &Handler{
		dir:      dir,
		maxSize:  maxSize,
		verifier: verifier,
		logger:   slog.Default().With(slogx.Module("http:uploads")),
	}, nil
}

// Register attaches the upload and serve routes.
func (h *Handler) Register(r httpserver.RouteRegistrar, _ <-chan struct{}) {
	r.Handle(UploadPath, h.upload).Methods(http.MethodPost)
	r.Handle(PublicPrefix+"{file}", h.serve).Methods(http.MethodGet, http.MethodHead)
}

func (h *Handler) upload(rw writer.ReadWriter) {
	r := rw.Request()
	ctx := r.Context()

	if err := h.verifier.Authenticate(ctx, bearerToken(r)); err != nil {
		writeError(rw, err)
		return
	}

	// The real per-file cap is checked after reading the part.
	r.Body = http.MaxBytesReader(rw.ResponseWriter(), r.Body, h.maxSize+multipartOverhead)
	if err := r.ParseMultipartForm(h.maxSize); err != nil {
		writeError(rw, errBadUpload)
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }() //nolint:errcheck // temp-file cleanup is best effort

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(rw, errMissingFile)
		return
	}
	defer func() { _ = file.Close() }() //nolint:errcheck // read-only

	data, err := io.ReadAll(io.LimitReader(file, h.maxSize+1))
	if err != nil {
		writeError(rw, errBadUpload)
		return
	}
	if int64(len(data)) > h.maxSize {
		writeError(rw, errTooLarge)
		return
	}
	ext, ok := extensions[http.DetectContentType(data)]
	if !ok {
		writeError(rw, errUnsupportedType)
		return
	}
	// Photos are published as-is, so drop EXIF/XMP first: phone shots carry
	// the GPS position and the device. A file that does not parse as its
	// sniffed type is refused.
	if data, err = imgmeta.Strip(data, ext); err != nil {
		writeError(rw, errUnsupportedType)
		return
	}

	name := uuid.NewString() + ext
	if err := os.WriteFile(filepath.Join(h.dir, name), data, filePerm); err != nil {
		h.logger.ErrorContext(ctx, "write upload failed", slog.String("file", name), svclog.Err(err))
		writeError(rw, err)
		return
	}
	_ = rw.Write(map[string]string{"path": PublicPrefix + name}) //nolint:errcheck // client gone
}

func (h *Handler) serve(rw writer.ReadWriter) {
	name := mux.Vars(rw.Request())["file"]
	if !fileNamePattern.MatchString(name) {
		http.NotFound(rw.ResponseWriter(), rw.Request())
		return
	}
	w := rw.ResponseWriter()
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, rw.Request(), filepath.Join(h.dir, name))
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
	switch {
	case errors.Is(err, errs.ErrUnauthenticated):
		_ = rw.WriteError(errs.ErrUnauthenticated, http.StatusUnauthorized) //nolint:errcheck // client gone
	case errors.Is(err, errBadUpload), errors.Is(err, errMissingFile):
		_ = rw.WriteError(err, http.StatusBadRequest) //nolint:errcheck // client gone
	case errors.Is(err, errTooLarge):
		_ = rw.WriteError(err, http.StatusRequestEntityTooLarge) //nolint:errcheck // client gone
	case errors.Is(err, errUnsupportedType):
		_ = rw.WriteError(err, http.StatusUnsupportedMediaType) //nolint:errcheck // client gone
	default:
		_ = rw.WriteError(errors.New("internal error"), http.StatusInternalServerError) //nolint:errcheck // client gone
	}
}
