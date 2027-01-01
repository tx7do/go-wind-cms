package driver

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDriverParseAndRegister_Phase56(t *testing.T) {
	d := &kratosDriver{}
	d.RegisterAddrResolver()

	// No // with /
	srv, m, err := d.ParseServerMethod("svc/pkg.Svc/Method")
	require.NoError(t, err)
	require.Equal(t, "svc", srv)
	require.Equal(t, "/pkg.Svc/Method", m)

	// No // without /
	_, _, err = d.ParseServerMethod("noslash")
	require.Error(t, err)

	// With scheme://host/svc/method
	srv, m, err = d.ParseServerMethod("discovery:///svc/pkg.Svc/Method")
	require.NoError(t, err)
	require.Equal(t, "discovery:///svc", srv)
	require.Equal(t, "/pkg.Svc/Method", m)
}
