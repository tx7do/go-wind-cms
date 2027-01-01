package graphql

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
)

func TestResolverHelpersAndNilGuards_Phase51(t *testing.T) {
	r := NewResolver(nil, nil, nil, nil)
	require.NotNil(t, r)
	q := r.Query()
	require.NotNil(t, q)

	// Post / Page with neither id nor slug return nil, nil
	p, err := q.Post(context.Background(), nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, p)

	pg, err := q.Page(context.Background(), nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, pg)

	// Helpers
	require.Equal(t, "", optStrVal(nil))
	require.Equal(t, "en", optStrVal(trans.Ptr("en")))
	require.Equal(t, 1, normPage(nil))
	require.Equal(t, 3, normPage(trans.Ptr(3)))
	require.Equal(t, -5, clampInt(-5))
	require.Equal(t, 42, clampInt(42))
	require.Equal(t, "b", *firstNonEmptyStr("", "b", "c"))
	require.Nil(t, optBool(nil))
	require.True(t, *optBool(trans.Ptr(true)))
	id, err := parseID("123")
	require.NoError(t, err)
	require.Equal(t, int64(123), id)
	_, err = parseID("bad")
	require.Error(t, err)
}
