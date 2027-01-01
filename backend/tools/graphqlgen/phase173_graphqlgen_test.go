package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGraphqlgenHelpers_Phase173(t *testing.T) {
	// abs
	p, err := abs("foo/bar.go")
	require.NoError(t, err)
	require.True(t, filepath.IsAbs(p))

	// restoreResolver (with and without existing target)
	dir := t.TempDir()
	target := filepath.Join(dir, "resolver.go")
	stash := filepath.Join(dir, "resolver.go.stash")

	require.NoError(t, os.WriteFile(target, []byte("stub"), 0o644))
	require.NoError(t, os.WriteFile(stash, []byte("real"), 0o644))
	require.NoError(t, restoreResolver(target, stash))

	got, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, "real", string(got))
	_, err = os.Stat(stash)
	require.True(t, os.IsNotExist(err))

	// restoreResolver missing stash fails
	require.Error(t, restoreResolver(target, stash))

	// runGo
	out, err := runGo(dir, "version")
	require.NoError(t, err)
	require.Contains(t, out, "go version")
}
