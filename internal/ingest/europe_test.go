package ingest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dictybase/literature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	E "github.com/IBM/fp-go/v2/either"
	ioeutils "github.com/dictyBase/fp-go-loom/ioeitherutils"
)

// newEuropeTestServer serves one JSON fixture for every request, which
// is all EuropePMC needs: GetArticle, GetArticleByDOI, and GetPDFURLs
// (which re-fetches the article internally) all hit the same /search
// endpoint with different query params.
func newEuropeTestServer(t *testing.T, fixture string) *literature.EuropePMCClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(fixture))
		},
	))
	t.Cleanup(srv.Close)

	client, err := literature.NewEuropePMCClient(
		literature.WithEuropePMCBaseURL(srv.URL),
	)
	require.NoError(t, err)

	return client
}

const europeArticleFixture = `{
	"version": "6.9",
	"hitCount": 1,
	"resultList": {"result": [{
		"id": "40602797", "source": "MED", "pmid": "40602797",
		"doi": "10.1111/gtc.70037",
		"title": "Effect of Retinal on Dictyostelium Cells During Development.",
		"hasPDF": "N"
	}]}
}`

func TestEuropeByDOISetsArticleFields(t *testing.T) {
	t.Parallel()
	st := testState(&fakePubMed{err: assert.AnError}) // PubMed unused here
	st.ID = testDOI
	st.Europe = newEuropeTestServer(t, europeArticleFixture)

	got, err := E.UnwrapError(
		ioeutils.ToEither(europeByDOI(st)),
	)
	require.NoError(t, err)
	require.NotNil(t, got.Article)
	assert.Equal(t, testPMID, got.Article.PMID)
	assert.Equal(t, testTitle, got.Article.Title)
	assert.Equal(t, testDOI, got.Article.DOI)
}

// TestResolveEuropePDFUnavailableIsLeft pins the terminal Left: when
// NCBI fails and the EuropePMC article has no PDF (hasPDF "N"),
// GetPDFURLs errors and Resolve surfaces it — there is no third
// fallback.
func TestResolveEuropePDFUnavailableIsLeft(t *testing.T) {
	t.Parallel()
	st := testState(&fakePubMed{err: assert.AnError}) // NCBI always fails
	st.Europe = newEuropeTestServer(t, europeArticleFixture)

	_, err := E.UnwrapError(
		ioeutils.ToEither(Resolve(st)),
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PDF not available")
}
