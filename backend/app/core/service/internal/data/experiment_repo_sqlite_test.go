package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestExperimentRepoSqlite_CRUDAndStats(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewExperimentRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &contentV1.Experiment{
		Name:           trans.Ptr("Homepage CTA"),
		PageId:         trans.Ptr(int64(1)),
		AssignmentType: contentV1.Experiment_ASSIGNMENT_TYPE_RANDOM.Enum(),
		Description:    trans.Ptr("Test button copy"),
		Variants: []*contentV1.ExperimentVariant{
			{Name: trans.Ptr("control"), Weight: trans.Ptr(int32(50))},
			{Name: trans.Ptr("variant-a"), Weight: trans.Ptr(int32(50))},
		},
	})
	require.NoError(t, err)
	expID := created.GetId()
	require.NotZero(t, expID)

	got, err := repo.Get(ctx, expID)
	require.NoError(t, err)
	require.Equal(t, "Homepage CTA", got.GetName())
	require.Len(t, got.GetVariants(), 2)

	items, total, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, items, 1)

	// SetStatus RUNNING and verify ListRunningByPage
	_, err = repo.SetStatus(ctx, expID, contentV1.Experiment_EXPERIMENT_STATUS_RUNNING)
	require.NoError(t, err)

	running, err := repo.ListRunningByPage(ctx, 1)
	require.NoError(t, err)
	require.Len(t, running, 1)

	// Record participants & conversion
	require.NoError(t, repo.RecordParticipant(ctx, expID, "visitor-1", "control"))
	require.NoError(t, repo.RecordParticipant(ctx, expID, "visitor-2", "variant-a"))
	require.NoError(t, repo.RecordConversion(ctx, expID, "visitor-2"))

	stats, err := repo.GetVariantStats(ctx, expID)
	require.NoError(t, err)
	require.NotNil(t, stats)

	// Update with variant replacement
	updated, err := repo.Update(ctx, expID, &contentV1.Experiment{
		Name:   trans.Ptr("Homepage CTA v2"),
		PageId: trans.Ptr(int64(1)),
		Variants: []*contentV1.ExperimentVariant{
			{Name: trans.Ptr("control"), Weight: trans.Ptr(int32(100))},
		},
	}, true)
	require.NoError(t, err)
	require.Equal(t, "Homepage CTA v2", updated.GetName())
	require.Len(t, updated.GetVariants(), 1)

	// Delete
	require.NoError(t, repo.Delete(ctx, expID))
	_, err = repo.Get(ctx, expID)
	require.Error(t, err)
}
