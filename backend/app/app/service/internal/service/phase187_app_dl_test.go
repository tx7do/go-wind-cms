package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAppFileDownloadGuards_Phase187(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ftSvc := &FileTransferService{log: bctx.NewLoggerHelper("ft/test")}

	_, err := ftSvc.downloadFileFromURL(context.Background(), "")
	require.Error(t, err)
	_, err = ftSvc.downloadFileFromURL(context.Background(), "http://127.0.0.1/secret")
	require.Error(t, err)
	_, err = ftSvc.downloadFileFromURL(context.Background(), "ftp://example.com/a.txt")
	require.Error(t, err)
}
