// Package svclog is how services log failures: every error a service method
// returns is logged once, at Error level, with the operation and its inputs.
package svclog

import (
	"context"
	"log/slog"

	slogx "github.com/altessa-s/go-atlas/observability/slog"
)

// Err is the error attribute to log with. It carries the error text as a
// string: go-atlas' masking handler (enabled in cmd/.../run/app.go) descends
// into KindAny values by reflection, turns an error into an empty group and
// drops it, so slogx.Error(err) never reaches the output.
func Err(err error) slog.Attr {
	if err == nil {
		return slog.Attr{}
	}
	return slog.String(slogx.ErrorKey, err.Error())
}

// OnError logs *err when it is non-nil. Defer it with the method's named
// error result:
//
//	func (s *Service) Get(ctx context.Context, id string) (_ *T, err error) {
//		defer svclog.OnError(ctx, s.logger, "get product", &err, slog.String("id", id))
//
// attrs are evaluated at the defer statement, so pass inputs, not results.
func OnError(ctx context.Context, logger *slog.Logger, op string, err *error, attrs ...slog.Attr) {
	if err == nil || *err == nil {
		return
	}
	logger.LogAttrs(ctx, slog.LevelError, op+" failed", append(attrs, Err(*err))...)
}
