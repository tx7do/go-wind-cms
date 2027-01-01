package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiKnowledgeRepo_Phase103(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewAiKnowledgeRepo(bctx, entClient)
	require.NotNil(t, repo)

	// Nil / invalid guards
	_, _, err := repo.List(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Update(ctx, nil))
	require.Error(t, repo.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{Data: &aiV1.AiKnowledgeBase{}}))
	require.Nil(t, repo.ToDTO(nil))
	require.Nil(t, repo.ToDocDTO(nil))
	_, err = repo.CreateDoc(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(ctx, 99999))
	require.Error(t, repo.DeleteDoc(ctx, 99999))
	_, err = repo.GetEntityByID(ctx, 99999)
	require.Error(t, err)
	_, err = repo.GetDocByID(ctx, 99999)
	require.Error(t, err)

	// Create KB
	kb, err := repo.Create(ctx, &aiV1.AiKnowledgeBase{
		Name:           trans.Ptr("kb-103"),
		Description:    trans.Ptr("desc"),
		EmbeddingModel: trans.Ptr("text-embedding-3-small"),
		TenantId:       trans.Ptr(int64(0)),
	})
	require.NoError(t, err)
	require.NotNil(t, kb)

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), cnt)

	list, total, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)

	got, err := repo.Get(ctx, &aiV1.GetAiKnowledgeBaseRequest{
		QueryBy: &aiV1.GetAiKnowledgeBaseRequest_Id{Id: kb.ID},
	})
	require.NoError(t, err)
	require.Equal(t, "kb-103", got.GetName())

	entKB, err := repo.GetEntityByID(ctx, kb.ID)
	require.NoError(t, err)
	require.NotNil(t, repo.ToDTO(entKB))

	require.NoError(t, repo.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{
		Id: kb.ID,
		Data: &aiV1.AiKnowledgeBase{
			Name:        trans.Ptr("kb-103-upd"),
			Description: trans.Ptr("desc-upd"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "description"}},
	}))

	// Docs lifecycle
	doc, err := repo.CreateDoc(ctx, &aiV1.AiDoc{
		BaseId:     trans.Ptr(kb.ID),
		Name:       trans.Ptr("doc-1.md"),
		Status:     trans.Ptr("PENDING"),
		ChunkCount: trans.Ptr(uint32(0)),
		TenantId:   trans.Ptr(int64(0)),
	})
	require.NoError(t, err)
	require.NotNil(t, doc)

	require.NoError(t, repo.UpdateDocStatus(ctx, doc.ID, "READY", 3, ""))
	require.NoError(t, repo.UpdateDocStatus(ctx, doc.ID, "FAILED", 0, "boom"))

	docs, err := repo.ListDocs(ctx, kb.ID)
	require.NoError(t, err)
	require.Len(t, docs, 1)

	gotDoc, err := repo.GetDocByID(ctx, doc.ID)
	require.NoError(t, err)
	docDTO := repo.ToDocDTO(gotDoc)
	require.NotNil(t, docDTO)
	require.Equal(t, "doc-1.md", docDTO.GetName())

	// FillDocCounts
	repo.FillDocCounts(ctx, nil)
	repo.FillDocCounts(ctx, []*aiV1.AiKnowledgeBase{{}})
	repo.FillDocCounts(ctx, list)
	require.Equal(t, uint32(1), list[0].GetDocCount())

	// ListBases
	bases, err := repo.ListBases(ctx)
	require.NoError(t, err)
	require.Len(t, bases, 1)

	// InsertChunks guards
	require.Error(t, repo.InsertChunks(ctx, 0, doc.ID, []string{"a"}, []string{}))
	require.NoError(t, repo.InsertChunks(ctx, 0, doc.ID, nil, nil))

	// DeleteDoc & Delete KB
	require.NoError(t, repo.DeleteDoc(ctx, doc.ID))
	require.NoError(t, repo.Delete(ctx, kb.ID))
}

