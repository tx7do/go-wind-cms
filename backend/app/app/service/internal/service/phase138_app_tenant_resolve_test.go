package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
)

type fakeTenantResolver138 struct{ tid int64 }

func (f fakeTenantResolver138) ResolveTenantIDByDomain(context.Context, string) (int64, error) {
	return f.tid, nil
}

type fakeCommentCli138 struct {
	commentV1.CommentServiceClient
	last *commentV1.CreateCommentRequest
}

func (f *fakeCommentCli138) Create(_ context.Context, req *commentV1.CreateCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	f.last = req
	return req.GetData(), nil
}

type fakeFormCli138 struct {
	contentV1.FormSubmissionServiceClient
}

func (fakeFormCli138) Submit(context.Context, *contentV1.SubmitFormSubmissionRequest, ...grpc.CallOption) (*contentV1.FormSubmission, error) {
	return &contentV1.FormSubmission{Id: trans.Ptr(int64(1))}, nil
}

type fakeInteractionCli138 struct {
	interactionV1.InteractionServiceClient
}

func (fakeInteractionCli138) RecordView(context.Context, *interactionV1.RecordViewRequest, ...grpc.CallOption) (*interactionV1.RecordViewResponse, error) {
	return &interactionV1.RecordViewResponse{}, nil
}

type fakeTokenChecker138 struct {
	payload *authenticationV1.UserTokenPayload
}

func (f fakeTokenChecker138) IsValidAccessToken(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) {
	return f.payload != nil, f.payload
}

func (fakeTokenChecker138) IsBlockedAccessToken(context.Context, string) bool { return false }

func TestAppTenantResolveAndCommentCreate_Phase138(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	tr := fakeTenantResolver138{tid: 7}

	// CommentService.Create: guest missing fields, guest valid, login user
	cc := &fakeCommentCli138{}
	cs := NewCommentService(bctx, cc, tr, fakeTokenChecker138{payload: &authenticationV1.UserTokenPayload{UserId: 9, Username: trans.Ptr("alice")}})

	_, err := cs.Create(context.Background(), nil)
	require.Error(t, err)
	_, err = cs.Create(context.Background(), &commentV1.CreateCommentRequest{Data: &commentV1.Comment{}})
	require.Error(t, err)

	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
	var cResp *commentV1.Comment
	var cErr error
	srv.Route("/").POST("/comment", func(c khttp.Context) error {
		cResp, cErr = cs.Create(c, &commentV1.CreateCommentRequest{
			Data: &commentV1.Comment{
				AuthorName:  trans.Ptr("Guest"),
				AuthorEmail: trans.Ptr("g@example.com"),
				Content:     trans.Ptr("hello"),
			},
		})
		return c.String(http.StatusOK, "ok")
	})
	req := httptest.NewRequest(http.MethodPost, "http://tenant.example.com/comment", nil)
	srv.ServeHTTP(httptest.NewRecorder(), req)
	require.NoError(t, cErr)
	require.Equal(t, commentV1.Comment_AUTHOR_TYPE_GUEST, cResp.GetAuthorType())

	// FormSubmissionService.Submit with tenant resolver & visitor cookie
	fs := NewFormSubmissionService(bctx, fakeFormCli138{}, nil, tr)
	var fErr error
	srv.Route("/").POST("/form", func(c khttp.Context) error {
		_, fErr = fs.Submit(c, &contentV1.SubmitFormSubmissionRequest{PageId: 10})
		return c.String(http.StatusOK, "ok")
	})
	freq := httptest.NewRequest(http.MethodPost, "http://tenant.example.com/form", nil)
	freq.AddCookie(&http.Cookie{Name: experimentVisitorCookie, Value: "vid-138"})
	srv.ServeHTTP(httptest.NewRecorder(), freq)
	require.NoError(t, fErr)

	// InteractionService.RecordView with tenant resolver
	is := NewInteractionService(bctx, fakeInteractionCli138{}, tr)
	var iErr error
	srv.Route("/").POST("/view", func(c khttp.Context) error {
		_, iErr = is.RecordView(c, &interactionV1.RecordViewRequest{})
		return c.String(http.StatusOK, "ok")
	})
	ireq := httptest.NewRequest(http.MethodPost, "http://tenant.example.com/view", nil)
	srv.ServeHTTP(httptest.NewRecorder(), ireq)
	require.NoError(t, iErr)
}
