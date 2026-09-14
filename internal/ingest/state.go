// Package ingest resolves literature identifiers (PubMed ID or DOI) to
// the full-text PDF URL of the article.
package ingest

import (
	"log/slog"

	L "github.com/IBM/fp-go/v2/optics/lens"
	"github.com/dictybase/literature"
)

// pubMedClient is the subset of *literature.Client used by the NCBI
// pipeline. The interface exists only to stub NCBI in tests: literature
// v0.1.1 has no working base-URL override for efetch/esearch, and its
// PDF service always hits S3, so the concrete client cannot be exercised
// hermetically. *literature.Client satisfies it.
type pubMedClient interface {
	GetArticle(pmid string) (*literature.Article, error)
	Search(
		query string, opts ...literature.SearchOption,
	) (*literature.SearchResult, error)
	GetPDF(pmid string) (*literature.PDF, error)
}

// State carries dependencies and intermediates through the pipeline.
type State struct {
	ID      string
	Logger  *slog.Logger
	Europe  *literature.EuropePMCClient
	PubMed  pubMedClient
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
