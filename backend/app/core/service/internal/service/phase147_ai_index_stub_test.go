package service

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

type stubSQLConnector147 struct {
	queryFn func(query string, args []driver.NamedValue) (driver.Rows, error)
	execFn  func(query string, args []driver.NamedValue) (driver.Result, error)
}

func (c *stubSQLConnector147) Connect(context.Context) (driver.Conn, error) {
	return &stubSQLConn147{c: c}, nil
}
func (c *stubSQLConnector147) Driver() driver.Driver { return stubSQLDriver147{} }

type stubSQLDriver147 struct{}

func (stubSQLDriver147) Open(string) (driver.Conn, error) {
	return nil, errors.New("unused")
}

type stubSQLConn147 struct{ c *stubSQLConnector147 }

func (cn *stubSQLConn147) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (cn *stubSQLConn147) Close() error                        { return nil }
func (cn *stubSQLConn147) Begin() (driver.Tx, error)           { return stubSQLTx147{}, nil }
func (cn *stubSQLConn147) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return stubSQLTx147{}, nil
}
func (cn *stubSQLConn147) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if cn.c.execFn != nil {
		return cn.c.execFn(query, args)
	}
	return driver.RowsAffected(1), nil
}
func (cn *stubSQLConn147) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if cn.c.queryFn != nil {
		return cn.c.queryFn(query, args)
	}
	return &stubSQLRows147{}, nil
}

type stubSQLTx147 struct{}

func (stubSQLTx147) Commit() error   { return nil }
func (stubSQLTx147) Rollback() error { return nil }

type stubSQLRows147 struct {
	cols []string
	data [][]driver.Value
	idx  int
	err  error
}

