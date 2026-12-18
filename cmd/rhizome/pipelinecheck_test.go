package main

import (
	"testing"

	loomcheck "github.com/dictyBase/fp-go-loom/loomcheck"
	pipelinecheck "github.com/dictyBase/fp-go-loom/pipelinecheck"
)

func TestPipelineContinuity(t *testing.T) {
	t.Parallel()
	pipelinecheck.Require(t, pipelinecheck.Config{
		Roots:                []string{"."},
		RequirePointFreeSeed: true,
	})
}

func TestNoHandRolledPredicates(t *testing.T) {
	t.Parallel()
	loomcheck.Require(t, loomcheck.Config{Roots: []string{"../.."}})
}
