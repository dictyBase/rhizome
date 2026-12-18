// Package server wires the chi HTTP router, middleware, and handlers
// for the rhizome web service.
package server

import (
	"context"
	"log/slog"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/optics/lens"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/dictybase/literature"
	"github.com/urfave/cli/v3"
)

// ServeInput is the boundary input for the serve CLI action.
type ServeInput struct {
	Context context.Context
	Command *cli.Command
}

// State carries dependencies through the serve pipeline.
type State struct {
	Address    string
	Port       int
	Logger     *slog.Logger
	Europe     *literature.EuropePMCClient
	PubMed     *literature.Client
	NCBIAPIKey string
	NCBITool   string
	NCBIEmail  string
}

var (
	addressLens = L.MakeLens(
		func(s State) string { return s.Address },
		func(s State, v string) State { s.Address = v; return s },
	)
	portLens = L.MakeLens(
		func(s State) int { return s.Port },
		func(s State, v int) State { s.Port = v; return s },
	)
	loggerLens = L.MakeLens(
		func(s State) *slog.Logger { return s.Logger },
		func(s State, v *slog.Logger) State { s.Logger = v; return s },
	)
	europeLens = L.MakeLens(
		func(s State) *literature.EuropePMCClient { return s.Europe },
		func(s State, v *literature.EuropePMCClient) State { s.Europe = v; return s },
	)
	pubMedLens = L.MakeLens(
		func(s State) *literature.Client { return s.PubMed },
		func(s State, v *literature.Client) State { s.PubMed = v; return s },
	)
	ncbiAPIKeyLens = L.MakeLens(
		func(s State) string { return s.NCBIAPIKey },
		func(s State, v string) State { s.NCBIAPIKey = v; return s },
	)
	ncbiToolLens = L.MakeLens(
		func(s State) string { return s.NCBITool },
		func(s State, v string) State { s.NCBITool = v; return s },
	)
	ncbiEmailLens = L.MakeLens(
		func(s State) string { return s.NCBIEmail },
		func(s State, v string) State { s.NCBIEmail = v; return s },
	)
)

func defaultLogger() *slog.Logger {
	return slog.Default()
}

func addressOfLogger(value slog.Logger) *slog.Logger {
	return new(value)
}

// loggerOf returns the state's logger, falling back to slog.Default()
// when the state was built outside the serve pipeline (e.g. tests).
func loggerOf(st State) *slog.Logger {
	return F.Pipe4(
		st,
		loggerLens.Get,
		O.FromNillable2[slog.Logger],
		O.Map(addressOfLogger),
		O.GetOrElse(defaultLogger),
	)
}
