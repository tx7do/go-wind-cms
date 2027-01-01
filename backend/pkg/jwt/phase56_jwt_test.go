package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authn "github.com/tx7do/kratos-authn/engine"
)

func TestIsTokenExpired_Phase56(t *testing.T) {
	require.True(t, IsTokenExpired(nil))
	require.False(t, IsTokenExpired(&authn.AuthClaims{}))
	past := authn.AuthClaims{"exp": float64(time.Now().Add(-5 * time.Minute).Unix())}
	require.True(t, IsTokenExpired(&past))
	future := authn.AuthClaims{"exp": float64(time.Now().Add(time.Hour).Unix())}
	require.False(t, IsTokenExpired(&future))
}
