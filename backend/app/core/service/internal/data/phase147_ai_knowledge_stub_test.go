package data

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-cms/app/core/service/internal/data/ent"
)

type stubConn147 struct {
	queryFn func(string, []driver.NamedValue) (driver.Rows, error)
	execFn  func(string, []driver.NamedValue) (driver.Result, error)
}

func (c *stubConn147) Connect(context.Context) (driver.Conn, error) { return c, nil }
func (c *stubConn147) Driver() driver.Driver                        { return stubDrv147{} }
func (c *stubConn147) Prepare(string) (driver.Stmt, error)          { return nil, errors.New("unused") }
func (c *stubConn147) Close() error                                 { return nil }
func (c *stubConn147) Begin() (driver.Tx, error)                    { return stubTx147{}, nil }
func (c *stubConn147) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return stubTx147{}, nil
}
func (c *stubConn147) ExecContext(_ context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	if c.execFn != nil {
		return c.execFn(q, args)
	}
	return driver.RowsAffected(1), nil
}
func (c *stubConn147) QueryContext(_ context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if c.queryFn != nil {
		return c.queryFn(q, args)
	}
	return &stubRows147{}, nil
}

type stubDrv147 struct{}

func (stubDrv147) Open(string) (driver.Conn, error) { return nil, errors.New("unused") }

type stubTx147 struct{}

func (stubTx147) Commit() error   { return nil }
func (stubTx147) Rollback() error { return nil }

type stubRows147 struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *stubRows147) Columns() []string { return r.cols }
func (r *stubRows147) Close() error      { return nil }
func (r *stubRows147) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func TestAiKnowledgeRepoStubSQL_Phase147(t *testing.T) {
	ctx := context.Background()
	bctx := testBootstrapContext()

	execErr := error(nil)
	queryErr := error(nil)
	db := sql.OpenDB(&stubConn147{
		queryFn: func(q string, _ []driver.NamedValue) (driver.Rows, error) {
			if queryErr != nil {
				return nil, queryErr
			}
			switch {
			case strings.Contains(q, "JOIN sys_ai_docs"):
				return &stubRows147{
					cols: []string{"content", "chunk_index", "doc_id", "score"},
					data: [][]driver.Value{{"hello chunk", int64(0), int64(1), float64(0.92)}},
				}, nil
			case strings.Contains(q, "pg_attribute") || strings.Contains(q, "information_schema"):
				return &stubRows147{cols: []string{"typmod"}, data: [][]driver.Value{{int64(1536)}}}, nil
			case strings.Contains(strings.ToLower(q), "count(*)"):
				return &stubRows147{cols: []string{"count"}, data: [][]driver.Value{{int64(HnswIndexRowThreshold + 10)}}}, nil
			default:
				return &stubRows147{
					cols: []string{"id", "doc_id", "content"},
					data: [][]driver.Value{{int64(1), int64(2), []byte("ref text")}},
				}, nil
			}
		},
		execFn: func(string, []driver.NamedValue) (driver.Result, error) {
			if execErr != nil {
				return nil, execErr
			}
			return driver.RowsAffected(1), nil
		},
	})
	defer func() { _ = db.Close() }()

	drv := entsql.OpenDB(dialect.Postgres, db)
	ec := entCrud.NewEntClient(ent.NewClient(ent.Driver(drv)), drv)
	repo := NewAiKnowledgeRepo(bctx, ec)

	// InsertChunks: mismatch, empty, happy path, exec error
	require.Error(t, repo.InsertChunks(ctx, 1, 2, []string{"a"}, nil))
	require.NoError(t, repo.InsertChunks(ctx, 1, 2, nil, nil))
	require.NoError(t, repo.InsertChunks(ctx, 1, 2, []string{"c1", "c2"}, []string{"[0.1]", "[0.2]"}))
	execErr = errors.New("insert fail")
	require.Error(t, repo.InsertChunks(ctx, 1, 2, []string{"c1"}, []string{"[0.1]"}))
	execErr = nil

	// SearchChunks: default topK, happy path, query error
	hits, err := repo.SearchChunks(ctx, 1, 2, "[0.1]", 0)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	require.Equal(t, "hello chunk", hits[0].Content)

	queryErr = errors.New("search fail")
	_, err = repo.SearchChunks(ctx, 1, 2, "[0.1]", 3)
	require.Error(t, err)
	queryErr = nil

	// UpdateChunkEmbedding: happy path & error
	require.NoError(t, repo.UpdateChunkEmbedding(ctx, 1, "[0.1]"))
	execErr = errors.New("update fail")
	require.Error(t, repo.UpdateChunkEmbedding(ctx, 1, "[0.1]"))
	execErr = nil

	// MigrateVectorColumn: happy path (hits HNSW threshold branch!)
	require.NoError(t, repo.MigrateVectorColumn(ctx))
}
