package count

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMultiLangWords_Phase56(t *testing.T) {
	c := NewContentCounter("<p>Hello world 你好世界</p>")
	require.Greater(t, c.MultiLangWords("zh-CN"), 0)
	require.Greater(t, c.MultiLangWords("en-US"), 0)
	require.Greater(t, c.MultiLangWords("fr-FR"), 0)
}
