package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
)

func TestExperimentConditionFieldValue_Phase115(t *testing.T) {
	// Without HTTP context
	v, ok := conditionFieldValue(audienceCondition{Field: "locale"}, context.Background(), "en")
	require.True(t, ok)
	require.Equal(t, "en", v)
	_, ok = conditionFieldValue(audienceCondition{Field: "device"}, context.Background(), "en")
	require.False(t, ok)
	_, ok = conditionFieldValue(audienceCondition{Field: "logged_in"}, context.Background(), "en")
	require.False(t, ok)
	_, ok = conditionFieldValue(audienceCondition{Field: "param"}, context.Background(), "en")
	require.False(t, ok)
	_, ok = conditionFieldValue(audienceCondition{Field: "param", Name: "utm"}, context.Background(), "en")
	require.False(t, ok)
	_, ok = conditionFieldValue(audienceCondition{Field: "unknown"}, context.Background(), "en")
	require.False(t, ok)

	// With real kratos HTTP server context
	var (
		devMobile, devDesktop string
		loggedTrue, loggedFalse string
		paramVal string
		paramOk  bool
	)
	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
	srv.Route("/").GET("/cond", func(ctx khttp.Context) error {
		c := context.Context(ctx)
		if ctx.Request().URL.Query().Get("mode") == "mobile" {
			devMobile, _ = conditionFieldValue(audienceCondition{Field: "device"}, c, "en")
			loggedTrue, _ = conditionFieldValue(audienceCondition{Field: "logged_in"}, c, "en")
			paramVal, paramOk = conditionFieldValue(audienceCondition{Field: "param", Name: "utm"}, c, "en")
		} else {
			devDesktop, _ = conditionFieldValue(audienceCondition{Field: "device"}, c, "en")
			loggedFalse, _ = conditionFieldValue(audienceCondition{Field: "logged_in"}, c, "en")
		}
		return ctx.String(http.StatusOK, "ok")
	})

	r1 := httptest.NewRequest(http.MethodGet, "/cond?mode=mobile&utm=google", nil)
	r1.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0)")
	r1.Header.Set("Authorization", "Bearer tok")
	srv.ServeHTTP(httptest.NewRecorder(), r1)

	r2 := httptest.NewRequest(http.MethodGet, "/cond?mode=desktop", nil)
	r2.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	srv.ServeHTTP(httptest.NewRecorder(), r2)

	require.Equal(t, "mobile", devMobile)
	require.Equal(t, "desktop", devDesktop)
	require.Equal(t, "true", loggedTrue)
	require.Equal(t, "false", loggedFalse)
	require.True(t, paramOk)
	require.Equal(t, "google", paramVal)

	require.True(t, isMobileUA("Android 14"))
	require.False(t, isMobileUA("Desktop Chrome"))
}
