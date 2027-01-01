package client

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/migrate"
	"go-wind-cms/pkg/entgo/viewer"
)

func TestApplyTimeDefaultHooks_Phase171(t *testing.T) {
	db, err := sql.Open("sqlite", "file:client_hooks_171?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	c := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer func() { _ = c.Close() }()

	ApplyTimeDefaultHooks(c)
	require.NoError(t, c.Schema.Create(context.Background(), migrate.WithForeignKeys(true)))

	ctx := viewer.NewSystemViewerContext(context.Background())

	// Create without timestamps -> hook populates CreatedAt & UpdatedAt
	tag, err := c.Tag.Create().SetTenantID(1).Save(ctx)
	require.NoError(t, err)
	require.NotNil(t, tag.CreatedAt)
	require.NotNil(t, tag.UpdatedAt)

	// Create with explicit CreatedAt -> hook preserves it
	custom := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	tag2, err := c.Tag.Create().SetTenantID(1).SetCreatedAt(custom).Save(ctx)
	require.NoError(t, err)
	require.NotNil(t, tag2.CreatedAt)
	require.True(t, custom.Equal(*tag2.CreatedAt))

	// Update -> hook refreshes UpdatedAt
	tag, err = c.Tag.UpdateOneID(tag.ID).Save(ctx)
	require.NoError(t, err)
	require.NotNil(t, tag.UpdatedAt)
}
