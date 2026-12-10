<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Content Hub" />

# GoWind Content Hub

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-19.x-61DAFB?logo=react&logoColor=white)](https://react.dev/)
[![Flutter](https://img.shields.io/badge/Flutter-3.x-02569B?logo=flutter&logoColor=white)](https://flutter.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.9-00ADD8?logo=go&logoColor=white)](https://go-kratos.dev/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-cms?style=flat-square)](https://github.com/tx7do/go-wind-cms/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

[English](./README.en-US.md) | **中文** | [日本語](./README.ja-JP.md)

</div>

---

GoWind Content Hub（中文名「风行」，无头内容中枢）是一款开箱即用的企业级 Golang 全栈 Headless 内容平台，为企业提供灵活、可扩展的全域内容管理与分发解决方案。

**核心亮点：**

- **API 优先** — 完整的 RESTful / gRPC 双协议接口，OpenAPI 文档自动生成
- **多端适配** — 前台支持 Vue、React、Taro（小程序）、Flutter 四套前端
- **多租户架构** — 租户数据隔离，自动初始化角色与管理员
- **精细化权限** — 菜单权限、接口权限、数据权限三级管控，支持按钮级控制
- **原生多语言** — 内容、菜单、提示信息统一翻译管理，支撑出海业务
- **微服务架构** — 基于 go-kratos，支持服务发现、链路追踪、分布式事务

## 演示地址

| 演示类型           | 访问地址                                                                                 |
|:---------------|:-------------------------------------------------------------------------------------|
| 管理后台           | [https://admin.cms.gowind.cloud](https://admin.cms.gowind.cloud)                     |
| 后台 API Swagger | [https://api.admin.cms.gowind.cloud/docs/](https://api.admin.cms.gowind.cloud/docs/) |
| 前台 API Swagger | [https://api.cms.gowind.cloud/docs/](https://api.cms.gowind.cloud/docs/)             |
| Vue 前台         | [https://vue.cms.gowind.cloud](https://vue.cms.gowind.cloud)                         |
| React 前台       | [https://react.cms.gowind.cloud](https://react.cms.gowind.cloud)                     |
| Taro 前台        | [https://taro.cms.gowind.cloud](https://taro.cms.gowind.cloud)                       |
| Flutter 前台     | [https://flutter.cms.gowind.cloud](https://flutter.cms.gowind.cloud)                 |

> 所有演示站点通用账号：`admin` / `admin`

## 技术栈

### 后端

| 层级     | 技术                                                                                   | 说明          |
|:-------|:-------------------------------------------------------------------------------------|:------------|
| 语言     | [Go 1.25+](https://go.dev/)                                                          | 高性能编译型语言    |
| 框架     | [go-kratos](https://go-kratos.dev/)                                                  | B站开源微服务框架   |
| 依赖注入   | 手写装配（wiring.go）                                                                  | 无 DI 框架，`make register` 辅助登记 |
| ORM    | [Ent](https://entgo.io/)                                                             | Go 实体框架     |
| 数据库    | [PostgreSQL](https://www.postgresql.org/) / [MySQL](https://www.mysql.com/)          | 关系型数据库      |
| 缓存     | [Redis](https://redis.io/)                                                           | 内存数据库       |
| 对象存储   | [SeaweedFS](https://github.com/seaweedfs/seaweedfs)                                  | 兼容 S3 的对象存储（MinIO 停维护后的替代） |
| 搜索引擎   | [OpenSearch](https://opensearch.org/)                                                | 全文检索        |
| 服务注册   | [Etcd](https://etcd.io/) / [Consul](https://www.consul.io/)                          | 服务发现与配置     |
| 链路追踪   | [Jaeger](https://www.jaegertracing.io/) + [OpenTelemetry](https://opentelemetry.io/) | 分布式可观测      |
| API 定义 | [Protobuf](https://protobuf.dev/) + [buf.build](https://buf.build/)                  | 接口契约优先      |
| 权限引擎   | [Casbin](https://casbin.org/) / [OPA](https://www.openpolicyagent.org/)              | 策略驱动鉴权      |

### 管理后台前端

| 技术                                            | 说明         |
|:----------------------------------------------|:-----------|
| [React 19](https://react.dev/)                | 渐进式前端框架    |
| [TypeScript](https://www.typescriptlang.org/) | 类型安全       |
| [Ant Design](https://ant.design/)             | 企业级 UI 组件库 |
| [ProComponents](https://procomponents.ant.design/) | 企业级中后台组件 |

### 前台展示前端

**先分清两类"前端"**：本项目有两类面向使用者的界面。**管理后台**给您团队的运营人员使用——在电脑浏览器里打开，负责写文章、管评论、配站点；**前台**给您的读者 / 客户使用——他们浏览您发布的内容。后端只有一套，内容一经发布，下列四套前台读到的都是同一份数据，**按读者所在的渠道选择一套（或几套）即可，不必全部部署**。

| 版本 | 技术栈 | 运行位置 | 典型场景 |
|:---|:---|:---|:---|
| Vue | [Nuxt.js](https://nuxt.com/) + [shadcn-vue](https://www.shadcn-vue.com/) | 电脑 / 手机浏览器（网页） | 企业官网、内容门户、博客、资讯站，对搜索引擎收录（SEO）友好 |
| React | [Next.js](https://nextjs.org/) + [shadcn/ui](https://ui.shadcn.com/) | 电脑 / 手机浏览器（网页） | 与 Vue 版功能对等，按团队技术偏好二选一 |
| Taro | [Taro](https://docs.taro.zone/en/docs/) + React + [shadcn/ui](https://ui.shadcn.com/) | **微信小程序**，也可编译为 H5 手机网页 | 微信内运营：扫码 / 搜索即用，无需下载安装 App |
| Flutter | [Flutter](https://flutter.dev/) + [BLoC](https://bloclibrary.dev/) | **iOS / Android 手机 App**（从应用商店安装） | 需要独立 App 的场景：可推送通知、可离线使用，一套代码同时生成 iOS 和 Android |

#### 名词解释（写给不了解前端的读者）

- **网页（Web）**：在浏览器里输入网址即可访问，电脑、手机都行，不需要安装任何软件。React 版与 Vue 版属于这一类，且都支持 **SSR**（服务端渲染：页面先在服务器上拼好再发给浏览器，搜索引擎抓取更容易，有利于 **SEO**——让您的文章更容易被百度 / Google 收录和搜到）。
- **H5**：在手机上通过微信或移动浏览器打开的移动版网页，本质仍是网页，免安装、点开即看。
- **微信小程序**：寄宿在微信内部运行的"轻量应用"，用户扫码或在微信里搜索即可打开，不用下载、不占手机桌面，是国内微信生态（公众号引流、社群分享、线下扫码）最常用的载体。
- **原生 App**：从 App Store / 各大安卓应用商店下载、安装到手机桌面的应用程序，运行体验最流畅，可以使用推送通知、相机、离线存储等手机系统能力。Flutter 的价值在于**一套代码同时生成 iOS 和 Android 两个版本**，免去双端重复开发。

#### 如何选择前台？

- 读者通过浏览器访问您的网址（官网 / 门户 / 博客）→ 选 **React** 或 **Vue**，两者功能对等，团队熟悉哪个技术栈就选哪个。
- 目标用户主要在微信里（公众号、社群、线下扫码引流）→ 选 **Taro**（微信小程序）。
- 需要在应用商店上架自己的 App，或依赖推送通知等手机能力 → 选 **Flutter**。
- 支持组合部署：例如官网用 React、微信小程序用 Taro，两套前台消费同一份内容与配置，无需重复录入。

## 核心功能

### 组织与权限

| 功能    | 说明                                      |
|:------|:----------------------------------------|
| 多租户管理 | 租户新增、启用/禁用、套餐配置与数据隔离；新增租户自动初始化角色与管理员 |
| 用户管理  | 用户全生命周期管理，支持多角色、多部门绑定，高级条件查询      |
| 角色管理  | 角色与角色分组管理，精细化配置菜单权限、接口权限与数据权限           |
| 权限管理  | 权限分组、菜单节点与权限点管理，支持按钮级细粒度控制，完整权限闭环       |
| 菜单管理  | 可视化菜单配置，支持目录、页面、按钮三级，按权限动态渲染            |
| OpenAPI 凭证 | 租户级 AK/SK 机器凭证管理，令牌交换签发短期 JWT，IP+AK 防爆破限流 |
| 租户配额  | 用户/存储/API 调用/AI Token 四类配额按租户直配，闸门硬执行 + 水位告警，个人中心自助用量面板 |
| 登录策略  | IP/时间/设备/地区四维度黑白名单，全局+定向两段式执行；口令有效期超期拒登录 |
| 部门管理  | 多级部门树形管理，联动绑定用户，划分组织层级                  |

### 内容与站点

| 功能    | 说明                                          |
|:------|:--------------------------------------------|
| 内容建模  | 可视化自定义内容模型，支持文本、数字、富文本、图片、文件、关联等字段类型        |
| 内容管理  | 内容增删改查、发布/下架、置顶、排序、回收站与批量操作；富文本/Markdown 编辑 |
| 分类管理  | 多级分类树形管理，支持绑定内容模型，前台按分类快速筛选                 |
| 标签管理  | 标签增删改查与内容关联，支持按标签检索与聚合展示                    |
| 评论管理  | 评论审核、删除、回复、屏蔽，可按内容、用户、时间筛选                  |
| 多语言管理 | 语种管理、内容/菜单/提示统一翻译，原生国际化支持                   |
| 站点管理  | 多站点独立配置，独立域名、标题、Logo、SEO 与展示风格              |
| 站点配置  | 基础信息、SEO、上传限制、邮件/短信等全局参数配置             |
| 页面搭建  | Section 区块式页面编辑器（富文本/图集/表单等 14 类区块），前台三端渲染 |
| 审批工作流 | 帖子提交审核→通过/驳回，审核结果自动通知作者（站内信+邮件），权限卡点按接口绑定角色 |
| 内容实验 | A/B 随机分流与受众定向（locale/设备/登录态/参数），变体整页替换，参与统计 |
| 协同编辑锁 | 帖子/页面编辑页他人持锁提示（Redis 软锁心跳续期），防同时覆盖 |
| 实时协同编辑 | 富文本多人同编实时合并 + 在线光标（内嵌 ygo 引擎，房间按内容+语言隔离），保存仍走显式保存链路 |
| 内容版本化 | 保存自动落全量快照，版本列表、与当前内容行级 diff、一键恢复          |
| 草稿预览  | 编辑页一键新标签预览草稿（短时效签名令牌，不暴露后台）              |
| 重定向管理 | 301/302 重定向规则维护，导出 nginx map 配置，公开查询端点供 SSR 中间件消费 |
| 表单提交  | 页面 FORM 区块访客提交收集，管理端列表/详情/CSV 导出             |
| URL 重定向 | 见重定向管理                                      |

### 系统与运维

| 功能           | 说明                                    |
|:-------------|:--------------------------------------|
| 文件资源管理       | 图片/文档/视频统一管理，支持本地或 OSS 云存储，预览、下载、分组管理 |
| 字典管理         | 数据字典大类与子项管理，联动查询、排序、导入导出              |
| 接口管理         | 后端接口统一维护与自动同步，树形展示，可配置请求参数与响应结果       |
| 任务调度         | 定时任务管理，支持启动/暂停/立即执行，查看执行记录与运行日志       |
| 消息通知         | 多级消息分类，向指定用户发送消息，查看已读状态与已读时间          |
| 站内信          | 个人消息中心，支持查看、删除、单条/全部已读                |
| 登录日志         | 登录成功/失败日志，含账号、IP、归属地、设备、时间，支持查询导出     |
| 操作日志         | 全链路操作日志，记录操作人、IP、请求参数与结果，支持详情追溯       |
| 个人中心         | 个人信息编辑、头像修改、密码重置、登录记录查看               |
| Headless API | 完整 OpenAPI 接口，支持内容 CRUD，适配多端调用；另有 GraphQL 只读内容查询（帖子/页面/分类/标签，独立 `:6702` 端点）        |
| Webhook 事件外发 | 内容事件（发布/更新/删除）HMAC 签名异步投递，投递记录可查 |
| 邮件出站  | 系统通知异步 SMTP 投递，SMTP 可视化配置（凭据加密落库）+ 测试发送 |
| 接口同步  | OpenAPI 对账式同步接口表（非空表安全，ID 稳定保护角色绑定）   |
| 备份恢复  | 核心身份/权限/组织 24 表一键异步备份（对象存储桶 + 项目前缀隔离），空库整体恢复保留原 ID，桶生命周期按保留期清理 |
| 系统参数  | 平台全局动态 KV 配置，参数管理页可视化调整，进程内缓存 + Redis 多实例失效广播；内置等保口令策略阈值 |
| 在线会话  | 全量在线会话列表与强制下线，支持用户名/IP 过滤        |
| 服务器监控 | Go 运行时/数据库连接池/主机信息只读仪表盘（10s 自动刷新）   |
| Redis 缓存监控 | INFO 分区树、DBSIZE 与慢日志只读面板               |

### 社交分发

| 功能    | 说明                                                          |
|:------|:------------------------------------------------------------|
| 社交账号 | 连接 10 个平台——Bluesky / Mastodon / DEV.to / Telegram / WordPress / **微信公众号** / Nostr / 微博 / LinkedIn / **博客园**（MetaWeblog，多数免开发者审核），凭据保存时在线验证、AES-GCM 加密落库，读取只回脱敏标识 |
| 内容分发 | 按平台覆盖文案与标题，定时/立即发布到社交平台；状态机全程跟踪，失败可一键重试  |
| 发布日历 | 日历/列表双视图，按月查看发布计划，点选日期快速排期                          |
| 互动统计 | 平台点赞/回复/转发快照回拉，手动即时刷新 + 周期自动同步                      |

### AI 助手

| 功能    | 说明                                                                 |
|:------|:-------------------------------------------------------------------|
| 模型提供商 | OpenAI 兼容端点管理（云端 API / 本地 Ollama），API Key 加密落库，用量记账与统计       |
| 对话助手  | SSE 流式对话，挂载 CMS 域只读工具（内容概览/帖子查询/评论统计），工具调用过程可见    |
| 知识库 RAG | 文档上传（txt/md/docx/pdf）自动切片向量化入 pgvector，对话检索注入相关片段        |
| 智能问数  | 自然语言→只读 SQL→结构化结果，表白名单与租户谓词 fail-closed，防注入四重护栏      |
| 内容语义搜索 | 帖子标题/摘要向量化入全局搜索（Ctrl+K），语义命中直达编辑页，支持增量/全量重建 |
| 安全洞察  | Dashboard 规则预筛 24h 审计异常模式，LLM 总评按界面语言生成（平台用户专属）           |
| AI 内容生成 | 帖子标题/摘要/正文、页面标题、分类/标签描述、评论回复、角色描述等表单一键 AI 生成 |
| 用量统计  | 对话/生成/embedding 全调用记账，当月汇总与服务端全量导出                     |
| AI Agent 编排 | 可视化画布编排五类节点（开始/知识检索/LLM/条件/结束），同步试运行逐节点 trace + SSE 实时轨迹，运行台账与用量记账 |

## 项目结构

```
go-wind-cms/
├── backend/                        # 后端服务
│   ├── api/                        # Protobuf API 定义 & 生成代码
│   │   ├── protos/                 # .proto 源文件
│   │   └── gen/                    # 生成代码 (Go / TypeScript / OpenAPI)
│   ├── app/
│   │   ├── admin/service/          # 管理后台服务 (HTTP/gRPC)
│   │   ├── app/service/            # 前台应用服务 (HTTP/gRPC)
│   │   └── core/service/           # 核心业务服务 (业务逻辑 + 数据层)
│   ├── pkg/                        # 公共包 (鉴权/加密/事件总线/JWT/中间件/OSS...)
│   └── scripts/                    # 部署脚本 (Docker/PM2/环境安装)
├── frontend/
│   ├── admin/                      # 管理后台前端 (React 19 + Ant Design 6 + ProComponents)
│   └── app/                        # 前台应用
│       ├── react/                  # React 前台 (Next.js)
│       ├── vue/                    # Vue 前台 (Nuxt.js)
│       ├── taro/                   # Taro 前台 (微信小程序/H5)
│       └── flutter_app/            # Flutter 前台 (跨平台原生)
└── docs/                           # 文档 & 截图
```

## 快速开始

### 环境要求

- Go 1.25+
- Docker & Docker Compose
- Node.js 18+ & pnpm
- buf (Protobuf 工具链)

### 1. 启动依赖服务

```bash
cd backend

# Windows
.\scripts\docker\libs_only.ps1

# Linux / macOS
./scripts/docker/libs_only.sh
```

### 2. 启动后端服务

```bash
# 推荐方式：使用 gow CLI
gow run admin

# 或在 IDE 中直接调试运行
```

### 3. 启动前端

```bash
# 管理后台
cd frontend/admin
pnpm install
pnpm dev

# React 前台
cd frontend/app/react
pnpm install
pnpm dev
```

### 常用命令

```bash
cd backend

# 生成 Protobuf API 代码
make api

# 生成 OpenAPI 文档
make openapi

# 生成 TypeScript 代码
make ts

# 一键生成全部代码 (ent + api + openapi)
make gen

# 构建所有服务
make build

# 运行测试
make test
```

> 更多开发工作流请参考 [后端文档](./backend/README.md) 和 [脚本指南](./backend/scripts/WORKFLOWS_AND_BEST_PRACTICES.md)。

## 后台截图

<table>
    <tr>
        <td><img src="./docs/images/admin_login.png" alt="后台用户登录界面"/></td>
        <td><img src="./docs/images/admin_forgot_password.png" alt="后台找回密码界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_post_list.png" alt="后台帖子列表"/></td>
        <td><img src="./docs/images/admin_post_edit.png" alt="后台帖子编辑"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_category_list.png" alt="后台分类列表"/></td>
        <td><img src="./docs/images/admin_category_edit.png" alt="后台分类编辑"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_tag_list.png" alt="后台标签列表"/></td>
        <td><img src="./docs/images/admin_tag_edit.png" alt="后台标签编辑"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_comment_list.png" alt="后台评论列表"/></td>
        <td><img src="./docs/images/admin_site_list.png" alt="后台站点列表"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_site_setting_list.png" alt="后台站点配置列表"/></td>
        <td><img src="./docs/images/admin_navigation_list.png" alt="后台导航列表"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_analysis.png" alt="后台数据分析"/></td>
        <td><img src="./docs/images/admin_media_asset_list.png" alt="后台媒体资源列表"/></td>
    </tr>
</table>

## 前台截图

<table>
    <tr>
        <td><img src="./docs/images/react_app_login.png" alt="React 前台登录界面"/></td>
        <td><img src="./docs/images/react_app_register.png" alt="React 前台注册界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_homepage.png" alt="React 前台主页"/></td>
        <td><img src="./docs/images/react_app_about.png" alt="React 前台关于页面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_post_list.png" alt="React 前台帖子列表"/></td>
        <td><img src="./docs/images/react_app_post_detail.png" alt="React 前台帖子详情"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_category_list.png" alt="React 前台分类列表"/></td>
        <td><img src="./docs/images/react_app_category_detail.png" alt="React 前台分类详情"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_tag_list.png" alt="React 前台标签列表"/></td>
        <td><img src="./docs/images/react_app_tag_detail.png" alt="React 前台标签详情"/></td>
    </tr>
</table>

## 小程序截图（Taro · H5 预览）

<table>
    <tr>
        <td><img src="./docs/images/taro_app_homepage.png" alt="小程序首页"/></td>
        <td><img src="./docs/images/taro_app_post_list.png" alt="小程序文章列表"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/taro_app_post_detail.png" alt="小程序文章详情"/></td>
        <td><img src="./docs/images/taro_app_login.png" alt="小程序登录页"/></td>
    </tr>
</table>

## Flutter 截图（Web 预览）

<table>
    <tr>
        <td><img src="./docs/images/flutter_app_homepage.png" alt="Flutter 首页"/></td>
        <td><img src="./docs/images/flutter_app_explore.png" alt="Flutter 发现页"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/flutter_app_post_detail.png" alt="Flutter 文章详情"/></td>
        <td><img src="./docs/images/flutter_app_profile.png" alt="Flutter 个人中心"/></td>
    </tr>
</table>

## 联系我们

- 微信个人号：`yang_lin_bo`（备注：`go-wind-cms`）
- 掘金专栏：[go-wind-cms](https://juejin.cn/column/7541283508041826367)

## 参与贡献

我们欢迎各种形式的贡献，包括但不限于：

- 提交 [Issue](../../issues) 报告 Bug 或提出功能建议
- 提交 [Pull Request](../../pulls) 修复问题或添加新功能
- 完善文档和翻译
- 分享使用经验

## 开源许可

本项目基于 [MIT License](./LICENSE) 开源。

## 致谢

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

感谢 [JetBrains](https://jb.gg/OpenSource) 提供的免费 GoLand & WebStorm 开源许可。
