package server

import (
	"errors"
	"net/http"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/predicate"
	MO "github.com/dictyBase/fp-go-loom/matchopt"
	predord "github.com/dictyBase/fp-go-loom/predicate/ord"
	"github.com/dictybase/literature"
)

// Sentinel errors for client-side request problems (HTTP 400).
var (
	errBadRequestBody = errors.New("invalid request body")
	errEmptyID        = errors.New("id must not be empty")
)

const (
	typeArticleNotFound = string(literature.ErrorTypeArticleNotFound)
	typePDFNotFound     = string(literature.ErrorTypePDFNotFound)
	typePDFNotAvailable = string(literature.ErrorTypePDFNotAvailable)
	typeInvalidInput    = string(literature.ErrorTypeInvalidInput)
	typeRateLimit       = string(literature.ErrorTypeRateLimit)
	typeTimeout         = string(literature.ErrorTypeTimeout)
)

var (
	errType = P.ContraMap(func(e *literature.Error) string {
		return string(e.Type)
	})

	isNotFoundError = F.Pipe3(
		predord.StrEq(typeArticleNotFound),
		P.Or(predord.StrEq(typePDFNotFound)),
		P.Or(predord.StrEq(typePDFNotAvailable)),
		errType,
	)
	isInvalidInputError = F.Pipe1(
		predord.StrEq(typeInvalidInput),
		errType,
	)
	isRateLimitError = F.Pipe1(
		predord.StrEq(typeRateLimit),
		errType,
	)
	isTimeoutError = F.Pipe1(
		predord.StrEq(typeTimeout),
		errType,
	)
)

// statusFromError maps pipeline errors to HTTP status codes.
// 404 — article or PDF not found upstream; 400 — bad request;
// 503 — upstream rate limit; 504 — upstream timeout;
// 502 — other upstream failures; 500 — anything else.
func statusFromError(err error) int {
	litErr, ok := errors.AsType[*literature.Error](err)
	if ok {
		return literatureErrorStatus(litErr)
	}
	return clientErrorStatus(err)
}

func literatureErrorStatus(litErr *literature.Error) int {
	armNotFound := MO.Const(isNotFoundError, http.StatusNotFound)
	armBadRequest := MO.Const(isInvalidInputError, http.StatusBadRequest)
	armRateLimit := MO.Const(isRateLimitError, http.StatusServiceUnavailable)
	armTimeout := MO.Const(isTimeoutError, http.StatusGatewayTimeout)
	return MO.First(http.StatusBadGateway, []O.Option[int]{
		armNotFound(litErr),
		armBadRequest(litErr),
		armRateLimit(litErr),
		armTimeout(litErr),
	})
}

func clientErrorStatus(err error) int {
	isBadBody := isWrappedErr(errBadRequestBody)
	isEmpty := isWrappedErr(errEmptyID)
	armBody := MO.Const(isBadBody, http.StatusBadRequest)
	armValue := MO.Const(isEmpty, http.StatusBadRequest)
	return MO.First(http.StatusInternalServerError, []O.Option[int]{
		armBody(err),
		armValue(err),
	})
}

func isWrappedErr(sentinel error) P.Predicate[error] {
	return func(err error) bool { return errors.Is(err, sentinel) }
}

var isInternalStatus = EQ.Equals(predord.IntEq)(http.StatusInternalServerError)

// bodyMessage builds the JSON error body message. Internal errors
// hide their detail behind generic status text; everything else
// surfaces the error message.
func bodyMessage(s errorState) string {
	return MO.First(s.Err.Error(), []O.Option[string]{
		MO.Const(isInternalStatus, http.StatusText(http.StatusInternalServerError))(s.Status),
	})
}
