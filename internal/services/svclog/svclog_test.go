package svclog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/altessa-s/go-atlas/observability/slog/handler/masking"
)

// The production logger masks attributes; the error text must survive it.
func TestOnErrorSurvivesMasking(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(masking.NewHandler(slog.NewTextHandler(&buf, nil)))

	err := fmt.Errorf("load: %w", errors.New("connection refused"))
	OnError(context.Background(), logger, "get product", &err, slog.String("id", "42"))

	out := buf.String()
	for _, want := range []string{"level=ERROR", `msg="get product failed"`, "id=42", `error="load: connection refused"`} {
		if !strings.Contains(out, want) {
			t.Errorf("log %q lacks %q", out, want)
		}
	}
}

func TestOnErrorNilIsSilent(t *testing.T) {
	var buf bytes.Buffer
	var err error
	OnError(context.Background(), slog.New(slog.NewTextHandler(&buf, nil)), "op", &err)
	if buf.Len() != 0 {
		t.Fatalf("logged %q for a nil error", buf.String())
	}
}
