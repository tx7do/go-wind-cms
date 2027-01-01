package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/app/service/internal/service"
)

func TestAppNewRestServer_Phase170(t *testing.T) {
	nilBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	call := func(bctx *bootstrap.Context) interface{} {
		return NewRestServer(bctx, nil, nil,
			&service.AuthenticationService{}, &service.FileTransferService{}, &service.UserProfileService{},
			&service.MediaAssetService{}, &service.PostService{}, &service.CategoryService{}, &service.CommentService{}, &service.InteractionService{}, &service.TagService{}, &service.PageService{}, &service.SeoService{}, &service.FormSubmissionService{}, &service.RedirectService{}, &service.NavigationService{}, &service.SiteService{},
		)
	}
	require.Nil(t, call(nilBctx))

	restBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{Addr: "127.0.0.1:0"},
		},
	}, log.DefaultLogger)
	require.NotNil(t, call(restBctx))
}