func TestTagAndTranslationRepos_Phase103(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	ttRepo := NewTagTranslationRepo(bctx, entClient)
	tagRepo := NewTagRepo(bctx, entClient, ttRepo)

	// Guards
	_, err := tagRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = tagRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = tagRepo.Get(ctx, &contentV1.GetTagRequest{})
	require.Error(t, err)
	_, err = tagRepo.Get(ctx, &contentV1.GetTagRequest{QueryBy: &contentV1.GetTagRequest_Id{Id: 99999}})
	require.Error(t, err)
	_, err = tagRepo.Create(ctx, nil)
	require.Error(t, err)
	_, err = tagRepo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, tagRepo.Delete(ctx, nil))
	_, err = tagRepo.CreateTranslation(ctx, nil)
	require.Error(t, err)
	_, err = tagRepo.CreateTranslation(ctx, &contentV1.CreateTagTranslationRequest{Data: &contentV1.TagTranslation{}})
	require.Error(t, err)
	_, err = tagRepo.CreateTranslation(ctx, &contentV1.CreateTagTranslationRequest{Data: &contentV1.TagTranslation{LanguageCode: trans.Ptr("en")}})
	require.Error(t, err)
	_, err = tagRepo.UpdateTranslation(ctx, nil)
	require.Error(t, err)
	_, err = tagRepo.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{Data: &contentV1.TagTranslation{}})
	require.Error(t, err)
	_, err = tagRepo.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{Data: &contentV1.TagTranslation{LanguageCode: trans.Ptr("en")}})
	require.Error(t, err)
	_, err = tagRepo.GetTranslation(ctx, nil)
	require.Error(t, err)

	// Create via Update AllowMissing
	_, err = tagRepo.Update(ctx, &contentV1.UpdateTagRequest{
		Id:           9999,
		AllowMissing: trans.Ptr(true),
		Data: &contentV1.Tag{
			Code:   trans.Ptr("tag-am"),
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Tag AM")},
			},
		},
	})
	require.NoError(t, err)

	// Create normal tag
	created, err := tagRepo.Create(ctx, &contentV1.CreateTagRequest{
		Data: &contentV1.Tag{
			Code:   trans.Ptr("tag-103"),
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Color:  trans.Ptr("#fff"),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Tag 103")},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	exist, err := tagRepo.IsExist(ctx, created.GetId())
	require.NoError(t, err)
	require.True(t, exist)

	// List with field mask & locale fallback
	listResp, err := tagRepo.List(ctx, &paginationV1.PagingRequest{
		Page:      trans.Ptr(uint32(1)),
		PageSize:  trans.Ptr(uint32(10)),
		FieldMask: &fieldmaskpb.FieldMask{Paths: []string{"id", "code", "translations.name"}},
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "locale", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "fr"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(2))

	// Get by id and code
	got, err := tagRepo.Get(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: created.GetId()},
		Locale:  trans.Ptr("fr"),
	})
	require.NoError(t, err)
	require.NotEmpty(t, got.GetTranslations())

	gotByCode, err := tagRepo.Get(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Code{Code: "tag-103"},
	})
	require.NoError(t, err)
	require.Equal(t, created.GetId(), gotByCode.GetId())

	// Update with upsert (name changed + new locale)
	_, err = tagRepo.Update(ctx, &contentV1.UpdateTagRequest{
		Id: created.GetId(),
		Data: &contentV1.Tag{
			Code: trans.Ptr("tag-103-u"),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Tag 103 Renamed")},
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("标签 103")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code", "translations", "available_languages"}},
	})
	require.NoError(t, err)

	// Duplicate translation row cleanup via UpsertTranslations
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	_, err = ttRepo.CreateTranslation(ctx, &contentV1.TagTranslation{
		TagId:        trans.Ptr(created.GetId()),
		LanguageCode: trans.Ptr("en"),
		Name:         trans.Ptr("Dup EN"),
		Slug:         trans.Ptr("dup-en"),
	})
	require.NoError(t, err)
	require.NoError(t, ttRepo.UpsertTranslations(ctx, tx, created.GetId(), nil))
	require.Error(t, ttRepo.UpsertTranslations(ctx, tx, created.GetId(), []*contentV1.TagTranslation{{}}))
	require.NoError(t, ttRepo.UpsertTranslations(ctx, tx, created.GetId(), []*contentV1.TagTranslation{
		{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Tag 103 Renamed")},
	}))
	require.NoError(t, tx.Commit())

	// CreateTranslation / UpdateTranslation / GetTranslation / ListTranslations
	trZh, err := tagRepo.GetTranslation(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: created.GetId()},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.NotNil(t, trZh)

	trMiss, err := tagRepo.GetTranslation(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: created.GetId()},
		Locale:  trans.Ptr("jp"),
	})
	require.NoError(t, err)
	require.Nil(t, trMiss)

	// UpdateTranslation not found vs AllowMissing
	_, err = tagRepo.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{
		Data: &contentV1.TagTranslation{TagId: trans.Ptr(created.GetId()), LanguageCode: trans.Ptr("de"), Name: trans.Ptr("DE")},
	})
	require.Error(t, err)

	trDe, err := tagRepo.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{
		AllowMissing: trans.Ptr(true),
		Data:         &contentV1.TagTranslation{TagId: trans.Ptr(created.GetId()), LanguageCode: trans.Ptr("de"), Name: trans.Ptr("DE")},
	})
	require.NoError(t, err)
	require.NotNil(t, trDe)

	_, err = tagRepo.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{
		Id:         trDe.GetId(),
		Data:       &contentV1.TagTranslation{TagId: trans.Ptr(created.GetId()), LanguageCode: trans.Ptr("de"), Name: trans.Ptr("DE2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = ttRepo.UpdateTranslation(ctx, trDe.GetId(), nil, nil)
	require.NoError(t, err)

	allTr, err := tagRepo.ListTranslations(ctx, created.GetId())
	require.NoError(t, err)
	require.NotEmpty(t, allTr)

	// DeleteTranslation error branches + by id + by identifier
	require.Error(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{}))
	require.Error(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Id{Id: 0},
	}))
	require.Error(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Identifier{Identifier: nil},
	}))
	require.Error(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Identifier{Identifier: &contentV1.TagTranslationIdentifier{}},
	}))
	require.Error(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Identifier{Identifier: &contentV1.TagTranslationIdentifier{TagId: created.GetId()}},
	}))
	require.NoError(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Id{Id: trDe.GetId()},
	}))
	require.NoError(t, tagRepo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Identifier{Identifier: &contentV1.TagTranslationIdentifier{
			TagId:        created.GetId(),
			LanguageCode: "zh-CN",
		}},
	}))

	// Delete tag
	require.NoError(t, tagRepo.Delete(ctx, &contentV1.DeleteTagRequest{QueryBy: &contentV1.DeleteTagRequest_Id{Id: created.GetId()}}))
}

