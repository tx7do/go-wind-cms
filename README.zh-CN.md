<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Content Hub" />

# GoWind Content Hub（风行）

**开源、可自托管的 AI 内容创作 + 多端发布 + 10 平台社媒分发工作台。**<br/>
一套 Go 后端，同时驱动 **Web 官网**、**微信小程序** 和 **Flutter App**；内置 **实时协同编辑**、**pgvector 知识库 / AI Agent 编排** 与 **多平台自动分发**。

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-19.x-61DAFB?logo=react&logoColor=white)](https://react.dev/)
[![Flutter](https://img.shields.io/badge/Flutter-3.x-02569B?logo=flutter&logoColor=white)](https://flutter.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.9-00ADD8?logo=go&logoColor=white)](https://go-kratos.dev/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-cms?style=flat-square)](https://github.com/tx7do/go-wind-cms/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

[在线演示](#在线演示) · [核心亮点](#为什么选-gowind-content-hub) · [快速开始](#快速开始) · [完整功能](#完整功能清单) · [底层架构](#底层架构一套干净的-go-微服务实战样板)

[English](./README.md) | **中文** | [日本語](./README.ja-JP.md)

</div>

---

## 为什么选 GoWind Content Hub？

大多数内容工具只做到“管文章”。**GoWind Content Hub** 用一套 MIT 开源代码，把 **AI 辅助创作 → 多人实时协同 → 多端同步渲染 → 10 平台社媒自动分发** 整条链路打通：

- **写一次，自动分发到 10 个社交平台** — 支持 Bluesky / Mastodon / DEV.to / Telegram / WordPress / **微信公众号** / Nostr / 微博 / LinkedIn / **博客园**（MetaWeblog），支持分平台文案覆盖、发布日历排期、失败状态机重试与互动数据回拉。
- **内置 AI 工作台（兼容云端 API 或本地 Ollama）** — 可视化五节点 **AI Agent 编排画布**（开始 / 知识检索 / LLM / 条件 / 结束）带 SSE 实时轨迹、**pgvector RAG 知识库**、带防注入护栏的**自然语言问数**、全局语义搜索（`Ctrl+K`）与表单一键 AI 生成。
- **内嵌实时协同编辑** — 基于 Go CRDT 引擎（`ygo`）实现富文本多人同编实时合并与在线光标；配套编辑软锁、版本自动快照与行级 diff、草稿签名预览与 A/B 内容实验。
- **一套 Go 后端，驱动四套前台** — 同一份内容直接供 **React (Next.js)**、**Vue (Nuxt.js)**、**Taro（微信小程序 / H5）** 和 **Flutter（iOS / Android）** 消费，**按需选一套即可，不必全部部署**。
- **底层是干净的 Go 微服务实战样板** — 基于 `go-kratos` + `Ent` + `Protobuf`，自带多租户、三级权限、AK/SK 机器凭证、租户配额、登录/口令策略与 24 表备份恢复。既是拿来即用的内容中枢，也是可落地的 Go 企业级参考实现。

## 在线演示

> 演示站通用账号：`admin` / `admin`

| 端 | 访问地址 | 技术栈 |
|:---|:---|:---|
| **管理后台** | [admin.cms.gowind.cloud](https://admin.cms.gowind.cloud) | React 19 + Ant Design 6 + ProComponents |
| **Vue 前台** | [vue.cms.gowind.cloud](https://vue.cms.gowind.cloud) | Nuxt.js + shadcn-vue（支持 SSR / SSG） |
| **React 前台** | [react.cms.gowind.cloud](https://react.cms.gowind.cloud) | Next.js + shadcn/ui（纯静态导出） |
| **Taro 小程序 / H5** | [taro.cms.gowind.cloud](https://taro.cms.gowind.cloud) | Taro + React + shadcn/ui |
| **Flutter App（Web 预览）** | [flutter.cms.gowind.cloud](https://flutter.cms.gowind.cloud) | Flutter + BLoC |
| **API 文档** | [后台 Swagger](https://api.admin.cms.gowind.cloud/docs/) · [前台 Swagger](https://api.cms.gowind.cloud/docs/) | 由 Protobuf 自动生成 |

## 界面预览

### 一套后端，多端同源

| React（Next.js） | Taro（微信小程序 / H5） | Flutter（iOS / Android） |
|:---:|:---:|:---:|
| <img src="./docs/images/react_app_homepage.png" alt="React 前台主页" width="320"/> | <img src="./docs/images/taro_app_homepage.png" alt="Taro 小程序首页" width="180"/> | <img src="./docs/images/flutter_app_homepage.png" alt="Flutter 首页" width="320"/> |
| <img src="./docs/images/react_app_post_detail.png" alt="React 文章详情" width="320"/> | <img src="./docs/images/taro_app_post_detail.png" alt="Taro 文章详情" width="180"/> | <img src="./docs/images/flutter_app_post_detail.png" alt="Flutter 文章详情" width="320"/> |

### 管理后台核心视图

<table>
    <tr>
        <td><img src="./docs/images/admin_post_edit.png" alt="后台文章编辑"/></td>
        <td><img src="./docs/images/admin_analysis.png" alt="后台数据分析"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_post_list.png" alt="后台文章列表"/></td>
        <td><img src="./docs/images/admin_media_asset_list.png" alt="后台媒体资源"/></td>
    </tr>
</table>

<details>
<summary><b>展开更多截图（常规 CRUD 管理、登录、次级前台页面）</b></summary>

#### 后台管理页
<table>
    <tr>
        <td><img src="./docs/images/admin_login.png" alt="后台登录界面"/></td>
        <td><img src="./docs/images/admin_forgot_password.png" alt="后台找回密码"/></td>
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
        <td><img src="./docs/images/admin_site_setting_list.png" alt="后台站点配置"/></td>
        <td><img src="./docs/images/admin_navigation_list.png" alt="后台导航列表"/></td>
    </tr>
</table>

#### React / Taro / Flutter 次级页面
<table>
    <tr>
        <td><img src="./docs/images/react_app_post_list.png" alt="React 文章列表"/></td>
        <td><img src="./docs/images/react_app_about.png" alt="React 关于页面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_category_list.png" alt="React 分类列表"/></td>
        <td><img src="./docs/images/react_app_category_detail.png" alt="React 分类详情"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_tag_list.png" alt="React 标签列表"/></td>
        <td><img src="./docs/images/react_app_tag_detail.png" alt="React 标签详情"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_login.png" alt="React 登录界面"/></td>
        <td><img src="./docs/images/react_app_register.png" alt="React 注册界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/taro_app_post_list.png" alt="Taro 文章列表"/></td>
        <td><img src="./docs/images/taro_app_login.png" alt="Taro 登录页"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/flutter_app_explore.png" alt="Flutter 发现页"/></td>
        <td><img src="./docs/images/flutter_app_profile.png" alt="Flutter 个人中心"/></td>
    </tr>
</table>

</details>

## 如何选择前台（不必全装）

本项目只有**一套后端**，四套前台读的是同一份内容——**按你的读者在哪里选一套（或组合）即可**：

| 前台 | 技术栈 | 运行载体 | 说明 |
|:---|:---|:---|:---|
| **Vue** | [Nuxt.js](https://nuxt.com/) + [shadcn-vue](https://www.shadcn-vue.com/) | Web 网页 | 支持 SSR / SSG，适合看重 SEO 的官网、资讯站、博客 |
| **React** | [Next.js](https://nextjs.org/) + [shadcn/ui](https://ui.shadcn.com/) | Web 网页 | 与 Vue 版功能对等；当前采用纯静态导出（`output: 'export'`），Nginx 直托管最省事 |
| **Taro** | [Taro](https://docs.taro.zone/en/docs/) + React + [shadcn/ui](https://ui.shadcn.com/) | 微信小程序 / H5 | 适合微信生态（公众号引流、社群分享、线下扫码） |
| **Flutter** | [Flutter](https://flutter.dev/) + [BLoC](https://bloclibrary.dev/) | iOS / Android 原生 App | 一套代码出双端，支持离线与系统能力 |

## 快速开始

本地体验**不需要同时启动四套前台，也不用开满所有分布式组件**。

### 环境要求

- Go 1.25+
- Docker & Docker Compose
- Node.js 20.19+ & pnpm（管理后台 Vite 构建需要）
- `buf`（仅在修改 `.proto` 文件时需要）

### 1. 启动基础依赖

```bash
cd backend

# Windows
.\scripts\docker\libs_only.ps1

# Linux / macOS
./scripts/docker/libs_only.sh
```

### 2. 启动后端服务

```bash
# 推荐使用 gow CLI（自动发现 app/*/service）
gow run core
gow run admin
# 可选：启动 C 端应用服务
gow run app
```

### 3. 启动管理后台 + 任意一套前台

```bash
# 管理后台 (http://localhost:15999)
cd frontend/admin
pnpm install && pnpm dev

# 前台按需选一套（以 React 为例：http://localhost:15001）
cd frontend/app/react
pnpm install && pnpm dev
```

全新环境启动后会自动播种默认管理员账号：`admin` / `admin`。

### 常用代码生成命令

```bash
cd backend

make api       # 生成 Protobuf / HTTP / gRPC Go 代码
make openapi   # 生成 OpenAPI 文档（内嵌供接口同步使用）
make ts        # 生成前端 TypeScript 客户端代码
make gen       # 一键生成 ent + api + openapi
make test      # 运行测试
```

> 更多工作流请参考 [后端文档](./backend/README.md) 与 [脚本指南](./backend/scripts/WORKFLOWS_AND_BEST_PRACTICES.md)。

## 完整功能清单

### 社交分发（10 平台）

| 功能 | 说明 |
|:---|:---|
| 社交账号 | Bluesky / Mastodon / DEV.to / Telegram / WordPress / **微信公众号** / Nostr / 微博 / LinkedIn / **博客园**（MetaWeblog，多数免审核），保存时在线验活、AES-GCM 加密落库、读取仅回脱敏标识 |
| 内容分发 | 支持按平台覆盖标题与文案、定时/立即发布；状态机全程追踪，失败一键重试 |
| 发布日历 | 日历 / 列表双视图，按月查看与快速排期 |
| 互动统计 | 点赞/回复/转发快照回拉，支持手动刷新与周期自动同步 |

### AI 助手与 Agent 编排

| 功能 | 说明 |
|:---|:---|
| AI Agent 编排 | 可视化画布编排五类节点（开始 / 知识检索 / LLM / 条件 / 结束），支持同步 trace + SSE 实时轨迹、运行台账与用量记账 |
| 知识库 RAG | 上传 `txt / md / docx / pdf` 自动切片向量化入 `pgvector`，对话自动检索注入 |
| 智能问数 | 自然语言 → 只读 SQL → 结构化结果，表白名单 + 租户谓词 fail-closed 防注入护栏 |
| 模型提供商 | 兼容 OpenAI 协议（云端 API / 本地 Ollama），Key 加密存储，用量统计 |
| 对话助手 | SSE 流式对话，挂载 CMS 只读工具（内容概览/帖子查询/评论统计） |
| 语义搜索 | 帖子标题/摘要向量化入全局搜索（`Ctrl+K`），支持增量/全量重建 |
| AI 内容生成 | 帖子标题/摘要/正文、页面标题、分类/标签描述、评论回复等表单一键生成 |
| 安全洞察 | 规则预筛 24h 审计异常 + LLM 总评（平台管理员专属） |
| 用量统计 | 对话/生成/embedding 全链路记账，按月汇总与服务端导出 |

### 内容、协同与增长

| 功能 | 说明 |
|:---|:---|
| 实时协同编辑 | 内嵌 `ygo` 引擎实现富文本多人同编实时合并与在线光标（按内容+语言隔离房间） |
| 协同编辑锁 | Redis 心跳软锁提示，防多人同时保存互相覆盖 |
| 内容版本化 | 保存自动快照，行级 diff 对比与一键恢复 |
| 草稿预览 | 短时效签名令牌，编辑页一键新标签预览 |
| 页面搭建 | 14 类区块式 Page Builder（富文本/图集/表单等），多端渲染 |
| 内容实验 | A/B 随机分流与受众定向（locale/设备/登录态/参数），带转化统计 |
| 审批工作流 | 提交审核 → 通过/驳回，自动站内信 + 邮件通知 |
| 内容建模 | 可视化自定义模型（文本/数字/富文本/图片/文件/关联字段） |
| 核心内容管理 | 文章、分类、标签、评论、多站点、原生多语言、301/302 重定向（导出 nginx map）、表单收集 |
| Headless & GraphQL | 完整 RESTful OpenAPI + 只读 GraphQL（`:6702`）+ HMAC 签名异步 Webhook |

### 安全、多租户与运维

| 功能 | 说明 |
|:---|:---|
| 多租户与 RBAC | 租户隔离与自动初始化，菜单 / 接口 / 数据三级权限闭环 |
| OpenAPI 凭证 | 租户级 AK/SK 机器凭证，交换短期 JWT，IP+AK 防爆破限流 |
| 租户配额 | 用户 / 存储 / API 调用 / AI Token 硬闸门 + 80% 水位告警 |
| 登录与口令策略 | IP/时间/设备/地区四维度黑白名单；口令复杂度、历史查重与过期拒登 |
| 备份恢复 | 24 张核心表一键异步备份到对象存储（前缀隔离），空库保留 ID 恢复 |
| 运维与审计 | 文件/OSS 管理、数据字典、接口自动同步、定时任务、在线会话、服务器/Redis 监控、登录与操作日志 |

## 底层架构：一套干净的 Go 微服务实战样板

如果你是冲着 Go 架构来的——**GoWind Content Hub** 也是一套可直接对照学习的 **go-kratos** 业务服务样板：

| 层级 | 技术 | 说明 |
|:---|:---|:---|
| 语言与框架 | [Go 1.25+](https://go.dev/) + [go-kratos](https://go-kratos.dev/) | HTTP / gRPC 双协议（`core` / `admin` / `app` 三服务） |
| 依赖注入 | 手写 `wiring.go` | 无 Wire/反射黑盒，`make register` 辅助新模块装配 |
| ORM 与数据库 | [Ent](https://entgo.io/) + [PostgreSQL](https://www.postgresql.org/)（`pgvector`）/ [MySQL](https://www.mysql.com/) | 类型安全数据层与向量检索 |
| 接口契约 | [Protobuf](https://protobuf.dev/) + [buf.build](https://buf.build/) | 单一真源自动生成 Go / OpenAPI / TypeScript 客户端 |
| 缓存与对象存储 | [Redis](https://redis.io/) + [SeaweedFS](https://github.com/seaweedfs/seaweedfs) | 缓存、协同锁、队列、S3 兼容对象存储 |
| 权限引擎 | [Casbin](https://casbin.org/) / [OPA](https://www.openpolicyagent.org/) | 策略驱动鉴权 |
| 按需扩展组件 | [OpenSearch](https://opensearch.org/) · [Etcd](https://etcd.io/) / [Consul](https://www.consul.io/) · [Jaeger](https://www.jaegertracing.io/) + [OpenTelemetry](https://opentelemetry.io/) | 集群化时按需开启 |

### 目录结构

```
go-wind-cms/
├── backend/
│   ├── api/                        # .proto 源文件与生成产物 (Go / TS / OpenAPI)
│   ├── app/
│   │   ├── admin/service/          # 管理后台服务 (REST :6600, SSE :6601, 协同 WS :6602)
│   │   ├── app/service/            # 前台应用服务 (REST :6700, SSE :6701, GraphQL :6702)
│   │   └── core/service/           # 核心业务服务与 Ent 数据层
│   ├── pkg/                        # 公共包 (鉴权/加密/OSS/中间件/viewer...)
│   └── scripts/                    # Docker 与部署脚本
├── frontend/
│   ├── admin/                      # React 19 + Ant Design 6 + ProComponents
│   └── app/                        # react (Next.js) / vue (Nuxt) / taro / flutter_app
└── docs/                           # 设计文档、演练手册与截图
```

## 参与贡献

非常欢迎**边界清晰、容易上手的 PR**，例如：

- 新增一个**社交分发平台适配器**
- 完善多语言翻译（`en` / `zh-CN` / `ja-JP`）与文档
- 提交 Bug 反馈、功能建议或前台 UI 优化

欢迎查看 [Issues](../../issues) 或直接发起 [Pull Request](../../pulls)。

## 联系我们

- 微信个人号：`yang_lin_bo`（备注：`go-wind-cms`）
- 掘金专栏：[go-wind-cms](https://juejin.cn/column/7541283508041826367)

## 开源许可

本项目基于 [MIT License](./LICENSE) 开源。

## 致谢

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

感谢 [JetBrains](https://jb.gg/OpenSource) 提供的免费 GoLand & WebStorm 开源许可。
