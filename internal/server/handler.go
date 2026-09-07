package server

import (
	"fmt"
	"io"
	"net/http"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	IOf "github.com/IBM/fp-go/v2/ioeither/file"
	J "github.com/IBM/fp-go/v2/json"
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
func IngestIdentifier(st State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		F.Pipe6(
			r,
			decodeRequest,
			IOE.ChainEitherK(validateRequest),
			IOE.Map[error](F.Bind1st(toIngestState, st)),
			IOE.Chain(ingest.Resolve),
			ioeutils.ToEither[error, ingest.Result],
			E.Fold(
				func(err error) int { return writeError(w, st, err) },
				F.Bind1st(writeResult, w),
			),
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

func writeResult(w http.ResponseWriter, res ingest.Result) int {
	writeJSON(w, http.StatusOK, res)
	return http.StatusOK
}

func writeError(w http.ResponseWriter, st State, err error) int {
	status := statusFromError(err)
	loggerOf(st).Error(
		"ingest failed",
		"error", err.Error(),
		"status", status,
	)
	writeJSON(w, status, errorResponse(status, err))
	return status
}
