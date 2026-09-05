// Package ingest resolves literature identifiers (PubMed ID or DOI) to
// the full-text PDF URL of the article.
package ingest

import (
	"log/slog"

	L "github.com/IBM/fp-go/v2/optics/lens"
	"github.com/dictybase/literature"
)

// State carries dependencies and intermediates through the pipeline.
type State struct {
	ID      string
	Logger  *slog.Logger
	Europe  *literature.EuropePMCClient
	PubMed  *literature.Client
	Article *literature.EuropePMCArticle
	PMID    string
	Title   string
	DOI     string
	PDFURL  string
}

// Result is the JSON response payload of the ingest endpoint.
type Result struct {
	PMID   string `json:"pmid"`
	DOI    string `json:"doi,omitempty"`
	Title  string `json:"title"`
	PDFURL string `json:"pdf_url"`
}

var (
	idLens = L.MakeLens(
		func(s State) string { return s.ID },
		func(s State, v string) State { s.ID = v; return s },
	)
	articleLens = L.MakeLens(
		func(s State) *literature.EuropePMCArticle { return s.Article },
		func(s State, v *literature.EuropePMCArticle) State { s.Article = v; return s },
	)
	pmidLens = L.MakeLens(
		func(s State) string { return s.PMID },
		func(s State, v string) State { s.PMID = v; return s },
	)
	titleLens = L.MakeLens(
		func(s State) string { return s.Title },
		func(s State, v string) State { s.Title = v; return s },
	)
	doiLens = L.MakeLens(
		func(s State) string { return s.DOI },
		func(s State, v string) State { s.DOI = v; return s },
	)
	pdfURLLens = L.MakeLens(
		func(s State) string { return s.PDFURL },
		func(s State, v string) State { s.PDFURL = v; return s },
	)
)
