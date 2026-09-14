package ingest

import (
	A "github.com/IBM/fp-go/v2/array"
	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	IO "github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	P "github.com/IBM/fp-go/v2/predicate"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/dictybase/literature"
)

var (
	// isDOI mirrors the DOI heuristic of the literature cli-tool
	// example: contains "/" or starts with "10.".
	isDOI = F.Pipe1(
		P.Or(S.Includes("/"))(S.HasPrefix("10.")),
		P.ContraMap(idLens.Get),
	)

	resolveNCBI   = P.Fold(ncbiByPMID, ncbiByDOI)
	resolveEurope = P.Fold(europeByPMID, europeByDOI)
)

// Resolve fetches the article for the identifier in state and extracts
// its full-text PDF URL. NCBI (PubMed + PMC) is tried first; any
// failure falls back to EuropePMC.
func Resolve(st State) IOE.IOEither[error, Result] {
	return F.Pipe5(
		IOE.Of[error](st),
		IOE.Chain(resolveNCBI(isDOI)),
		// one shared article→State projection for both NCBI branches
		IOE.Map[error](func(a *literature.Article) State {
			return F.Pipe3(
				st,
				pmidLens.Set(a.PMID),
				titleLens.Set(a.Title),
				doiLens.Set(a.DOI),
			)
		}),
		IOE.Chain(ncbiPDF),
		// article *or* PDF failure diverts to EuropePMC
		IOE.OrElse(F.Bind1st(europeFallback, st)),
		IOE.Map[error](toResult),
	)
}

func europeFallback(st State, err error) IOE.IOEither[error, State] {
	return F.Pipe2(
		IOE.Of[error](st),
		IOE.ChainFirstIOK[error](F.Bind2nd(logNCBIFailure, err)),
		IOE.Chain(europeFlow),
	)
}

func logNCBIFailure(st State, err error) IO.IO[struct{}] {
	return func() struct{} {
		st.Logger.Warn(
			"NCBI resolution failed, trying EuropePMC",
			"id", st.ID,
			"error", err.Error(),
		)
		return struct{}{}
	}
}

func europeFlow(st State) IOE.IOEither[error, State] {
	return F.Pipe2(
		IOE.Of[error](st),
		IOE.Chain(europeArticle),
		IOE.Chain(europePDF),
	)
}

func europeArticle(st State) IOE.IOEither[error, State] {
	return F.Pipe1(
		IOE.Of[error](st),
		IOE.Chain(resolveEurope(isDOI)),
	)
}

func europeByPMID(st State) IOE.IOEither[error, State] {
	return europeArticleBy((*literature.EuropePMCClient).GetArticle, st)
}

func europeByDOI(st State) IOE.IOEither[error, State] {
	return europeArticleBy((*literature.EuropePMCClient).GetArticleByDOI, st)
}

func europeArticleBy(
	fetch func(*literature.EuropePMCClient, string) (*literature.EuropePMCArticle, error),
	st State,
) IOE.IOEither[error, State] {
	return F.Pipe1(
		IOE.TryCatchError(func() (*literature.EuropePMCArticle, error) {
			return fetch(st.Europe, st.ID)
		}),
		IOE.Map[error](func(a *literature.EuropePMCArticle) State {
			return articleLens.Set(a)(st)
		}),
	)
}

func europePDF(st State) IOE.IOEither[error, State] {
	return F.Pipe2(
		IOE.TryCatchError(func() ([]literature.EuropePMCFullTextURL, error) {
			return st.Europe.GetPDFURLs(st.Article.PMID)
		}),
		IOE.ChainEitherK(F.Flow2(
			A.Head,
			E.FromOption[literature.EuropePMCFullTextURL](noPDFURLError),
		)),
		IOE.Map[error](func(u literature.EuropePMCFullTextURL) State {
			return F.Pipe4(
				st,
				pmidLens.Set(st.Article.PMID),
				titleLens.Set(st.Article.Title),
				doiLens.Set(st.Article.DOI),
				pdfURLLens.Set(u.URL),
			)
		}),
	)
}

func noPDFURLError() error {
	return literature.NewError(
		literature.ErrorTypePDFNotFound,
		"no PDF URL listed for article",
	)
}

func toResult(st State) Result {
	return Result{
		PMID:   st.PMID,
		DOI:    st.DOI,
		Title:  st.Title,
		PDFURL: st.PDFURL,
	}
}
