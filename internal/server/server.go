package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	IO "github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	O "github.com/IBM/fp-go/v2/option"
	S "github.com/IBM/fp-go/v2/string"
	arrutils "github.com/dictyBase/fp-go-loom/array"
	ioeutils "github.com/dictyBase/fp-go-loom/ioeitherutils"
	"github.com/dictybase/literature"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const serverTimeout = 60 * time.Second

// Serve builds the server state, binds clients, and starts listening.
func Serve(in ServeInput) IOE.IOEither[error, State] {
	return F.Pipe5(
		IOE.Of[error](in),
		IOE.Map[error](seedState),
		IOE.Bind(europeLens.Set, createEuropeClient),
		IOE.Bind(pubMedLens.Set, createPubMedClient),
		IOE.ChainFirstIOK[error](logStartup),
		IOE.Chain(listenAndServe),
	)
}

func newStdoutHandler(w *os.File) slog.Handler {
	return slog.NewJSONHandler(w, nil)
}

func newStdoutLogger(w *os.File) *slog.Logger {
	return F.Pipe2(w, newStdoutHandler, slog.New)
}

func seedState(in ServeInput) State {
	return F.Pipe6(
		State{},
		addressLens.Set(in.Command.String("address")),
		portLens.Set(in.Command.Int("port")),
		loggerLens.Set(newStdoutLogger(os.Stdout)),
		ncbiAPIKeyLens.Set(in.Command.String("ncbi-api-key")),
		ncbiToolLens.Set(in.Command.String("ncbi-tool")),
		ncbiEmailLens.Set(in.Command.String("ncbi-email")),
	)
}

func apiKeyOption(value string) O.Option[literature.Option] {
	return F.Pipe2(value, O.FromPredicate(S.IsNonEmpty), O.Map(literature.WithAPIKey))
}

func toolOption(value string) O.Option[literature.Option] {
	return F.Pipe2(value, O.FromPredicate(S.IsNonEmpty), O.Map(literature.WithTool))
}

func emailOption(value string) O.Option[literature.Option] {
	return F.Pipe2(value, O.FromPredicate(S.IsNonEmpty), O.Map(literature.WithEmail))
}

func europeEmailOption(value string) O.Option[literature.EuropePMCOption] {
	return F.Pipe2(
		value,
		O.FromPredicate(S.IsNonEmpty),
		O.Map(literature.WithEuropePMCEmail),
	)
}

func pubMedOptions(st State) []literature.Option {
	return F.Pipe1(
		A.From(
			F.Pipe2(st, ncbiAPIKeyLens.Get, apiKeyOption),
			F.Pipe2(st, ncbiToolLens.Get, toolOption),
			F.Pipe2(st, ncbiEmailLens.Get, emailOption),
		),
		arrutils.Compact[literature.Option],
	)
}

func europeOptions(st State) []literature.EuropePMCOption {
	return F.Pipe1(
		A.Of(F.Pipe2(st, ncbiEmailLens.Get, europeEmailOption)),
		arrutils.Compact[literature.EuropePMCOption],
	)
}

func pubMedClientErr(err error) error {
	return fmt.Errorf("error creating literature pubmed client: %w", err)
}

func europeClientErr(err error) error {
	return fmt.Errorf("error creating literature Europe PMC client: %w", err)
}

func tryNewPubMedClient(
	opts []literature.Option,
) IOE.IOEither[error, *literature.Client] {
	return F.Pipe1(
		IOE.TryCatchError(func() (*literature.Client, error) {
			return literature.New(opts...)
		}),
		IOE.MapLeft[*literature.Client](pubMedClientErr),
	)
}

func tryNewEuropeClient(
	opts []literature.EuropePMCOption,
) IOE.IOEither[error, *literature.EuropePMCClient] {
	return F.Pipe1(
		IOE.TryCatchError(func() (*literature.EuropePMCClient, error) {
			return literature.NewEuropePMCClient(opts...)
		}),
		IOE.MapLeft[*literature.EuropePMCClient](europeClientErr),
	)
}

func createEuropeClient(
	st State,
) IOE.IOEither[error, *literature.EuropePMCClient] {
	return F.Pipe2(
		IOE.Of[error](st),
		IOE.Map[error](europeOptions),
		IOE.Chain(tryNewEuropeClient),
	)
}

func createPubMedClient(
	st State,
) IOE.IOEither[error, *literature.Client] {
	return F.Pipe2(
		IOE.Of[error](st),
		IOE.Map[error](pubMedOptions),
		IOE.Chain(tryNewPubMedClient),
	)
}

func logStartup(st State) IO.IO[struct{}] {
	return func() struct{} {
		st.Logger.Info(
			"rhizome listening",
			"address", st.Address,
			"port", st.Port,
		)
		return struct{}{}
	}
}

func listenAndServe(st State) IOE.IOEither[error, State] {
	return F.Pipe1(
		IOE.TryCatchError(func() (State, error) {
			addr := fmt.Sprintf("%s:%d", st.Address, st.Port)
			return st, http.ListenAndServe(addr, newRouter(st))
		}),
		IOE.MapLeft[State](func(err error) error {
			return fmt.Errorf(
				"server listen %s:%d: %w",
				st.Address,
				st.Port,
				err,
			)
		}),
	)
}

func newRouter(st State) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RequestLogger(slogFormatter{logger: st.Logger}))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(serverTimeout))

	r.Get("/healthz", healthHandler)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/ingest/identifier", IngestIdentifier(st))
	})
	return r
}

// healthBody is the JSON payload of GET /healthz.
type healthBody struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	F.Pipe2(
		jsonResponse[healthBody]{
			Sink:   exchange{Writer: w},
			Status: http.StatusOK,
			Body:   healthBody{Status: "ok"},
		},
		respondJSON[healthBody],
		ioeutils.ToEither[error, int],
	)
}
