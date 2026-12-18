package server

import (
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	ioeutils "github.com/dictyBase/fp-go-loom/ioeitherutils"
	"github.com/dictybase/literature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func keyedState() State {
	return F.Pipe3(
		State{},
		ncbiAPIKeyLens.Set("test-key"),
		ncbiToolLens.Set("rhizome-test"),
		ncbiEmailLens.Set("test@example.com"),
	)
}

func TestPubMedOptionsEmpty(t *testing.T) {
	t.Parallel()
	assert.Empty(t, pubMedOptions(State{}))
}

func TestPubMedOptionsWithKeys(t *testing.T) {
	t.Parallel()
	assert.Len(t, pubMedOptions(keyedState()), 3)
}

func TestEuropeOptionsEmpty(t *testing.T) {
	t.Parallel()
	assert.Empty(t, europeOptions(State{}))
}

func TestEuropeOptionsWithEmail(t *testing.T) {
	t.Parallel()
	assert.Len(t, europeOptions(keyedState()), 1)
}

func TestTryNewPubMedClient(t *testing.T) {
	t.Parallel()
	effect := tryNewPubMedClient(pubMedOptions(keyedState()))
	either_ := ioeutils.ToEither[error, *literature.Client](effect)
	E.Fold(
		func(err error) *literature.Client {
			require.NoError(t, err)
			return nil
		},
		func(client *literature.Client) *literature.Client {
			assert.NotNil(t, client)
			return client
		},
	)(either_)
}

func TestTryNewEuropeClient(t *testing.T) {
	t.Parallel()
	effect := tryNewEuropeClient(europeOptions(keyedState()))
	either_ := ioeutils.ToEither[error, *literature.EuropePMCClient](effect)
	E.Fold(
		func(err error) *literature.EuropePMCClient {
			require.NoError(t, err)
			return nil
		},
		func(client *literature.EuropePMCClient) *literature.EuropePMCClient {
			assert.NotNil(t, client)
			return client
		},
	)(either_)
}

func TestLoggerOfFallback(t *testing.T) {
	t.Parallel()
	assert.NotNil(t, loggerOf(State{}))
}
