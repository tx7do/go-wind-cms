package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestParseAuditLogRetentionDays 保留期环境变量解析口径与备份保留期同款：
// 未设/非法回默认，非正值原样返回（显式关闭语义）。
func TestParseAuditLogRetentionDays(t *testing.T) {
	assert.Equal(t, 365, parseAuditLogRetentionDays(""), "未设置应回默认 365")
	assert.Equal(t, 365, parseAuditLogRetentionDays("   "), "纯空白应回默认 365")
	assert.Equal(t, 365, parseAuditLogRetentionDays("abc"), "非法值应回默认 365")
	assert.Equal(t, 365, parseAuditLogRetentionDays("bogus365"), "混入非数字应回默认 365")
	assert.Equal(t, 180, parseAuditLogRetentionDays("180"), "显式数值生效")
	assert.Equal(t, 0, parseAuditLogRetentionDays("0"), "0 显式关闭")
	assert.Equal(t, -1, parseAuditLogRetentionDays("-1"), "负值显式关闭")
}
