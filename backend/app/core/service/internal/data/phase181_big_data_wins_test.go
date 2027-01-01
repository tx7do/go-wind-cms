package data

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data/enttest"
)

type stubRows181 struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubRows181) Columns() []string { return r.cols }
func (r *stubRows181) Close() error      { return nil }
func (r *stubRows181) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

type stubConn181 struct {
	queryFn func(query string) (driver.Rows, error)
	execFn  func(query string) (driver.Result, error)
}

func (c *stubConn181) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not impl") }
func (c *stubConn181) Close() error                        { return nil }
func (c *stubConn181) Begin() (driver.Tx, error)           { return nil, errors.New("not impl") }
func (c *stubConn181) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	return c.queryFn(query)
}
func (c *stubConn181) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	return c.execFn(query)
}

type stubConnector181 struct {
	conn *stubConn181
}

func (c stubConnector181) Connect(context.Context) (driver.Conn, error) { return c.conn, nil }
func (c stubConnector181) Driver() driver.Driver                        { return nil }

func openStubDB181(t *testing.T, queryFn func(string) (driver.Rows, error), execFn func(string) (driver.Result, error)) *sql.DB {
	t.Helper()
	db := sql.OpenDB(stubConnector181{conn: &stubConn181{queryFn: queryFn, execFn: execFn}})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestSetHnswIterativeScanDefault_Phase181(t *testing.T) {
	ctx := context.Background()

	// Happy path
	dbOK := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"current_database"}, data: [][]driver.Value{{"gowind_cms"}}}, nil
		},
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	require.NoError(t, SetHnswIterativeScanDefault(ctx, dbOK))

	// Invalid db name
	dbBadName := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"current_database"}, data: [][]driver.Value{{"bad;drop table"}}}, nil
		},
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	require.Error(t, SetHnswIterativeScanDefault(ctx, dbBadName))

	// Query error
	dbQErr := openStubDB181(t,
		func(string) (driver.Rows, error) { return nil, errors.New("q err") },
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	require.Error(t, SetHnswIterativeScanDefault(ctx, dbQErr))

	// Exec error
	dbEErr := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"current_database"}, data: [][]driver.Value{{"gowind_cms"}}}, nil
		},
		func(string) (driver.Result, error) { return nil, errors.New("exec err") },
	)
	require.Error(t, SetHnswIterativeScanDefault(ctx, dbEErr))
}

func TestBackupAlignPostgresSequence_Phase181(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	br := NewBackupRepo(bctx, nil)
	ctx := context.Background()

	// Happy path
	dbOK := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"seq"}, data: [][]driver.Value{{"public.sys_users_id_seq"}}}, nil
		},
		func(string) (driver.Result, error) { return driver.RowsAffected(1), nil },
	)
	br.alignPostgresSequence(ctx, dbOK, "sys_users")

	// Query error
	dbQErr := openStubDB181(t,
		func(string) (driver.Rows, error) { return nil, errors.New("no seq") },
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	br.alignPostgresSequence(ctx, dbQErr, "sys_users")

	// Exec error
	dbEErr := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"seq"}, data: [][]driver.Value{{"public.sys_users_id_seq"}}}, nil
		},
		func(string) (driver.Result, error) { return nil, errors.New("setval err") },
	)
	br.alignPostgresSequence(ctx, dbEErr, "sys_users")
}

func TestMigrateNotificationSubscriptionMerge_Phase181(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewNotificationRuleRepo(bctx, entClient)
	require.NoError(t, repo.MigrateNotificationSubscriptionMerge(ctx))

	// MySQL dialect branches: count=0, count=1, query error, exec error
	db0 := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"cnt"}, data: [][]driver.Value{{int64(0)}}}, nil
		},
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	require.NoError(t, dropIndexIfExists(ctx, db0, "mysql", "t", "idx"))

	db1 := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"cnt"}, data: [][]driver.Value{{int64(1)}}}, nil
		},
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	require.NoError(t, dropIndexIfExists(ctx, db1, "mysql", "t", "idx"))

	dbQErr := openStubDB181(t,
		func(string) (driver.Rows, error) { return nil, errors.New("q err") },
		func(string) (driver.Result, error) { return driver.RowsAffected(0), nil },
	)
	require.Error(t, dropIndexIfExists(ctx, dbQErr, "mysql", "t", "idx"))

	dbEErr := openStubDB181(t,
		func(string) (driver.Rows, error) {
			return &stubRows181{cols: []string{"cnt"}, data: [][]driver.Value{{int64(1)}}}, nil
		},
		func(string) (driver.Result, error) { return nil, errors.New("drop err") },
	)
	require.Error(t, dropIndexIfExists(ctx, dbEErr, "mysql", "t", "idx"))
}
