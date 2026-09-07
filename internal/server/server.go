package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	IO "github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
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

func seedState(in ServeInput) State {
	jsonLog := slog.NewJSONHandler(os.Stdout, nil)
	return State{
		Address: in.Command.String("address"),
		Port:    in.Command.Int("port"),
		Logger:  slog.New(jsonLog),
	}
}

func createEuropeClient(
	_ State,
) IOE.IOEither[error, *literature.EuropePMCClient] {
	return IOE.TryCatchError(func() (*literature.EuropePMCClient, error) {
		return literature.NewEuropePMCClient()
	})
}

func createPubMedClient(
	_ State,
) IOE.IOEither[error, *literature.Client] {
	return IOE.TryCatchError(func() (*literature.Client, error) {
		return literature.New()
	})
}

func logStartup(st State) IO.IO[struct{}] {
	return func() struct{} {
		st.Logger.Info(
			"lenscore listening",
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
