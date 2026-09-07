package server

import (
	"testing"

	pipelinecheck "github.com/dictyBase/fp-go-loom/pipelinecheck"
)

// TestTerminalEffect guards the response boundary: writeResponse and
// its two sub-effects must be reached from exactly one place in a
// pipeline. It fails if a fold emits from both arms, or if recovery is
// placed around a step that has already written.
func TestTerminalEffect(t *testing.T) {
	t.Parallel()
	pipelinecheck.RequireTerminalEffect(t, pipelinecheck.Config{
		Roots: []string{"../.."},
		TerminalFunctions: []string{
			"writeResponse",
			"writeHead",
			"sendBody",
		},
	})
}