func (r *stubSQLRows147) Columns() []string { return r.cols }
func (r *stubSQLRows147) Close() error      { return nil }
func (r *stubSQLRows147) Next(dest []driver.Value) error {
	if r.err != nil {
		return r.err
	}
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func newMockOpenAIEmbedServer147(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		dataArr := make([]map[string]any, 0, len(req.Input))
		for i := range req.Input {
			dataArr = append(dataArr, map[string]any{
				"object":    "embedding",
				"index":     i,
				"embedding": []float32{0.1, 0.2, 0.3, 0.4},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data":   dataArr,
			"model":  "text-embedding-3-small",
			"usage":  map[string]any{"prompt_tokens": 5, "total_tokens": 5},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newStubEntClient147(t *testing.T, queryFn func(string, []driver.NamedValue) (driver.Rows, error), execFn func(string, []driver.NamedValue) (driver.Result, error)) *entCrud.EntClient[*ent.Client] {
	t.Helper()
	db := sql.OpenDB(&stubSQLConnector147{queryFn: queryFn, execFn: execFn})
	t.Cleanup(func() { _ = db.Close() })
	drv := entsql.OpenDB(dialect.Postgres, db)
	rawClient := ent.NewClient(ent.Driver(drv))
	return entCrud.NewEntClient(rawClient, drv)
}

func TestAiContentIndexAndSearch_Phase147(t *testing.T) {
	realEnt := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	embSrv := newMockOpenAIEmbedServer147(t)

	// Seed enabled default AI provider pointing at mock embedding server
	provRepo := data.NewAiProviderRepo(bctx, realEnt)
	err := provRepo.Create(sysCtx, &aiV1.CreateAiProviderRequest{
		Data: &aiV1.AiProvider{
			Name:      trans.Ptr("mock-emb-147"),
			ModelType: aiV1.AiProvider_CLOUD.Enum(),
			BaseUrl:   trans.Ptr(embSrv.URL + "/v1"),
			ApiKey:    trans.Ptr("sk-test-147"),
			ModelName: trans.Ptr("text-embedding-3-small"),
			IsEnabled: trans.Ptr(true),
			IsDefault: trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	// Seed 1 menu row on real SQLite so BuildMenuSearchIndex finds docs
	menuRepo := data.NewMenuRepo(bctx, realEnt)
	require.NoError(t, menuRepo.Create(sysCtx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("Dashboard"),
			Path:   trans.Ptr("/dashboard"),
			Type:   permissionV1.Menu_MENU.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
		},
	}))

	usageRepo := data.NewAiUsageLogRepo(bctx, realEnt)

	// Build stub DB returning realistic rows for post index, dim check, count, semantic search
	returnNoRows := false
	returnEmpty := false
	stubEnt := newStubEntClient147(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		switch {
		case strings.Contains(query, "pg_attribute") || strings.Contains(query, "information_schema"):
			return &stubSQLRows147{cols: []string{"typmod"}, data: [][]driver.Value{{int64(1536)}}}, nil
		case strings.Contains(query, "FROM posts p WHERE p.id"):
			if returnNoRows {
				return &stubSQLRows147{cols: []string{"tenant_id", "text"}}, nil
			}
			if returnEmpty {
				return &stubSQLRows147{cols: []string{"tenant_id", "text"}, data: [][]driver.Value{{int64(0), "   "}}}, nil
			}
			// Long Chinese title > 200 runes to test rune truncation safely
			longTitle := strings.Repeat("中文标题测试", 40)
			return &stubSQLRows147{cols: []string{"tenant_id", "text"}, data: [][]driver.Value{{int64(1), longTitle}}}, nil
		case strings.Contains(query, "FROM posts p LEFT JOIN"):
			if returnEmpty {
				return &stubSQLRows147{cols: []string{"id", "tenant_id", "text"}}, nil
			}
			return &stubSQLRows147{cols: []string{"id", "tenant_id", "text"}, data: [][]driver.Value{
				{int64(1), int64(0), "First post summary"},
				{int64(2), int64(5), "Second post summary"},
			}}, nil
		case strings.Contains(query, "SELECT COUNT(*)"):
			return &stubSQLRows147{cols: []string{"count"}, data: [][]driver.Value{{int64(2)}}}, nil
		case strings.Contains(query, "1 - (embedding <=>"):
			return &stubSQLRows147{cols: []string{"title", "route", "item_type", "score"}, data: [][]driver.Value{
				{"Dashboard", "/dashboard", "menu", float64(0.95)},
				{"First post", "/content/posts/edit/1", "post", float64(0.88)},
			}}, nil
		default:
			return &stubSQLRows147{cols: []string{"ok"}}, nil
		}
	}, nil)

	svc := &AiContentService{
		log:          bctx.NewLoggerHelper("ai-content/test"),
		entClient:    stubEnt,
		menuRepo:     menuRepo,
		providerRepo: provRepo,
		usageRepo:    usageRepo,
	}

	// 1. IndexPostWorker: nil/0, delete, index (long Chinese title), no-rows delete fallback, empty text
	require.NoError(t, svc.IndexPostWorker("ai.post.index", nil))
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 0}))
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "delete"}))
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "index"}))
	returnNoRows = true
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 99, Op: "index"}))
	returnNoRows = false
	returnEmpty = true
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 2, Op: "index"}))
	returnEmpty = false

	// 2. BuildPostSearchIndex: empty + happy path
	returnEmpty = true
	cnt, err := svc.BuildPostSearchIndex(sysCtx)
	require.NoError(t, err)
	require.Equal(t, 0, cnt)
	returnEmpty = false

	cnt, err = svc.BuildPostSearchIndex(sysCtx)
	require.NoError(t, err)
	require.Equal(t, 2, cnt)

	// 3. BuildMenuSearchIndex + RebuildSearchIndex
	mcnt, err := svc.BuildMenuSearchIndex(sysCtx)
	require.NoError(t, err)
	require.GreaterOrEqual(t, mcnt, int64(1))

	rb, err := svc.RebuildSearchIndex(sysCtx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotNil(t, rb)

	// 4. SemanticSearch platform path (lazy count=2 -> skips rebuild -> returns 2 hits)
	resp, err := svc.SemanticSearch(sysCtx, &aiV1.SemanticSearchRequest{Query: "dashboard", Limit: trans.Ptr(uint32(5))})
	require.NoError(t, err)
	require.Len(t, resp.GetItems(), 2)
	require.Equal(t, "Dashboard", resp.GetItems()[0].GetTitle())
}
