package ingest

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dictybase/literature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	E "github.com/IBM/fp-go/v2/either"
	ioeutils "github.com/dictyBase/fp-go-loom/ioeitherutils"
)

// fakePubMed stubs pubMedClient; every method returns the configured
// value/err pair, so each test drives exactly one NCBI outcome.
type fakePubMed struct {
	article *literature.Article
	result  *literature.SearchResult
	pdf     *literature.PDF
	err     error
}

func (f *fakePubMed) GetArticle(string) (*literature.Article, error) {
	return f.article, f.err
}

func (f *fakePubMed) Search(
	string, ...literature.SearchOption,
) (*literature.SearchResult, error) {
	return f.result, f.err
}

func (f *fakePubMed) GetPDF(string) (*literature.PDF, error) {
	return f.pdf, f.err
}

func testState(pub pubMedClient) State {
	return State{
		ID:     "40602797",
		Logger: slog.New(slog.DiscardHandler),
		PubMed: pub,
	}
}

const (
	testPMID  = "40602797"
	testDOI   = "10.1111/gtc.70037"
	testTitle = "Effect of Retinal on Dictyostelium Cells During Development."
	testPDF   = "https://example.org/ncbi.pdf"
)

func TestNcbiByPMIDSetsArticleFields(t *testing.T) {
	t.Parallel()
	st := testState(&fakePubMed{article: &literature.Article{
		PMID: testPMID, Title: testTitle, DOI: testDOI,
	}})
	got, err := E.UnwrapError(
		ioeutils.ToEither(ncbiByPMID(st)),
	)
	require.NoError(t, err)
	assert.Equal(t, testPMID, got.PMID)
	assert.Equal(t, testTitle, got.Title)
	assert.Equal(t, testDOI, got.DOI)
}

func TestNcbiByDOISetsArticleFields(t *testing.T) {
	t.Parallel()
	st := testState(&fakePubMed{result: &literature.SearchResult{
		Articles: []*literature.Article{{
			PMID: testPMID, Title: testTitle, DOI: testDOI,
		}},
	}})
	got, err := E.UnwrapError(
		ioeutils.ToEither(ncbiByDOI(st)),
	)
	require.NoError(t, err)
	assert.Equal(t, testPMID, got.PMID)
	assert.Equal(t, testTitle, got.Title)
	assert.Equal(t, testDOI, got.DOI)
}

func TestNcbiByDOIEmptyResultIsLeft(t *testing.T) {
	t.Parallel()
	st := testState(&fakePubMed{result: &literature.SearchResult{}})
	_, err := E.UnwrapError(
		ioeutils.ToEither(ncbiByDOI(st)),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "article not found in PubMed")
}

func TestResolveNCBISuccess(t *testing.T) {
	t.Parallel()
	st := testState(&fakePubMed{
		article: &literature.Article{
			PMID: testPMID, Title: testTitle, DOI: testDOI,
		},
		pdf: &literature.PDF{URL: testPDF},
	})
	got, err := E.UnwrapError(
		ioeutils.ToEither(Resolve(st)),
	)
	require.NoError(t, err)
	assert.Equal(t, testPMID, got.PMID)
	assert.Equal(t, testTitle, got.Title)
	assert.Equal(t, testDOI, got.DOI)
	assert.Equal(t, testPDF, got.PDFURL)
}

// TestResolveFallsBackToEuropePMCOnNCBIFailure pins the OrElse
// position: any NCBI failure must divert to EuropePMC, which here is
// a hermetic httptest server.
func TestResolveFallsBackToEuropePMCOnNCBIFailure(t *testing.T) {
	t.Parallel()
	const europeFixture = `{
		"version": "6.9",
		"hitCount": 1,
		"resultList": {"result": [{
			"id": "40602797", "source": "MED", "pmid": "40602797",
			"doi": "10.1111/gtc.70037",
			"title": "Effect of Retinal on Dictyostelium Cells During Development.",
			"hasPDF": "Y",
			"fullTextUrlList": {"fullTextUrl": [{
				"availability": "Open access",
				"availabilityCode": "OA",
				"documentStyle": "pdf",
				"site": "PMC",
				"url": "https://example.org/article.pdf"
			}]}
		}]}
	}`
	europeSrv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(europeFixture))
		},
	))
	t.Cleanup(func() { europeSrv.Close() })

	europe, err := literature.NewEuropePMCClient(
		literature.WithEuropePMCHTTPClient(europeSrv.Client()),
		literature.WithEuropePMCBaseURL(europeSrv.URL),
	)
	require.NoError(t, err)

	st := State{
		ID:     testPMID,
		Logger: slog.New(slog.DiscardHandler),
		PubMed: &fakePubMed{err: assert.AnError}, // NCBI always fails
		Europe: europe,
	}
	got, err := E.UnwrapError(
		ioeutils.ToEither(Resolve(st)),
	)
	require.NoError(t, err)
	assert.Equal(t, testPMID, got.PMID)
	assert.Equal(t, testDOI, got.DOI)
	assert.Equal(t, testTitle, got.Title)
	assert.Equal(t, "https://example.org/article.pdf", got.PDFURL)
}
