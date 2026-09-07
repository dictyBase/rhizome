package server

import (
	"fmt"
	"io"
	"net/http"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IO "github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	IOf "github.com/IBM/fp-go/v2/ioeither/file"
	J "github.com/IBM/fp-go/v2/json"
	L "github.com/IBM/fp-go/v2/optics/lens"
	P "github.com/IBM/fp-go/v2/predicate"
	S "github.com/IBM/fp-go/v2/string"
	ioeutils "github.com/dictyBase/fp-go-loom/ioeitherutils"
	"github.com/dictybase/lenscore/internal/ingest"
)

// IngestRequest is the JSON body of POST /api/v1/ingest/identifier.
// The id is either a DOI (contains "/" or starts with "10.") or a
// PubMed ID; the kind is detected automatically.
type IngestRequest struct {
	ID string `json:"id"`
}

var hasID = F.Pipe1(
	S.IsNonEmpty,
	P.ContraMap(func(r IngestRequest) string { return r.ID }),
)

// toIngestState builds the ingest state from the request body and the
// shared server state.
func toIngestState(st State, req IngestRequest) ingest.State {
	return ingest.State{
		ID:     req.ID,
		Logger: st.Logger,
		Europe: st.Europe,
		PubMed: st.PubMed,
	}
}

// IngestIdentifier handles POST /api/v1/ingest/identifier.
//
// Both the success and the failure branch converge on encodedResponse
// before anything is written, so a single terminal write serves either
// outcome and no request can emit two responses.
func IngestIdentifier(st State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// sink is the per-request response target and logger, captured
		// once and threaded into both branches.
		sink := exchange{Writer: w, Logger: loggerOf(st)}
		F.Pipe9(
			r,
			// read the body and unmarshal it into IngestRequest
			decodeRequest,
			// reject a missing id before any upstream call
			IOE.ChainEitherK(validateRequest),
			// combine the request with server deps into ingest.State
			IOE.Map[error](F.Bind1st(toIngestState, st)),
			// run the ingest pipeline against Europe PMC / PubMed
			IOE.Chain(ingest.Resolve),
			// wrap the result as a 200 response envelope
			IOE.Map[error](F.Bind1st(okResponse, sink)),
			// serialize it; a marshalling failure becomes a Left
			IOE.ChainEitherK(encodeResponse[ingest.Result]),
			// funnel every failure above into an encoded error response
			// (status, logging, JSON body); a Right passes through
			IOE.OrElse(F.Flow2(F.Bind1st(newErrorState, sink), encodeError)),
			// the one place headers, status, and body reach the writer
			IOE.Chain(writeResponse),
			// force the lazy IOEither at the handler edge
			ioeutils.ToEither[error, int],
		)
	}
}

func decodeRequest(r *http.Request) IOE.IOEither[error, IngestRequest] {
	return F.Pipe3(
		IOE.Of[error](r.Body),
		IOf.ReadAll[io.ReadCloser],
		IOE.ChainEitherK(J.Unmarshal[IngestRequest]),
		IOE.MapLeft[IngestRequest](func(err error) error {
			return fmt.Errorf("%w: %s", errBadRequestBody, err)
		}),
	)
}

func validateRequest(req IngestRequest) E.Either[error, IngestRequest] {
	return F.Pipe1(
		req,
		E.FromPredicate(
			hasID,
			F.Constant1[IngestRequest](errEmptyID),
		),
	)
}

// okResponse wraps a successful ingest result in a response envelope.
func okResponse(sink exchange, res ingest.Result) jsonResponse[ingest.Result] {
	return jsonResponse[ingest.Result]{
		Sink:   sink,
		Status: http.StatusOK,
		Body:   res,
	}
}

// errorBody is the JSON payload of a failed request.
type errorBody struct {
	Error string `json:"error"`
}

// errorState accumulates everything the failure response needs; the
// writeError pipeline enriches it step by step.
type errorState struct {
	Sink   exchange
	Err    error
	Status int
	Body   string
}

var (
	statusLens = L.MakeLens(
		func(s errorState) int { return s.Status },
		func(s errorState, v int) errorState { s.Status = v; return s },
	)
	bodyLens = L.MakeLens(
		func(s errorState) string { return s.Body },
		func(s errorState, v string) errorState { s.Body = v; return s },
	)
)

// deriveStatus fills the HTTP status from the error.
func deriveStatus(s errorState) errorState {
	return statusLens.Set(F.Pipe1(s.Err, statusFromError))(s)
}

// deriveBody fills the response message.
func deriveBody(s errorState) errorState {
	return bodyLens.Set(F.Pipe1(s, bodyMessage))(s)
}

// newErrorState seeds the failure pipeline from the request sink and
// the error that ended it.
func newErrorState(sink exchange, err error) errorState {
	return errorState{Sink: sink, Err: err}
}

// logIngest is a lazy tap that logs the failure with the derived status.
func logIngest(s errorState) IO.IO[struct{}] {
	return func() struct{} {
		s.Sink.Logger.Error(
			"ingest failed",
			"error", s.Err.Error(),
			"status", s.Status,
		)
		return struct{}{}
	}
}

// toErrorResponse projects the enriched failure state onto the shared
// response envelope.
func toErrorResponse(s errorState) jsonResponse[errorBody] {
	return jsonResponse[errorBody]{
		Sink:   s.Sink,
		Status: s.Status,
		Body:   errorBody{Error: s.Body},
	}
}

// encodeError turns a failed request into a serialized response. It
// never writes, so a write failure cannot trigger a second response.
func encodeError(s errorState) IOE.IOEither[error, encodedResponse] {
	return F.Pipe6(
		s,
		deriveStatus,
		deriveBody,
		IOE.Of[error],
		IOE.ChainFirstIOK[error](logIngest),
		IOE.Map[error](toErrorResponse),
		IOE.ChainEitherK(encodeResponse[errorBody]),
	)
}