func TestPageTranslationRepo_Phase103(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	ptRepo := NewPageTranslationRepo(bctx, entClient)
	pageRepo := NewPageRepo(bctx, entClient, ptRepo, NewSectionRepo(bctx, entClient, NewSectionTranslationRepo(bctx, entClient)))

	page, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Status: contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 103")},
			},
		},
	})
	require.NoError(t, err)

	// ListTranslationsWithFallback (hit + fallback)
	tr, err := ptRepo.ListTranslationsWithFallback(ctx, page.GetId(), "fr", &fieldmaskpb.FieldMask{Paths: []string{"title", "language_code"}})
	require.NoError(t, err)
	require.NotEmpty(t, tr)

	// GetTranslation miss -> nil
	miss, err := ptRepo.GetTranslation(ctx, page.GetId(), "jp")
	require.NoError(t, err)
	require.Nil(t, miss)

	// CreateTranslation + CountByBaseSlug + ListAvailedLanguages + UpdateTranslation
	tr2, err := ptRepo.CreateTranslation(ctx, &contentV1.PageTranslation{
		PageId:       trans.Ptr(page.GetId()),
		LanguageCode: trans.Ptr("zh-CN"),
		Title:        trans.Ptr("页面 103"),
	})
	require.NoError(t, err)
	c, err := ptRepo.CountByBaseSlug(ctx, "page-103")
	require.NoError(t, err)
	require.GreaterOrEqual(t, c, int64(1))
	langs, err := ptRepo.ListAvailedLanguages(ctx, page.GetId())
	require.NoError(t, err)
	require.Len(t, langs, 2)

	_, err = ptRepo.UpdateTranslation(ctx, tr2.GetId(), nil, nil)
	require.NoError(t, err)
	_, err = ptRepo.UpdateTranslation(ctx, tr2.GetId(), &contentV1.PageTranslation{
		Title: trans.Ptr("页面 103 更新"),
	}, &fieldmaskpb.FieldMask{Paths: []string{"title"}})
	require.NoError(t, err)

	// Duplicate + UpsertTranslations
	_, err = ptRepo.CreateTranslation(ctx, &contentV1.PageTranslation{
		PageId:       trans.Ptr(page.GetId()),
		LanguageCode: trans.Ptr("zh-CN"),
		Title:        trans.Ptr("页面 103 dup"),
		Slug:         trans.Ptr("page-103-dup"),
	})
	require.NoError(t, err)

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, ptRepo.UpsertTranslations(ctx, tx, page.GetId(), nil))
	require.Error(t, ptRepo.UpsertTranslations(ctx, tx, page.GetId(), []*contentV1.PageTranslation{{}}))
	require.NoError(t, ptRepo.UpsertTranslations(ctx, tx, page.GetId(), []*contentV1.PageTranslation{
		{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("页面 103 新")},
		{LanguageCode: trans.Ptr("de"), Title: trans.Ptr("Seite 103")},
	}))
	require.NoError(t, tx.Commit())

	// DeleteTranslation error branches + by id + by identifier
	require.Error(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{}))
	require.Error(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Id{Id: 0},
	}))
	require.Error(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Identifier{Identifier: nil},
	}))
	require.Error(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Identifier{Identifier: &contentV1.PageTranslationIdentifier{}},
	}))
	require.Error(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Identifier{Identifier: &contentV1.PageTranslationIdentifier{PageId: page.GetId()}},
	}))
	require.NoError(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Id{Id: tr2.GetId()},
	}))
	require.NoError(t, ptRepo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Identifier{Identifier: &contentV1.PageTranslationIdentifier{
			PageId:       page.GetId(),
			LanguageCode: "de",
		}},
	}))

	// CleanTranslations
	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, ptRepo.CleanTranslations(ctx, tx2, page.GetId()))
	require.NoError(t, tx2.Commit())
}
