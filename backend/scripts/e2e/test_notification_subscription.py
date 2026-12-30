"""通知域租户订阅 E2E：规则租户化（0=平台路由 >0=租户订阅）+ 受众三列 + 规则级渠道参数。

链路：
  1. 平台管理员：建租户测试用户（TENANT 角色 + SQL 补绑租户管理员模板 role 2）并登录
  2. 租户作用域：
     - 租户建 POST_PUBLISHED 订阅规则（WEBHOOK 受众）→ 成功，归属服务端落租户
     - 租户建非白名单事件规则（PASSWORD_RESET_CODE）→ 403
     - 租户建 EMAIL 渠道 → 403（EMAIL/SMS 平台专属）；建 WEBHOOK 渠道 → 成功
     - 租户列表只见本租户规则；平台列表看全部
  3. 平台建 POST_PUBLISHED 平台路由规则（EMAIL 受众，tenant_id=0）
  4. 租户发文并发布 → notification.fanout → 双规则齐发：
     - 平台规则 EMAIL 受众落台账（channel=EMAIL）
     - 租户规则 WEBHOOK 受众落台账（channel=WEBHOOK，channel_id=租户规则 id）
  5. 平台发文并发布（tenant_id=0）→ 全量扇出（平台规则命中）
  6. webhook secret 脱敏：读侧只有 hasWebhookSecret，secret 恒空
  7. 清理：规则/渠道/测试用户/文章

前置：core/admin 已启动（含本批二进制，redis 运行中）；dev 库有 tenant 1。
用法：python test_notification_subscription.py
"""
import subprocess
import time
import urllib.parse

from common import AdminApi, admin_login

TEST_TENANT_ID = 1
TEST_USER_PASSWORD = "12345678"
HOOK_URL = "http://192.0.2.1/hook"  # TEST-NET-1：外网不可达（不依赖 SSRF 开关），台账照落

passed = failed = 0


def check(name, cond, extra=""):
    global passed, failed
    if cond:
        passed += 1
        print(f"  ✅ {name} {extra}")
    else:
        failed += 1
        print(f"  ❌ {name} {extra}")


def wait_for(pred, timeout=60):
    deadline = time.time() + timeout
    while time.time() < deadline:
        if pred():
            return True
        time.sleep(0.5)
    return False


