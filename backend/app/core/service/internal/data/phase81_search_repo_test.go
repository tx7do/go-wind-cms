package data

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	opensearchCrud "github.com/tx7do/go-crud/opensearch"
)

func TestSearchRepo_Phase81(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "_index_template"):
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"acknowledged": true})
		case strings.Contains(r.URL.Path, "_delete_by_query"):
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"deleted": 1})
		case strings.Contains(r.URL.Path, "_doc"):
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"_index": "posts", "_id": "1-en", "result": "created"})
		case strings.Contains(r.URL.Path, "_search"):
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"hits": map[string]any{
					"total": map[string]any{"value": 1, "relation": "eq"},
					"hits": []map[string]any{
						{
							"_id":    "1-en",
							"_score": 1.5,
							"_source": map[string]any{
								"post_id":  "1",
								"language": "en",
								"title":    "Hello OpenSearch",
								"summary":  "Summary text",
							},
							"highlight": map[string][]string{
								"title":   {"<mark>Hello</mark> OpenSearch"},
								"content": {"some <mark>match</mark>"},
							},
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{})
		}
	}))
	defer srv.Close()

	esClient, err := opensearchCrud.NewOpenSearchClient(opensearchCrud.WithAddresses(srv.URL))
	require.NoError(t, err)
	bctx := testBootstrapContext()
	ctx := context.Background()

	repo := NewSearchRepo(bctx, esClient)

	// 1. EnsureIndexTemplate
	require.NoError(t, repo.EnsureIndexTemplate(ctx))

	// 2. IndexPost (nil/empty guard + happy path)
	require.Error(t, repo.IndexPost(ctx, nil))
	require.NoError(t, repo.IndexPost(ctx, &PostDocument{
		TenantID: "1",
		PostID:   "1",
		Language: "en",
		Status:   "POST_STATUS_PUBLISHED",
		Title:    "Hello OpenSearch",
		Summary:  "Summary text",
		Content:  "Body text",
	}))

	// 3. DeletePost
	require.NoError(t, repo.DeletePost(ctx, 1))
	require.Error(t, repo.DeletePost(ctx, 0))

	// 4. SearchPosts (tenantID=0 fail-closed empty + happy path)
	emptyRes, err := repo.SearchPosts(ctx, "Hello", 0, "en", "POST_STATUS_PUBLISHED", 1, 10)
	require.NoError(t, err)
	require.Equal(t, 0, emptyRes.Total)

	res, err := repo.SearchPosts(ctx, "Hello", 1, "en", "POST_STATUS_PUBLISHED", 1, 10)
	require.NoError(t, err)
	require.Equal(t, 1, res.Total)
	require.Len(t, res.Hits, 1)
	require.Equal(t, "Hello OpenSearch", res.Hits[0].Title)
	require.NotEmpty(t, res.Hits[0].HighlightFragments)

	// 5. SearchPostsExpanded (with synonyms)
	expEmpty, err := repo.SearchPostsExpanded(ctx, "Hello", []string{"Hi"}, 0, "en", "POST_STATUS_PUBLISHED", 1, 10)
	require.NoError(t, err)
	require.Equal(t, 0, expEmpty.Total)

	expRes, err := repo.SearchPostsExpanded(ctx, "Hello", []string{"Hi"}, 1, "en", "POST_STATUS_PUBLISHED", 1, 10)
	require.NoError(t, err)
	require.Equal(t, 1, expRes.Total)

	// 6. collectHighlightFragments
	frags := collectHighlightFragments(map[string][]string{
		"title":   {"a", "b"},
		"summary": {"c"},
		"content": {"d"},
	})
	require.NotEmpty(t, frags)

	// 7. SuggestPostTitles
	sugEmpty, err := repo.SuggestPostTitles(ctx, "He", 0, "en", 5)
	require.NoError(t, err)
	require.Empty(t, sugEmpty)

	sug, err := repo.SuggestPostTitles(ctx, "He", 1, "en", 5)
	require.NoError(t, err)
	require.Equal(t, []string{"Hello OpenSearch"}, sug)
}
