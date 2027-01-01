package logging

import (
	"testing"

	"github.com/stretchr/testify/require"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
)

func TestTargetNameFromBody_Phase163(t *testing.T) {
	require.Equal(t, "", targetNameFromBody(nil))
	require.Equal(t, "", targetNameFromBody([]byte("{bad")))
	require.Equal(t, "", targetNameFromBody([]byte(`{"id":1}`)))
	require.Equal(t, "alice", targetNameFromBody([]byte(`{"data":{"username":"alice"}}`)))
	require.Equal(t, "editor", targetNameFromBody([]byte(`{"roleName":"editor"}`)))
	require.Equal(t, "CODE_B", targetNameFromBody([]byte(`{"permCode":"CODE_A","otherCode":"CODE_B"}`)))
	require.Equal(t, "main", targetNameFromBody([]byte(`{"name":"main","roleName":"fallback"}`)))
}

func TestLoginRiskScoreAndFactors_Phase163(t *testing.T) {
	m := &LoginAuditLogMiddleware{}
	require.Equal(t, uint32(0), m.computeRiskScore(nil))
	require.Nil(t, m.computeRiskFactors(nil))

	// High risk: failed, anonymous, no device, empty IP
	la := &auditV1.LoginAuditLog{
		Status: auditV1.LoginAuditLog_FAILED.Enum(),
	}
	score := m.computeRiskScore(la)
	require.Equal(t, uint32(85), score)
	require.Equal(t, auditV1.LoginAuditLog_HIGH, m.levelFromScore(score))
	factors := m.computeRiskFactors(la)
	require.Contains(t, factors, RiskFactorFailedLogin)
	require.Contains(t, factors, RiskFactorAnonymousLogin)
	require.Contains(t, factors, RiskFactorIpMissing)

	// Private IP lowers score (clamped >= 0)
	userID := int64(10)
	username := "bob"
	ip := "10.0.0.1"
	laLow := &auditV1.LoginAuditLog{
		Status:    auditV1.LoginAuditLog_SUCCESS.Enum(),
		UserId:    &userID,
		Username:  &username,
		IpAddress: &ip,
		DeviceInfo: &auditV1.DeviceInfo{
			ClientId: strPtr("cid-1"),
		},
	}
	scoreLow := m.computeRiskScore(laLow)
	require.Equal(t, uint32(0), scoreLow)
	require.Equal(t, auditV1.LoginAuditLog_LOW, m.levelFromScore(scoreLow))
	factorsLow := m.computeRiskFactors(laLow)
	require.Contains(t, factorsLow, RiskFactorInternalIP)
}

func TestHashAndSignature_Phase163(t *testing.T) {
	a := &ApiAuditLogMiddleware{}
	require.Empty(t, a.hashLog(nil))
	require.Empty(t, a.signature(nil))

	l := &LoginAuditLogMiddleware{}
	require.Empty(t, l.hashLog(nil))
	require.Empty(t, l.signature(nil))

	p := &PermissionAuditLogMiddleware{}
	require.Empty(t, p.hashLog(nil))
	require.Empty(t, p.signature(nil))
}

func TestPlatformAndDeviceInfo_Phase163(t *testing.T) {
	require.NotEmpty(t, detectPlatformFromUA("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)"))
	require.NotEmpty(t, detectPlatformFromUA("Mozilla/5.0 (Linux; Android 14; Pixel 8)"))
	require.NotEmpty(t, detectPlatformFromUA("Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0)"))
	require.NotEmpty(t, detectPlatformFromUA("Mozilla/5.0 (Windows NT 10.0; Win64; x64)"))
	require.NotEmpty(t, detectPlatformFromUA("Mozilla/5.0 (X11; Linux x86_64)"))
	require.NotEmpty(t, detectPlatformFromUA("curl/8.0.1"))
	require.Equal(t, "Other", detectPlatformFromUA(""))
}

func strPtr(s string) *string { return &s }
