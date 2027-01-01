package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestInteractionService_Phase106(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	ptRepo := data.NewPostTranslationRepo(bctx, entClient)
	pcRepo := data.NewPostCategoryRepo(bctx, entClient)
	ptgRepo := data.NewPostTagRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo)
	intRepo := data.NewInteractionRepo(bctx, entClient)
	svc := NewInteractionService(bctx, intRepo, postRepo)

	// Unauthenticated calls -> 401
	_, err := svc.Like(context.Background(), &interactionV1.LikeRequest{})
	require.Error(t, err)
	_, err = svc.Unlike(context.Background(), &interactionV1.LikeRequest{})
	require.Error(t, err)
	_, err = svc.Watch(context.Background(), &interactionV1.WatchRequest{})
	require.Error(t, err)
	_, err = svc.Unwatch(context.Background(), &interactionV1.WatchRequest{})
	require.Error(t, err)
	_, err = svc.GetInteractionStatus(context.Background(), &interactionV1.GetInteractionStatusRequest{})
	require.Error(t, err)
	_, err = svc.ListWatchedPosts(context.Background(), &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = svc.RecordView(context.Background(), nil)
	require.Error(t, err)

	// Create published post
	post, err := postRepo.Create(sysCtx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Interact Post")},
			},
		},
	})
	require.NoError(t, err)

	uCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(55, 0, 0, "", identityV1.DataScope_ALL))

	// Like / GetInteractionStatus / GetCounts / Unlike
	likeResp, err := svc.Like(uCtx, &interactionV1.LikeRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_POST,
		TargetId:   post.GetId(),
	})
	require.NoError(t, err)
	require.True(t, likeResp.GetLiked())

	stResp, err := svc.GetInteractionStatus(uCtx, &interactionV1.GetInteractionStatusRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_POST,
		TargetIds:  []int64{post.GetId()},
	})
	require.NoError(t, err)
	require.NotEmpty(t, stResp.GetStatuses())

	cntResp, err := svc.GetCounts(uCtx, &interactionV1.GetCountsRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_POST,
		TargetIds:  []int64{post.GetId()},
		Metrics:    []interactionV1.CounterMetric{interactionV1.CounterMetric_COUNTER_METRIC_LIKE},
	})
	require.NoError(t, err)
	require.NotNil(t, cntResp)

	unlikeResp, err := svc.Unlike(uCtx, &interactionV1.LikeRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_POST,
		TargetId:   post.GetId(),
	})
	require.NoError(t, err)
	require.False(t, unlikeResp.GetLiked())

	// Watch / ListWatchedPosts / Unwatch
	wResp, err := svc.Watch(uCtx, &interactionV1.WatchRequest{PostId: post.GetId()})
	require.NoError(t, err)
	require.True(t, wResp.GetWatched())

	watched, err := svc.ListWatchedPosts(uCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotNil(t, watched)

	uwResp, err := svc.Unwatch(uCtx, &interactionV1.WatchRequest{PostId: post.GetId()})
	require.NoError(t, err)
	require.False(t, uwResp.GetWatched())

	// RecordView
	rvResp, err := svc.RecordView(uCtx, &interactionV1.RecordViewRequest{
		TargetType: interactionV1.TargetType_TARGET_TYPE_POST,
		TargetId:   post.GetId(),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, rvResp.GetViewCount(), int64(1))
}
