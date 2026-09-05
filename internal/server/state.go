// Package server wires the chi HTTP router, middleware, and handlers
// for the lenscore web service.
package server

import (
	"context"
	"log/slog"

	L "github.com/IBM/fp-go/v2/optics/lens"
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
	Address string
	Port    int
	Logger  *slog.Logger
	Europe  *literature.EuropePMCClient
	PubMed  *literature.Client
}

var (
	europeLens = L.MakeLens(
		func(s State) *literature.EuropePMCClient { return s.Europe },
		func(s State, v *literature.EuropePMCClient) State { s.Europe = v; return s },
	)
	pubMedLens = L.MakeLens(
		func(s State) *literature.Client { return s.PubMed },
		func(s State, v *literature.Client) State { s.PubMed = v; return s },
	)
)

// loggerOf returns the state's logger, falling back to slog.Default()
// when the state was built outside the serve pipeline (e.g. tests).
func loggerOf(st State) *slog.Logger {
	if st.Logger == nil {
		return slog.Default()
	}
	return st.Logger
}
