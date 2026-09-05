package server

import (
	"log/slog"
	"net/http"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/go-chi/chi/v5/middleware"
)

// slogFormatter adapts chi's request logger to slog JSON output on
// stdout so access logs can be consumed for analysis.
type slogFormatter struct {
	logger *slog.Logger
}

func (f slogFormatter) NewLogEntry(r *http.Request) middleware.LogEntry {
	reqID := F.Pipe1(r.Context(), middleware.GetReqID)
	f.logger.Info(
		"request started",
		"request_id", reqID,
		"method", r.Method,
		"path", r.URL.Path,
		"remote_addr", r.RemoteAddr,
	)
	return slogLogEntry{logger: f.logger, requestID: reqID}
}

type slogLogEntry struct {
	logger    *slog.Logger
	requestID string
}

func (e slogLogEntry) Write(status, bytes int, _ http.Header, elapsed time.Duration, _ any) {
	e.logger.Info(
		"request completed",
		"request_id", e.requestID,
		"status", status,
		"bytes", bytes,
		"elapsed_ms", elapsed.Milliseconds(),
	)
}

func (e slogLogEntry) Panic(v any, stack []byte) {
	e.logger.Error(
		"request panicked",
		"request_id", e.requestID,
		"panic", v,
		"stack", string(stack),
	)
}
