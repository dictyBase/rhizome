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

// ncbiFlow resolves the identifier through NCBI E-utilities (PubMed +
// PMC): direct lookup for a PMID, DOI search for a DOI.
func ncbiFlow(st State) IOE.IOEither[error, State] {
	return F.Pipe2(
		IOE.Of[error](st),
		IOE.Chain(ncbiArticle),
		IOE.Chain(ncbiPDF),
	)
}

func ncbiArticle(st State) IOE.IOEither[error, State] {
	return F.Pipe1(
		IOE.Of[error](st),
		IOE.Chain(resolveNCBI(isDOI)),
	)
}

func ncbiByPMID(st State) IOE.IOEither[error, State] {
	return F.Pipe1(
		IOE.TryCatchError(func() (*literature.Article, error) {
			return st.PubMed.GetArticle(st.ID)
		}),
		IOE.Map[error](func(a *literature.Article) State {
			return F.Pipe3(
				st,
				pmidLens.Set(a.PMID),
				titleLens.Set(a.Title),
				doiLens.Set(a.DOI),
			)
		}),
	)
}

func ncbiByDOI(st State) IOE.IOEither[error, State] {
	return F.Pipe2(
		IOE.TryCatchError(func() (*literature.SearchResult, error) {
			return st.PubMed.Search(
				fmt.Sprintf("%s[doi]", st.ID),
				literature.WithLimit(1),
			)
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
		IOE.Map[error](func(a *literature.Article) State {
			return F.Pipe3(
				st,
				pmidLens.Set(a.PMID),
				titleLens.Set(a.Title),
				doiLens.Set(a.DOI),
			)
		}),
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
