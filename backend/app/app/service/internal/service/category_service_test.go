package service

import (
	"context"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type auditCategoryClient struct {
	contentV1.CategoryServiceClient
	cat              *contentV1.Category
	translationCalls int
}

func (f *auditCategoryClient) Get(_ context.Context, _ *contentV1.GetCategoryRequest, _ ...grpc.CallOption) (*contentV1.Category, error) {
	return f.cat, nil
}

func (f *auditCategoryClient) GetTranslation(_ context.Context, _ *contentV1.GetCategoryRequest, _ ...grpc.CallOption) (*contentV1.CategoryTranslation, error) {
	f.translationCalls++
	return &contentV1.CategoryTranslation{Name: trans.Ptr("Active")}, nil
}

func TestCategoryGetTranslationEnforcesActiveGate(t *testing.T) {
	cli := &auditCategoryClient{
		cat: &contentV1.Category{Id: trans.Ptr(int64(1)), Status: trans.Ptr(contentV1.Category_CATEGORY_STATUS_HIDDEN)},
	}
	svc := &CategoryService{categoryClient: cli}

	if _, err := svc.GetTranslation(context.Background(), &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: 1},
	}); !kerrors.IsNotFound(err) {
		t.Fatalf("expected 404 for hidden category translation, got %v", err)
	}
	if cli.translationCalls != 0 {
		t.Fatalf("expected downstream GetTranslation not called for hidden category, got %d", cli.translationCalls)
	}

	cli.cat.Status = trans.Ptr(contentV1.Category_CATEGORY_STATUS_ACTIVE)
	tr, err := svc.GetTranslation(context.Background(), &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: 1},
	})
	if err != nil || tr.GetName() != "Active" {
		t.Fatalf("expected active category translation, got tr=%v err=%v", tr, err)
	}
}
