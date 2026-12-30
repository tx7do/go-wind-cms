package audit

import "strings"

// 数据分类码，与前端 i18n（enum.dataAccessAuditLog.dataCategory.*）一一对应。
const (
	CategoryUserData      = "USER_DATA"
	CategoryOrgData       = "ORG_DATA"
	CategoryAccessControl = "ACCESS_CONTROL"
	CategoryTenantData    = "TENANT_DATA"
	CategoryMessage       = "MESSAGE_DATA"
	CategoryAuditLog      = "AUDIT_LOG"
	CategorySystemConfig  = "SYSTEM_CONFIG"
	CategoryContentData   = "CONTENT_DATA"
	CategoryUnknown       = "UNKNOWN"
)

// ClassifyTable 按表名映射数据分类码；未匹配返回 UNKNOWN。
// 上游映射基础上补 CMS 自有域表（内容/通知/Flow/配额/AI 等）。
func ClassifyTable(table string) string {
	t := strings.ToLower(strings.Trim(table, `"`))
	switch {
	case strings.HasSuffix(t, "_audit_logs"), t == "sys_policy_evaluation_logs":
		return CategoryAuditLog
	case t == "sys_users", strings.HasPrefix(t, "sys_user_"):
		return CategoryUserData
	case strings.HasPrefix(t, "sys_org_units"),
		strings.HasPrefix(t, "sys_positions"),
		strings.HasPrefix(t, "sys_membership"):
		return CategoryOrgData
	case t == "sys_tenants", t == "sys_plans", strings.HasPrefix(t, "sys_plan_"),
		t == "sys_tenant_quotas", t == "sys_tenant_branding":
		return CategoryTenantData
	case strings.HasPrefix(t, "sys_internal_message"),
		strings.HasPrefix(t, "sys_notification"):
		return CategoryMessage
	case t == "sys_apis", t == "sys_menus",
		strings.HasPrefix(t, "sys_roles"),
		strings.HasPrefix(t, "sys_role_"),
		strings.HasPrefix(t, "sys_permission"),
		strings.HasPrefix(t, "sys_login_polic"):
		return CategoryAccessControl
	case strings.HasPrefix(t, "sys_dict"),
		t == "sys_languages",
		t == "sys_files",
		strings.HasPrefix(t, "sys_tasks"),
		strings.HasPrefix(t, "sys_configs"),
		strings.HasPrefix(t, "sys_notification_channel"),
		strings.HasPrefix(t, "sys_notification_template"):
		return CategorySystemConfig
	case // CMS 内容域（posts/pages/categories/tags/models/components/media）
		strings.HasPrefix(t, "posts"),
		strings.HasPrefix(t, "pages"),
		strings.HasPrefix(t, "categories"),
		strings.HasPrefix(t, "tags"),
		strings.HasPrefix(t, "content_"),
		strings.HasPrefix(t, "component_"),
		strings.HasPrefix(t, "field_definition"),
		strings.HasPrefix(t, "media_"),
		t == "comments", strings.HasPrefix(t, "comment"),
		strings.HasPrefix(t, "post_"), strings.HasPrefix(t, "page_"),
		strings.HasPrefix(t, "review_log"):
		return CategoryContentData
	default:
		return CategoryUnknown
	}
}
