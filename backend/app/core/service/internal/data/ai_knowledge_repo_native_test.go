package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiKnowledgeRepoNativeSqlite_CRUDAndDocs(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewAiKnowledgeRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	base, err := repo.Create(ctx, &aiV1.AiKnowledgeBase{
		Name:        trans.Ptr("Docs KB"),
		Description: trans.Ptr("Product documentation"),
		TenantId:    trans.Ptr(int64(0)),
	})
	require.NoError(t, err)
	baseID := base.ID
	require.NotZero(t, baseID)

	got, err := repo.Get(ctx, &aiV1.GetAiKnowledgeBaseRequest{QueryBy: &aiV1.GetAiKnowledgeBaseRequest_Id{Id: baseID}})
	require.NoError(t, err)
	require.Equal(t, "Docs KB", got.GetName())

	entBase, err := repo.GetEntityByID(ctx, baseID)
	require.NoError(t, err)
	require.Equal(t, baseID, entBase.ID)

	dto := repo.ToDTO(entBase)
	require.Equal(t, "Docs KB", dto.GetName())

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), cnt)

	list, total, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)

	bases, err := repo.ListBases(ctx)
	require.NoError(t, err)
	require.Len(t, bases, 1)

	// Docs lifecycle
	doc, err := repo.CreateDoc(ctx, &aiV1.AiDoc{
		BaseId:   trans.Ptr(baseID),
		Name:     trans.Ptr("Getting Started"),
		TenantId: trans.Ptr(int64(0)),
	})
	require.NoError(t, err)
	docID := doc.ID

	require.NoError(t, repo.UpdateDocStatus(ctx, docID, "READY", 3, ""))

	gotDoc, err := repo.GetDocByID(ctx, docID)
	require.NoError(t, err)
	docDTO := repo.ToDocDTO(gotDoc)
	require.Equal(t, "Getting Started", docDTO.GetName())

	docs, err := repo.ListDocs(ctx, baseID)
	require.NoError(t, err)
	require.Len(t, docs, 1)

	repo.FillDocCounts(ctx, list)
	require.Equal(t, uint32(1), list[0].GetDocCount())

	err = repo.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{
		Id:         baseID,
		Data:       &aiV1.AiKnowledgeBase{Name: trans.Ptr("Docs KB v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.DeleteDoc(ctx, docID))
	require.NoError(t, repo.Delete(ctx, baseID))
}