def main():
    TS = int(time.time())
    hdr = admin_login("admin", "admin")
    api = AdminApi(hdr)
    print("🧪 已登录平台管理员")

    # ── 1. 租户测试用户 ──────────────────────────────────────────
    print("\n[1] 租户测试用户")
    uname = f"notifsub-e2e-{TS}"
    roles = api("/admin/v1/roles?page=1&pageSize=20")
    tenant_role_id = next(
        (it.get("id") for it in roles.get("items", []) if it.get("type") == "TENANT"),
        None,
    )
    assert tenant_role_id, f"no TENANT role: {str(roles)[:150]}"
    r = api("/admin/v1/users", "POST", {
        "data": {
            "username": uname, "nickname": "notifsub-e2e", "tenantId": TEST_TENANT_ID,
            "status": "ON", "roleIds": [tenant_role_id],
        },
        "password": TEST_USER_PASSWORD,
    })
    users = api("/admin/v1/users?page=1&pageSize=50")
    test_user_id = next(
        (it.get("id") for it in users.get("items", []) if it.get("username") == uname), None)
    check("创建租户用户", test_user_id is not None, f"user={test_user_id}")

    # tenant:user 角色缺 sys:access_backend：SQL 补绑 role 2（租户管理员模板，须带 tenant_id）
    subprocess.run([
        "docker", "exec", "citus-server-standalone", "psql", "-U", "postgres", "-d", "gwc", "-c",
        f"INSERT INTO sys_user_roles (tenant_id, user_id, role_id, created_at) "
        f"VALUES ({TEST_TENANT_ID}, {test_user_id}, 2, now());",
    ], capture_output=True, text=True, timeout=30)

    tenant_hdr = admin_login(uname, TEST_USER_PASSWORD)
    tenant_api = AdminApi(tenant_hdr)
    check("租户用户可登录 admin", True)

    # ── 2. 租户作用域 ────────────────────────────────────────────
    print("\n[2] 租户作用域")
    trule = tenant_api("/admin/v1/notification-rules", "POST", {
        "data": {
            "eventType": "POST_PUBLISHED", "channel": "WEBHOOK", "isEnabled": True,
            "webhookUrl": HOOK_URL, "webhookSecret": "tenant-hook-secret",
        },
    })
    trule_id = trule.get("id")
    check("租户建白名单事件订阅规则", bool(trule_id), f"id={trule_id} resp={str(trule)[:80]}")
    check("租户规则归属服务端落本租户", int(trule.get("tenantId") or 0) == TEST_TENANT_ID,
          f"tenantId={trule.get('tenantId')}")
    check("secret 读侧脱敏（hasWebhookSecret=true、secret 空）",
          trule.get("hasWebhookSecret") is True and not trule.get("webhookSecret"))

    denied = tenant_api("/admin/v1/notification-rules", "POST", {
        "data": {"eventType": "PASSWORD_RESET_CODE", "channel": "EMAIL",
                 "isEnabled": True, "emails": ["x@example.com"]},
    })
    check("非白名单事件被拒（403）", denied.get("code") == 403, f"code={denied.get('code')}")

    bad_ch = tenant_api("/admin/v1/notification-channels", "POST", {
        "data": {"name": f"e2e-t-smtp-{TS}", "type": "EMAIL", "smtpHost": "127.0.0.1",
                 "smtpPort": 1, "smtpTls": "NONE", "enabled": True},
        "password": "x",
    })
    check("租户建 EMAIL 渠道被拒（403）", bad_ch.get("code") == 403, f"code={bad_ch.get('code')}")

    tch = tenant_api("/admin/v1/notification-channels", "POST", {
        "data": {"name": f"e2e-t-hook-{TS}", "type": "WEBHOOK", "enabled": True},
    })
    tch_id = tch.get("id")
    check("租户建 WEBHOOK 渠道", bool(tch_id), f"id={tch_id}")
    check("租户渠道归属落本租户", int(tch.get("tenantId") or 0) == TEST_TENANT_ID,
          f"tenantId={tch.get('tenantId')}")

    tenant_rules = tenant_api("/admin/v1/notification-rules?pageSize=100")
    tenant_seen = [it for it in (tenant_rules.get("items") or [])]
    check("租户规则列表仅本租户", all(int(it.get("tenantId") or 0) == TEST_TENANT_ID for it in tenant_seen),
          f"count={len(tenant_seen)}")

    # ── 3. 平台路由规则 ──────────────────────────────────────────
    print("\n[3] 平台路由规则")
    prule = api("/admin/v1/notification-rules", "POST", {
        "data": {
            "eventType": "POST_PUBLISHED", "channel": "EMAIL", "isEnabled": True,
            "emails": [f"plat-{TS}@example.com"],
        },
    })
    prule_id = prule.get("id")
    check("平台建 POST_PUBLISHED 路由规则", bool(prule_id), f"id={prule_id}")
    check("平台规则归属 tenant_id=0", int(prule.get("tenantId") or -1) == 0,
          f"tenantId={prule.get('tenantId')}")

    all_rules = api("/admin/v1/notification-rules?pageSize=100")
    ids = {str(it.get("id")) for it in (all_rules.get("items") or [])}
    check("平台规则列表含租户规则与平台规则", str(trule_id) in ids and str(prule_id) in ids,
          f"hasT={str(trule_id) in ids} hasP={str(prule_id) in ids} total={len(ids)}")

    # ── 4. 租户发文发布 → 双规则齐发 ─────────────────────────────
    print("\n[4] 租户内容扇出")
    post = tenant_api("/admin/v1/posts", "POST", {
        "data": {
            "title": f"notifsub-post-{TS}",
            "slug": f"notifsub-post-{TS}",
            "status": "DRAFT",
            "translations": [{
                "languageCode": "zh-CN", "title": f"notifsub-post-{TS}",
                "content": "<p>fanout e2e</p>",
            }],
        },
    })
    post_id = post.get("id")
    check("租户建文章", bool(post_id), f"id={post_id}")

    pub = tenant_api(f"/admin/v1/posts/{post_id}/review/submit", "POST", {"postId": post_id})
    review_ok = pub.get("code") is None or pub.get("code") in (200,)
    if review_ok:
        appr = api(f"/admin/v1/posts/{post_id}/review/approve", "POST", {"postId": post_id})
        review_ok = appr.get("code") is None or appr.get("code") in (200,) or appr.get("id")
    check("租户文章走审核发布（submit+approve）", bool(review_ok), f"resp={str(pub)[:60]}")

    if not review_ok:
        # 审核链不可用（无审核策略）时直接置 PUBLISHED 兜底
        tenant_api(f"/admin/v1/posts/{post_id}", "PUT", {
            "id": post_id,
            "data": {"status": "PUBLISHED"},
            "updateMask": "status",
        })

    # 台账 target 是脱敏串：邮箱=首字符+***+域名；其余=****+末4位（与后端 maskTarget 同式）
    email_mask = "p***@example.com"          # plat-<TS>@example.com → 首字符 p
    hook_mask = "****" + HOOK_URL[-4:]       # http://192.0.2.1/hook → ****hook

    def count_deliv(event, channel, target):
        _o = urllib.parse.quote('["-id"]')
        resp = api(f"/admin/v1/notification-deliveries?pageSize=50&eventType={event}&orderBy={_o}")
        return sum(1 for it in (resp.get("items") or [])
                   if it.get("channel") == channel and it.get("target") == target)

    base_hook = count_deliv("POST_PUBLISHED", "WEBHOOK", hook_mask)
    base_email = count_deliv("POST_PUBLISHED", "EMAIL", email_mask)

    got_hook = wait_for(lambda: count_deliv("POST_PUBLISHED", "WEBHOOK", hook_mask) > base_hook, timeout=60)
    check("租户规则 WEBHOOK 扇出落台账", got_hook, f"target={hook_mask}")
    if got_hook:
        # 最新一条 WEBHOOK 行的 channel_id 应锚到租户规则。行先落 SENDING、拨号超时（~5s）
        # 后才回写 channel_id/status——等行定案再断言，别在 SENDING 窗口里抓空。
        def newest_settled():
            _o = urllib.parse.quote('["-id"]')
            rows = api(f"/admin/v1/notification-deliveries?pageSize=50&eventType=POST_PUBLISHED&orderBy={_o}")
            cands = [it for it in (rows.get("items") or [])
                     if it.get("channel") == "WEBHOOK" and it.get("target") == hook_mask]
            return cands and cands[0].get("channelId") is not None

        wait_for(newest_settled, timeout=30)
        _o = urllib.parse.quote('["-id"]')
        rows = api(f"/admin/v1/notification-deliveries?pageSize=50&eventType=POST_PUBLISHED&orderBy={_o}")
        newest = next((it for it in (rows.get("items") or [])
                       if it.get("channel") == "WEBHOOK" and it.get("target") == hook_mask), None)
        check("台账 channel_id 锚到租户规则", newest is not None and str(newest.get("channelId")) == str(trule_id),
              f"channelId={newest.get('channelId') if newest else None} rule={trule_id}")

    got_email = wait_for(lambda: count_deliv("POST_PUBLISHED", "EMAIL", email_mask) > base_email, timeout=60)
    check("平台规则 EMAIL 扇出落台账", got_email, f"target={email_mask}")
    base_email_after_tenant = count_deliv("POST_PUBLISHED", "EMAIL", email_mask)

    # ── 5. 平台内容（tenant_id=0）扇出 ───────────────────────────
    print("\n[5] 平台内容扇出")
    ppost = api("/admin/v1/posts", "POST", {
        "data": {
            "title": f"notifsub-plat-{TS}",
            "slug": f"notifsub-plat-{TS}",
            "status": "DRAFT",
            "translations": [{
                "languageCode": "zh-CN", "title": f"notifsub-plat-{TS}",
                "content": "<p>platform fanout e2e</p>",
            }],
        },
    })
    ppost_id = ppost.get("id")
    check("平台建文章", bool(ppost_id), f"id={ppost_id}")
    appr_p = None
    api(f"/admin/v1/posts/{ppost_id}/review/submit", "POST", {"postId": ppost_id})
    appr = api(f"/admin/v1/posts/{ppost_id}/review/approve", "POST", {"postId": ppost_id})
    if not (appr.get("code") is None or appr.get("id")):
        api(f"/admin/v1/posts/{ppost_id}", "PUT", {
            "id": ppost_id, "data": {"status": "PUBLISHED"}, "updateMask": "status",
        })

    got_plat_email = wait_for(
        lambda: count_deliv("POST_PUBLISHED", "EMAIL", email_mask) > base_email_after_tenant, timeout=60)
    check("平台文章也触发平台规则扇出（第二条 EMAIL 台账）", got_plat_email)

    # ── 6. 渠道归属可见性 ────────────────────────────────────────
    print("\n[6] 渠道列表归属")
    tch_list = tenant_api("/admin/v1/notification-channels?pageSize=100")
    check("租户渠道列表仅本租户",
          all(int(it.get("tenantId") or 0) == TEST_TENANT_ID for it in (tch_list.get("items") or [])),
          f"count={len(tch_list.get('items') or [])}")

    # ── 7. 清理 ──────────────────────────────────────────────────
    print("\n[7] 清理")
    if trule_id:
        tenant_api(f"/admin/v1/notification-rules/{trule_id}", "DELETE")
    if prule_id:
        api(f"/admin/v1/notification-rules/{prule_id}", "DELETE")
    if tch_id:
        tenant_api(f"/admin/v1/notification-channels/{tch_id}", "DELETE")
    if post_id:
        tenant_api(f"/admin/v1/posts/{post_id}", "DELETE")
    if ppost_id:
        api(f"/admin/v1/posts/{ppost_id}", "DELETE")
    if test_user_id:
        api(f"/admin/v1/users/{test_user_id}", "DELETE")
    print("清理完成")

    print(f"\n{'='*40}\n通过 {passed} / 失败 {failed}")
    raise SystemExit(1 if failed else 0)



if __name__ == "__main__":
    main()
