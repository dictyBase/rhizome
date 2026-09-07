package server

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/dictybase/literature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateRequest(t *testing.T) {
	t.Parallel()

	t.Run("valid request", func(t *testing.T) {
		t.Parallel()
		res := validateRequest(IngestRequest{ID: "10.1000/xyz"})
		assert.True(t, E.IsRight(res))
	})

	t.Run("empty id", func(t *testing.T) {
		t.Parallel()
		res := validateRequest(IngestRequest{ID: ""})
		require.True(t, E.IsLeft(res))
		_, err := E.UnwrapError(res)
		assert.True(t, errors.Is(err, errEmptyID))
	})
}

func TestStatusFromError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		err    error
		status int
	}{
		{
			name: "article not found",
			err: literature.NewErrorWithPMID(
				literature.ErrorTypeArticleNotFound, "1", "gone",
			),
			status: http.StatusNotFound,
		},
		{
			name: "pdf not found",
			err: literature.NewErrorWithPMID(
				literature.ErrorTypePDFNotFound, "1", "gone",
			),
			status: http.StatusNotFound,
		},
		{
			name: "pdf not available",
			err: literature.NewErrorWithPMID(
				literature.ErrorTypePDFNotAvailable, "1", "gone",
			),
			status: http.StatusNotFound,
		},
		{
			name: "invalid input",
			err: literature.NewError(
				literature.ErrorTypeInvalidInput, "bad id",
			),
			status: http.StatusBadRequest,
		},
		{
			name: "rate limited",
			err: literature.NewError(
				literature.ErrorTypeRateLimit, "slow down",
			),
			status: http.StatusServiceUnavailable,
		},
		{
			name: "timeout",
			err: literature.NewError(
				literature.ErrorTypeTimeout, "too slow",
			),
			status: http.StatusGatewayTimeout,
		},
		{
			name: "network upstream",
			err: literature.NewError(
				literature.ErrorTypeNetworkError, "conn reset",
			),
			status: http.StatusBadGateway,
		},
		{
			name: "wrapped literature error",
			err: fmt.Errorf("fetch: %w", literature.NewErrorWithPMID(
				literature.ErrorTypeArticleNotFound, "1", "gone",
			)),
			status: http.StatusNotFound,
		},
		{
			name:   "bad request body",
			err:    fmt.Errorf("%w: unexpected EOF", errBadRequestBody),
			status: http.StatusBadRequest,
		},
		{
			name:   "empty id sentinel",
			err:    errEmptyID,
			status: http.StatusBadRequest,
		},
		{
			name:   "unknown",
			err:    errors.New("boom"),
			status: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.status, statusFromError(tc.err))
		})
	}
}

func TestIngestIdentifierHandler(t *testing.T) {
	t.Parallel()
	handler := IngestIdentifier(State{})

	t.Run("bad json body", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/ingest/identifier",
			strings.NewReader("{nope"),
		)
		rec := httptest.NewRecorder()
		handler(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "error")
	})

	t.Run("empty id", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/ingest/identifier",
			strings.NewReader(`{"id":""}`),
		)
		rec := httptest.NewRecorder()
		handler(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHealthHandler(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	healthHandler(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
}

func TestEncodeError(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	sink := exchange{Writer: rec, Logger: slog.New(slog.DiscardHandler)}
	enc := F.Pipe2(
		newErrorState(sink, errEmptyID),
		encodeError,
		IOE.Chain(writeResponse),
	)()
	require.True(t, E.IsRight(enc))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"error":"id must not be empty"}`, rec.Body.String())
}

// failingWriter fails on body write but records how many times the
// status line was emitted.
type failingWriter struct {
	header      http.Header
	statusCalls int
}

func (f *failingWriter) Header() http.Header { return f.header }

func (f *failingWriter) WriteHeader(int) { f.statusCalls++ }

func (f *failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("connection reset")
}

// TestErrorPathWriteFailureWritesStatusOnce drives the failure branch
// with a sink that fails mid-write and asserts one status line.
//
// Scope limit: this reaches the terminal only through encodeError, so
// it cannot observe a success-path write that fails and is then
// retried by recovery — the double-write shape itself. Exercising that
// needs ingest.Resolve to succeed, which needs live clients. The
// static gate in terminaleffect_test.go covers the shape; this test
// covers the runtime behaviour of the branch it can reach.
func TestErrorPathWriteFailureWritesStatusOnce(t *testing.T) {
	t.Parallel()
	sink := &failingWriter{header: http.Header{}}
	handler := IngestIdentifier(State{Logger: slog.New(slog.DiscardHandler)})
	handler(sink, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/ingest/identifier",
		strings.NewReader("{nope"),
	))
	assert.Equal(t, 1, sink.statusCalls)
}
