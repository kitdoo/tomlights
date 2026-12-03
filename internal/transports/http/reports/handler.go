// Package reports serves the admin's downloadable reports over HTTP: the
// sales log as XLSX, the showroom price tags and an order's warranty card
// as DOCX. The Nuxt BFF
// proxies both with the admin's session token.
package reports

import (
	"bytes"
	"errors"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/altessa-s/go-atlas/transport/http/server/writer"

	"github.com/kitdoo/tomlights/internal/entities"
	"github.com/kitdoo/tomlights/internal/errs"
	"github.com/kitdoo/tomlights/internal/transports/http/httpauth"

	httpserver "github.com/altessa-s/go-atlas/transport/http/server"
	reportssvc "github.com/kitdoo/tomlights/internal/services/reports"
)

const (
	// OrdersPath: ?from=&to= (unix seconds) &status=ORDER_STATUS_…&q=
	// &name= (the period for the file name: "2026-12", "2026",
	// "2026-11-01_2026-12-02").
	OrdersPath = "/v1/admin/reports/orders.xlsx"
	// PriceTagsPath: the price tags of every published product.
	PriceTagsPath = "/v1/admin/reports/price-tags.docx"
	// WarrantyPath: ?order=<order id> — the order's warranty card.
	WarrantyPath = "/v1/admin/reports/warranty.docx"
)

const (
	xlsxType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	docxType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

var (
	fileNamePart = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)
	orderStatus  = map[string]entities.OrderStatus{
		"ORDER_STATUS_CREATED":  entities.OrderStatusCreated,
		"ORDER_STATUS_FINISHED": entities.OrderStatusFinished,
	}
)

// Handler implements httpserver.Handler.
type Handler struct {
	svc      reportssvc.Service
	verifier httpauth.TokenVerifier
	now      func() time.Time
}

var _ httpserver.Handler = (*Handler)(nil)

// New builds a Handler.
func New(svc reportssvc.Service, verifier httpauth.TokenVerifier) *Handler {
	return &Handler{svc: svc, verifier: verifier, now: time.Now}
}

// Register attaches the routes.
func (h *Handler) Register(r httpserver.RouteRegistrar, _ <-chan struct{}) {
	r.Handle(OrdersPath, h.orders).Methods(http.MethodGet)
	r.Handle(PriceTagsPath, h.priceTags).Methods(http.MethodGet)
	r.Handle(WarrantyPath, h.warranty).Methods(http.MethodGet)
}

func (h *Handler) orders(rw writer.ReadWriter) {
	r := rw.Request()
	if err := h.verifier.Authenticate(r.Context(), httpauth.BearerToken(r)); err != nil {
		writeError(rw, err)
		return
	}
	q := r.URL.Query()
	filter := &entities.OrdersList{}
	if st, ok := orderStatus[q.Get("status")]; ok {
		filter.Statuses = []entities.OrderStatus{st}
	}
	if s := q.Get("q"); s != "" {
		filter.SearchQuery = &s
	}
	period := &entities.PeriodFilter{From: unixParam(q.Get("from")), To: unixParam(q.Get("to"))}
	if period.From != nil || period.To != nil {
		filter.OrderedAt = period
	}
	name := q.Get("name")
	if !fileNamePart.MatchString(name) {
		name = h.now().Format(time.DateOnly)
	}

	var buf bytes.Buffer
	if err := h.svc.OrdersXLSX(r.Context(), filter, &buf); err != nil {
		writeError(rw, err)
		return
	}
	send(rw, xlsxType, "prodaja-"+name+".xlsx", buf.Bytes())
}

func (h *Handler) priceTags(rw writer.ReadWriter) {
	r := rw.Request()
	if err := h.verifier.Authenticate(r.Context(), httpauth.BearerToken(r)); err != nil {
		writeError(rw, err)
		return
	}
	var buf bytes.Buffer
	if err := h.svc.PriceTagsDOCX(r.Context(), &buf); err != nil {
		writeError(rw, err)
		return
	}
	send(rw, docxType, "cenovnici-"+h.now().Format(time.DateOnly)+".docx", buf.Bytes())
}

func (h *Handler) warranty(rw writer.ReadWriter) {
	r := rw.Request()
	if err := h.verifier.Authenticate(r.Context(), httpauth.BearerToken(r)); err != nil {
		writeError(rw, err)
		return
	}
	id := r.URL.Query().Get("order")
	if _, err := uuid.Parse(id); err != nil {
		writeError(rw, errs.ErrOrderNotFound)
		return
	}
	var buf bytes.Buffer
	number, err := h.svc.WarrantyDOCX(r.Context(), id, &buf)
	if err != nil {
		writeError(rw, err)
		return
	}
	send(rw, docxType, "garantni-list-"+number+".docx", buf.Bytes())
}

// send writes a finished file as a download. The file is built in memory
// first (a few MB at most) so a failure still gets a proper error status.
func send(rw writer.ReadWriter, contentType, fileName string, body []byte) {
	w := rw.ResponseWriter()
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": fileName}))
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body) //nolint:errcheck // client gone
}

func unixParam(v string) *time.Time {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return nil
	}
	t := time.Unix(n, 0).UTC()
	return &t
}

// writeError is this transport's single error mapping.
func writeError(rw writer.ReadWriter, err error) {
	if errors.Is(err, errs.ErrUnauthenticated) {
		_ = rw.WriteError(errs.ErrUnauthenticated, http.StatusUnauthorized) //nolint:errcheck // client gone
		return
	}
	if errors.Is(err, errs.ErrOrderNotFound) {
		_ = rw.WriteError(errs.ErrOrderNotFound, http.StatusNotFound) //nolint:errcheck // client gone
		return
	}
	_ = rw.WriteError(errors.New("internal error"), http.StatusInternalServerError) //nolint:errcheck // client gone
}
