"""审计日志三产线接线 E2E：数据日志（SQL 捕获）、权限日志（写方法中间件）、
策略日志（鉴权评估装饰器）。

链路：
  1. 权限日志：平台管理员建角色（POST 写操作）→ sys_permission_audit_logs 落行
     （target_type=role/action=CREATE/target_id 命中/target_name 取自请求体）
  2. 策略日志：任意已认证请求 → sys_policy_evaluation_logs 每请求一行
     （result=true、request_path 命中、engine=noop 如实记录；permission_id 由
     路由反查尽力填充）
  3. 数据日志：请求触发的 SQL → sys_data_access_audit_logs 落行
     （sql_text 已脱敏无字面量、data_category 命中、审计表自身 INSERT 不自捕）
  4. 读方法不产权限日志；登录端点跳过

前置：core/admin 已启动（含本批二进制）；redis 运行中。
用法：python test_audit_wiring.py
"""
import time
import urllib.parse

from common import AdminApi, admin_login

passed = failed = 0


def check(name, cond, extra=""):
    global passed, failed
    if cond:
        passed += 1
        print(f"  ✅ {name} {extra}")
    else:
        failed += 1
        print(f"  ❌ {name} {extra}")


def wait_for(pred, timeout=30):
    deadline = time.time() + timeout
    while time.time() < deadline:
        if pred():
            return True
        time.sleep(0.5)
    return False


def latest(api, path_fmt, **params):
    _o = urllib.parse.quote('["-id"]')
    qs = f"orderBy={_o}&pageSize=20"
    for k, v in params.items():
        qs += f"&{k}={v}"
    return api(f"{path_fmt}?{qs}").get("items") or []


def main():
    TS = int(time.time())
    hdr = admin_login("admin", "admin")
    api = AdminApi(hdr)
    print("🧪 已登录平台管理员")

    # ── 1. 权限日志：建角色写操作 ────────────────────────────────
    print("\n[1] 权限日志（写方法）")
    rname = f"audit-e2e-{TS}"
    api("/admin/v1/roles", "POST", {
        "data": {"name": rname, "code": rname, "type": "TENANT", "status": "ON", "remark": "audit e2e"},
    })
    # 角色 Create 回空体：列表回查新建行 id
    roles = api("/admin/v1/roles?page=1&pageSize=50").get("items") or []
    role_id = next((it.get("id") for it in roles if it.get("code") == rname), None)
    check("创建测试角色", bool(role_id), f"id={role_id}")

    def find_perm_row():
        # CREATE 请求路径无数字段（target_id 留空），锚 targetName
        rows = latest(api, "/admin/v1/permission-audit-logs")
        return next((it for it in rows
                     if it.get("targetType") == "role"
                     and it.get("action") == "CREATE"
                     and it.get("targetName") == rname), None)

    got = wait_for(lambda: find_perm_row() is not None, timeout=30)
    row = find_perm_row()
    check("权限日志落 CREATE 行", got, "targetType=role")
    if row:
        check("action=CREATE", row.get("action") == "CREATE", f"action={row.get('action')}")
        check("target_name 取自请求体", row.get("targetName") == rname,
              f"targetName={row.get('targetName')}")
        check("操作者钉到管理员#1", str(row.get("operatorId")) == "1",
              f"operatorId={row.get('operatorId')}")
        check("reason 带方法+路径", "POST /admin/v1/roles" in str(row.get("reason")),
              f"reason={str(row.get('reason'))[:60]}")
        check("log_hash 已计算", bool(row.get("logHash")))

    # ── 2. 策略日志：每请求一行 ──────────────────────────────────
    print("\n[2] 策略日志（鉴权评估）")
    api("/admin/v1/roles?page=1&pageSize=1")

    def find_eval_row():
        rows = latest(api, "/admin/v1/policy-evaluation-logs")
        return next((it for it in rows
                     if it.get("requestPath") == "/admin/v1/roles"
                     and it.get("requestMethod") == "GET"), None)

    got_eval = wait_for(lambda: find_eval_row() is not None, timeout=30)
    eval_row = find_eval_row()
    check("策略评估日志落行（GET /admin/v1/roles）", got_eval)
    if eval_row:
        check("result=true（noop 引擎放行）", eval_row.get("result") is True,
              f"result={eval_row.get('result')}")
        check("effect_details 带 engine 字样", "engine=" in str(eval_row.get("effectDetails")),
              f"effectDetails={str(eval_row.get('effectDetails'))[:60]}")
        check("操作者命中", str(eval_row.get("userId")) == "1",
              f"userId={eval_row.get('userId')}")
        # 路由反查 enrichment：/admin/v1/roles GET 已在接口管理登记
        check("permission_id 反查命中（尽力而为）", eval_row.get("permissionId") not in (None, 0, "0"),
              f"permissionId={eval_row.get('permissionId')}")
        check("evaluation_context 快照含 engine/subject",
              "engine" in str(eval_row.get("evaluationContext")), "")

    # ── 3. 数据日志：SQL 捕获 ────────────────────────────────────
    print("\n[3] 数据日志（SQL 捕获）")

    def find_data_row():
        rows = latest(api, "/admin/v1/data-access-audit-logs")
        return next((it for it in rows
                     if it.get("tableName") and "sys_roles" in str(it.get("tableName"))), None)

    got_data = wait_for(lambda: find_data_row() is not None, timeout=30)
    data_row = find_data_row()
    check("数据日志落 SQL 行（涉及 sys_roles）", got_data)
    if data_row:
        check("sql_text 已脱敏（无明文字面量）",
              "$1" in str(data_row.get("sqlText")) or "?" in str(data_row.get("sqlText"))
              or "'" not in str(data_row.get("sqlText")).replace("''", ""),
              f"sqlText={str(data_row.get('sqlText'))[:70]}")
        check("data_category=ACCESS_CONTROL", data_row.get("dataCategory") == "ACCESS_CONTROL",
              f"dataCategory={data_row.get('dataCategory')}")
        check("data_source=postgres", data_row.get("dataSource") == "postgres",
              f"dataSource={data_row.get('dataSource')}")
        check("sql_digest 非空", bool(data_row.get("sqlDigest")))
        check("user_id 命中", str(data_row.get("userId")) == "1",
              f"userId={data_row.get('userId')}")

    # 审计表自身 INSERT 不自捕（SinkKey 防递归）：最新数据日志行不该是
    # INSERT INTO sys_data_access_audit_logs 自身
    rows = latest(api, "/admin/v1/data-access-audit-logs")
    self_rows = [it for it in rows
                 if "sys_data_access_audit_logs" in str(it.get("tableName", ""))
                 and it.get("accessType") == "INSERT"]
    check("审计表自身 INSERT 不进数据日志（SinkKey）", len(self_rows) == 0,
          f"selfRows={len(self_rows)}")

    # ── 4. 读方法不产权限日志 ────────────────────────────────────
    print("\n[4] 读方法跳过")
    perm_rows = latest(api, "/admin/v1/permission-audit-logs")
    read_rows = [it for it in perm_rows
                 if it.get("action") == "OTHER"
                 and "GET" in str(it.get("reason", ""))]
    check("无 GET 产生的权限日志行", len(read_rows) == 0, f"readRows={len(read_rows)}")

    # ── 5. 清理 ──────────────────────────────────────────────────
    print("\n[5] 清理")
    if role_id:
        api(f"/admin/v1/roles/{role_id}", "DELETE")
    print("清理完成（审计日志行保留为数据）")

    print(f"\n{'='*40}\n通过 {passed} / 失败 {failed}")
    raise SystemExit(1 if failed else 0)


if __name__ == "__main__":
    main()
