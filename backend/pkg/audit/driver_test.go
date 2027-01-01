package audit

import (
	"context"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
)

type fakeAuditTx struct {
	dialect.Tx
}

func (f *fakeAuditTx) Exec(context.Context, string, any, any) error  { return nil }
func (f *fakeAuditTx) Query(context.Context, string, any, any) error { return nil }
func (f *fakeAuditTx) Commit() error                                 { return nil }
func (f *fakeAuditTx) Rollback() error                               { return nil }

type fakeAuditDriver struct {
	dialect.Driver
}

func (f *fakeAuditDriver) Dialect() string                                { return "sqlite3" }
func (f *fakeAuditDriver) Exec(context.Context, string, any, any) error   { return nil }
func (f *fakeAuditDriver) Query(context.Context, string, any, any) error  { return nil }
func (f *fakeAuditDriver) Tx(context.Context) (dialect.Tx, error)         { return &fakeAuditTx{}, nil }
func (f *fakeAuditDriver) ExecContext(context.Context, string, ...any) (entsql.Result, error) {
	return nil, nil
}
func (f *fakeAuditDriver) QueryContext(context.Context, string, ...any) (*entsql.Rows, error) {
	return nil, nil
}

func TestAuditDriver_CollectsAndMasks(t *testing.T) {
	drv := NewDriver(&fakeAuditDriver{})
	var events []AuditEvent
	acc := &events
	ctx := context.WithValue(context.Background(), AccumulatorKey(), acc)

	require.NoError(t, drv.Exec(ctx, "UPDATE posts SET title='secret' WHERE id=1", nil, nil))
	require.NoError(t, drv.Query(ctx, "SELECT id FROM posts WHERE id=1", nil, nil))
	require.NoError(t, drv.Query(ctx, "INSERT INTO posts (title) VALUES ('x') RETURNING id", nil, nil))
	_, err := drv.ExecContext(ctx, "DELETE FROM posts WHERE id=2")
	require.NoError(t, err)
	_, err = drv.QueryContext(ctx, "SELECT count(*) FROM posts")
	require.NoError(t, err)

	tx, err := drv.Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, tx.Exec(ctx, "UPDATE tags SET name='go' WHERE id=1", nil, nil))
	require.NoError(t, tx.Query(ctx, "SELECT id FROM tags", nil, nil))
	require.NoError(t, tx.Commit())

	require.Len(t, *acc, 7)
	require.True(t, (*acc)[0].IsWrite)
	require.False(t, (*acc)[1].IsWrite)
	require.True(t, (*acc)[2].IsWrite, "INSERT ... RETURNING via Query must be marked write")
	require.True(t, (*acc)[0].DataMasked)
	require.NotEmpty(t, (*acc)[0].SqlDigest)

	// Sinking context skips collection
	sinkCtx := context.WithValue(ctx, SinkKey(), true)
	require.NoError(t, drv.Exec(sinkCtx, "INSERT INTO audit_logs VALUES (1)", nil, nil))
	require.Len(t, *acc, 7)

	// No accumulator skips cleanly
	require.NoError(t, drv.Exec(context.Background(), "SELECT 1", nil, nil))

	// isWriteStatement edge cases
	require.True(t, isWriteStatement("  (insert into t values(1))"))
	require.True(t, isWriteStatement("REPLACE INTO t VALUES (1)"))
	require.True(t, isWriteStatement("MERGE INTO t"))
	require.False(t, isWriteStatement("SELECT 1"))
}
