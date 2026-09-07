package server

import (
	"log/slog"
	"maps"
	"net/http"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/http/content"
	HH "github.com/IBM/fp-go/v2/http/headers"
	IO "github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	J "github.com/IBM/fp-go/v2/json"
	O "github.com/IBM/fp-go/v2/option"
)

// exchange is the per-request sink: where the response is written and
// where failures are logged.
type exchange struct {
	Writer http.ResponseWriter
	Logger *slog.Logger
}

// jsonResponse is a status plus a typed payload, before serialization.
type jsonResponse[A any] struct {
	Sink   exchange
	Status int
	Body   A
}

// encodedResponse is a fully serialized response ready to be written.
type encodedResponse struct {
	Sink    exchange
	Status  int
	Headers http.Header
	Body    []byte
}

// jsonHeaders is the header set shared by every response, built with
// the fp-go header lens and content-type constant.
var jsonHeaders = F.Pipe1(
	http.Header{},
	HH.AtValue(HH.ContentType).Set(O.Of(content.JSON)),
)

// withBody pairs a serialized body with its response envelope.
func withBody[A any](res jsonResponse[A], body []byte) encodedResponse {
	return encodedResponse{
		Sink:    res.Sink,
		Status:  res.Status,
		Headers: jsonHeaders,
		Body:    body,
	}
}

// encodeResponse serializes the payload so a marshalling failure
// surfaces as a Left instead of a silently truncated write.
func encodeResponse[A any](
	res jsonResponse[A],
) E.Either[error, encodedResponse] {
	return F.Pipe2(
		res.Body,
		J.Marshal[A],
		E.Map[error](F.Bind1st(withBody[A], res)),
	)
}

// writeHead emits the response head: headers merged into the writer's
// live map, then the status line. Both are infallible and inseparable
// (WriteHeader freezes the header map), so they form one IO tap.
func writeHead(res encodedResponse) IO.IO[IO.Void] {
	return IO.FromImpure(func() {
		maps.Copy(res.Sink.Writer.Header(), res.Headers)
		res.Sink.Writer.WriteHeader(res.Status)
	})
}

// sendBody writes the payload; the byte count is dropped in favour of
// the status, which is what callers report.
func sendBody(res encodedResponse) IOE.IOEither[error, int] {
	return F.Pipe1(
		IOE.TryCatchError(func() (int, error) {
			return res.Sink.Writer.Write(res.Body)
		}),
		IOE.MapTo[error, int](res.Status),
	)
}

// writeResponse is the only function that touches the ResponseWriter:
// infallible head first, then the fallible body.
func writeResponse(res encodedResponse) IOE.IOEither[error, int] {
	return F.Pipe2(
		IOE.Of[error](res),
		IOE.ChainFirstIOK[error](writeHead),
		IOE.Chain(sendBody),
	)
}

// respondJSON encodes then writes in one step; used by handlers that
// have no separate failure branch.
func respondJSON[A any](res jsonResponse[A]) IOE.IOEither[error, int] {
	return F.Pipe3(
		res,
		encodeResponse[A],
		IOE.FromEither[error, encodedResponse],
		IOE.Chain(writeResponse),
	)
}
