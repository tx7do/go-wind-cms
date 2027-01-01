package metadata

import (
	"testing"

	"github.com/stretchr/testify/require"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
)

type mapHeader map[string]string

func (m mapHeader) Get(key string) string         { return m[key] }
func (m mapHeader) Set(key, value string)         { m[key] = value }
func (m mapHeader) Add(key, value string)         { m[key] = value }
func (m mapHeader) Values(key string) []string    { return []string{m[key]} }
func (m mapHeader) Keys() []string                { return nil }

func TestMetadataPhase56(t *testing.T) {
	op := NewUserOperator(42, 7, 0, identityV1.DataScope_ALL)
	require.NotNil(t, op)

	require.ErrorIs(t, SetOperatorToRequestHeader(nil, op), ErrNilRequestHeader)
	hdr := mapHeader{}
	require.NoError(t, SetOperatorToRequestHeader(hdr, op))
	require.NotEmpty(t, hdr.Get(mdOperatorKey))

	decoded, err := DecodeOperatorMetadata(hdr.Get(mdOperatorKey))
	require.NoError(t, err)
	require.Equal(t, int64(42), decoded.GetUserId())

	_, err = DecodeOperatorMetadata("!!!not-base64!!!")
	require.Error(t, err)
	_, err = EncodeOperatorMetadata(nil)
	require.Error(t, err)
	_ = authenticationV1.OperatorMetadata{}
}
