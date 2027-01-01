package channel

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/notificationchannel"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSettingsChannelDeep_Phase162(t *testing.T) {
	// settingsMap helpers
	var nilMap settingsMap
	require.Equal(t, "", nilMap.str("k"))
	require.Equal(t, 0, nilMap.int("k"))
	require.Equal(t, int64(0), nilMap.int64("k"))
	require.Nil(t, nilMap.strSlice("k"))

	m := settingsMap{
		"s":     "  hello ",
		"f":     float64(42),
		"nstr":  " 123 ",
		"bad":   true,
		"csv":   "a, b, , c",
		"arr":   []any{"x", "", 1, "y"},
		"empty": 99,
	}
	require.Equal(t, "hello", m.str("s"))
	require.Equal(t, "42", m.str("f"))
	require.Equal(t, "", m.str("bad"))
	require.Equal(t, 42, m.int("f"))
	require.Equal(t, 123, m.int("nstr"))
	require.Equal(t, 0, m.int("bad"))
	require.Equal(t, int64(42), m.int64("f"))
	require.Equal(t, int64(123), m.int64("nstr"))
	require.Equal(t, int64(0), m.int64("bad"))
	require.Equal(t, []string{"a", "b", "c"}, m.strSlice("csv"))
	require.Equal(t, []string{"x", "y"}, m.strSlice("arr"))
	require.Nil(t, m.strSlice("empty"))

	// BuildSettingsService unknown & nil settings
	_, err := BuildSettingsService("NO_SUCH_TYPE_162", nil)
	require.Error(t, err)
	names := SettingsTypeNames()
	require.NotEmpty(t, names)
	require.NotNil(t, ListSettingsSchemas())
	require.Nil(t, SettingsSchemaByType("NO_SUCH_TYPE_162"))
	require.False(t, IsSettingsType("NO_SUCH_TYPE_162"))
	require.True(t, IsSettingsType(names[0]))
	_, err = BuildSettingsService(names[0], nil)
	require.NoError(t, err)

	// validateSettingsRequired
	require.Error(t, validateSettingsRequired(&SettingsAccount{TypeName: "NO_SUCH_TYPE_162"}))
	acc := &SettingsAccount{TypeName: names[0], Settings: map[string]any{}}
	_ = validateSettingsRequired(acc)
	_ = acc.needsTarget()
	_ = acc.targetLabel()
	unknownAcc := &SettingsAccount{TypeName: "NO_SUCH_TYPE_162"}
	require.False(t, unknownAcc.needsTarget())
	require.Equal(t, "target", unknownAcc.targetLabel())

	// SettingsSender with DB
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	sysCtx := enttest.NewSystemContext(context.Background())

	chRepo := data.NewNotificationChannelRepo(bctx, entClient)
	sender := NewSettingsSender(chRepo)
	require.Equal(t, notifyV1.Channel_EXT, sender.Channel())

	// Non-EXT channel rejected
	emailCh, err := entClient.Client().NotificationChannel.Create().
		SetName("email-162-ext").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		Save(sysCtx)
	require.NoError(t, err)
	require.ErrorIs(t, sender.Precheck(sysCtx, emailCh.ID), ErrChannelNotConfigured)

	// Disabled EXT channel rejected
	extType := notificationchannel.Type(names[0])
	disExt, err := entClient.Client().NotificationChannel.Create().
		SetName("ext-dis-162").
		SetType(extType).
		SetStatus(notificationchannel.StatusOff).
		SetSettings("{}").
		Save(sysCtx)
	require.NoError(t, err)
	require.ErrorIs(t, sender.Precheck(sysCtx, disExt.ID), ErrChannelNotConfigured)

	// Enabled EXT channel with invalid JSON settings -> DecryptSettings error
	badJSON, err := entClient.Client().NotificationChannel.Create().
		SetName("ext-bad-162").
		SetType(extType).
		SetStatus(notificationchannel.StatusOn).
		SetSettings("{not-json").
		Save(sysCtx)
	require.NoError(t, err)
	require.ErrorIs(t, sender.Precheck(sysCtx, badJSON.ID), ErrChannelNotConfigured)
	// channelID=0 picks first enabled (badJSON)
	require.ErrorIs(t, sender.Precheck(sysCtx, 0), ErrChannelNotConfigured)

	// Clean up badJSON, create valid empty JSON enabled EXT channel
	require.NoError(t, entClient.Client().NotificationChannel.DeleteOneID(badJSON.ID).Exec(sysCtx))
	enExt, err := entClient.Client().NotificationChannel.Create().
		SetName("ext-en-162").
		SetType(extType).
		SetStatus(notificationchannel.StatusOn).
		SetSettings("{}").
		Save(sysCtx)
	require.NoError(t, err)
	_ = sender.Precheck(sysCtx, enExt.ID)
	_ = sender.Precheck(sysCtx, 0)
	_, err = sender.Send(sysCtx, &SendRequest{ChannelID: enExt.ID, Title: "t", Content: "c"})
	require.Error(t, err)
}
