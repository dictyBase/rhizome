package ingest

import (
	"fmt"

	A "github.com/IBM/fp-go/v2/array"
	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/dictybase/literature"
)

// ncbiByPMID fetches the article for a PMID directly from PubMed.
func ncbiByPMID(st State) IOE.IOEither[error, *literature.Article] {
	return F.Pipe1(
		IOE.TryCatchError(func() (*literature.Article, error) {
			return st.PubMed.GetArticle(st.ID)
		}),
		IOE.MapLeft[*literature.Article](func(err error) error {
			return fmt.Errorf("get article by PMID %s: %w", st.ID, err)
		}),
	)
}

// ncbiByDOI searches PubMed by DOI and takes the first hit.
func ncbiByDOI(st State) IOE.IOEither[error, *literature.Article] {
	return F.Pipe2(
		IOE.TryCatchError(func() (*literature.SearchResult, error) {
			return st.PubMed.Search(
				fmt.Sprintf("%s[doi]", st.ID),
				literature.WithLimit(1),
			)
		}),
		IOE.MapLeft[*literature.SearchResult](func(err error) error {
			return fmt.Errorf("search PubMed by DOI %s: %w", st.ID, err)
		}),
		IOE.ChainEitherK(F.Flow2(
			searchResultArticles,
			E.FromOption[*literature.Article](func() error {
				return literature.NewErrorWithDOI(
					literature.ErrorTypeArticleNotFound,
					st.ID,
					"article not found in PubMed",
				)
			}),
		)),
	)
}

func searchResultArticles(
	res *literature.SearchResult,
) O.Option[*literature.Article] {
	return A.Head(res.Articles)
}

func ncbiPDF(st State) IOE.IOEither[error, State] {
	return F.Pipe2(
		IOE.TryCatchError(func() (*literature.PDF, error) {
			return st.PubMed.GetPDF(st.PMID)
		}),
		IOE.MapLeft[*literature.PDF](func(err error) error {
			return literature.WrapErrorWithPMID(
				literature.ErrorTypePDFNotAvailable,
				st.PMID,
				"PDF not available through NCBI",
				err,
			)
		}),
		IOE.Map[error](func(p *literature.PDF) State {
			return pdfURLLens.Set(p.URL)(st)
		}),
	)
}
