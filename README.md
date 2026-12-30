<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Content Hub" />

# GoWind Content Hub

**Open-source, self-hosted AI content hub & multi-channel publishing platform.**<br/>
One Go backend powering **Web**, **WeChat Mini Program**, and **Flutter App** — with built-in **real-time co-editing**, **pgvector RAG / AI Agent orchestration**, and **10-platform social distribution**.

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vue.js&logoColor=white)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-19.x-61DAFB?logo=react&logoColor=white)](https://react.dev/)
[![Flutter](https://img.shields.io/badge/Flutter-3.x-02569B?logo=flutter&logoColor=white)](https://flutter.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.9-00ADD8?logo=go&logoColor=white)](https://go-kratos.dev/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-cms?style=flat-square)](https://github.com/tx7do/go-wind-cms/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

[Live Demo](#live-demo) · [Why GoWind?](#why-gowind-content-hub) · [Quick Start](#quick-start) · [Features](#full-feature-list) · [Architecture](#under-the-hood-go-microservice-blueprint)

**English** | [中文](./README.zh-CN.md) | [日本語](./README.ja-JP.md)

</div>

---

## Why GoWind Content Hub?

Most content platforms stop at managing posts. **GoWind Content Hub** connects the entire workflow — **from AI-assisted drafting and collaborative editing to multi-client delivery and automated social distribution** — in one self-hosted, MIT-licensed codebase.

- **Write once, distribute to 10 social platforms** — Publish immediately or schedule via a visual calendar to Bluesky, Mastodon, DEV.to, Telegram, WordPress, WeChat Official Account, Nostr, Weibo, LinkedIn, and cnblogs (MetaWeblog). Per-platform copy overrides, full state-machine retries, and engagement snapshots included.
- **Built-in AI Workspace (cloud or local Ollama)** — Visual 5-node **AI Agent orchestration** canvas (`start / knowledge / LLM / condition / end`) with live SSE trace, **pgvector RAG** knowledge base, natural-language **AI SQL query** with guardrails, semantic search (`Ctrl+K`), and one-click content generation.
- **Real-time collaborative editing** — Live conflict-free merging and shared cursors via an embedded Go CRDT engine (`ygo`), plus soft edit locks, automatic version snapshots with line diff, draft preview tokens, and A/B content experiments.
- **One Go backend, four ready-to-use frontends** — Serve the same content to **React (Next.js)**, **Vue (Nuxt.js)**, **Taro (WeChat Mini Program / H5)**, and **Flutter (iOS / Android)** — pick just the one(s) you need.
- **Production-ready Go foundation** — Built on `go-kratos`, `Ent`, and `Protobuf` with multi-tenancy, RBAC, AK/SK machine credentials, tenant quotas, login policies, and 24-table backup & restore. A clean full-stack blueprint when you outgrow a toy starter.

## Live Demo

> Default demo credentials: `admin` / `admin`

| Surface | URL | Stack |
|:---|:---|:---|
| **Admin Console** | [admin.cms.gowind.cloud](https://admin.cms.gowind.cloud) | React 19 + Ant Design 6 + ProComponents |
| **Vue Web** | [vue.cms.gowind.cloud](https://vue.cms.gowind.cloud) | Nuxt.js + shadcn-vue (SSR / SSG) |
| **React Web** | [react.cms.gowind.cloud](https://react.cms.gowind.cloud) | Next.js + shadcn/ui (static export) |
| **Taro Mini Program / H5** | [taro.cms.gowind.cloud](https://taro.cms.gowind.cloud) | Taro + React + shadcn/ui |
| **Flutter App (Web preview)** | [flutter.cms.gowind.cloud](https://flutter.cms.gowind.cloud) | Flutter + BLoC |
| **Admin / App OpenAPI** | [Admin Swagger](https://api.admin.cms.gowind.cloud/docs/) · [App Swagger](https://api.cms.gowind.cloud/docs/) | Auto-generated from Protobuf |

## Visual Preview

### One Content Hub, Four Frontends

| React (Next.js) | Taro (WeChat Mini Program / H5) | Flutter (iOS / Android) |
|:---:|:---:|:---:|
| <img src="./docs/images/react_app_homepage.png" alt="React homepage" width="320"/> | <img src="./docs/images/taro_app_homepage.png" alt="Taro homepage" width="180"/> | <img src="./docs/images/flutter_app_homepage.png" alt="Flutter homepage" width="320"/> |
| <img src="./docs/images/react_app_post_detail.png" alt="React post detail" width="320"/> | <img src="./docs/images/taro_app_post_detail.png" alt="Taro post detail" width="180"/> | <img src="./docs/images/flutter_app_post_detail.png" alt="Flutter post detail" width="320"/> |

### Admin Workspace Highlights

<table>
    <tr>
        <td><img src="./docs/images/admin_post_edit.png" alt="Admin post editor"/></td>
        <td><img src="./docs/images/admin_analysis.png" alt="Admin analytics dashboard"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_post_list.png" alt="Admin post list"/></td>
        <td><img src="./docs/images/admin_media_asset_list.png" alt="Admin media assets"/></td>
    </tr>
</table>

<details>
<summary><b>More screenshots (CRUD management, login, mobile views)</b></summary>

#### Admin Management Views
<table>
    <tr>
        <td><img src="./docs/images/admin_login.png" alt="Admin login"/></td>
        <td><img src="./docs/images/admin_forgot_password.png" alt="Admin password recovery"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_category_list.png" alt="Admin category list"/></td>
        <td><img src="./docs/images/admin_category_edit.png" alt="Admin category edit"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_tag_list.png" alt="Admin tag list"/></td>
        <td><img src="./docs/images/admin_tag_edit.png" alt="Admin tag edit"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_comment_list.png" alt="Admin comment list"/></td>
        <td><img src="./docs/images/admin_site_list.png" alt="Admin site list"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_site_setting_list.png" alt="Admin site settings"/></td>
        <td><img src="./docs/images/admin_navigation_list.png" alt="Admin navigation list"/></td>
    </tr>
</table>

#### React / Taro / Flutter Secondary Views
<table>
    <tr>
        <td><img src="./docs/images/react_app_post_list.png" alt="React post list"/></td>
        <td><img src="./docs/images/react_app_about.png" alt="React about page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_category_list.png" alt="React category list"/></td>
        <td><img src="./docs/images/react_app_category_detail.png" alt="React category detail"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_tag_list.png" alt="React tag list"/></td>
        <td><img src="./docs/images/react_app_tag_detail.png" alt="React tag detail"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/react_app_login.png" alt="React login"/></td>
        <td><img src="./docs/images/react_app_register.png" alt="React register"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/taro_app_post_list.png" alt="Taro post list"/></td>
        <td><img src="./docs/images/taro_app_login.png" alt="Taro login"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/flutter_app_explore.png" alt="Flutter explore"/></td>
        <td><img src="./docs/images/flutter_app_profile.png" alt="Flutter profile"/></td>
    </tr>
</table>

</details>

## Pick Your Frontend (You Don't Need All Four)

There is **one backend**. Once content is published, all four frontends consume the same data — just deploy the one(s) that match where your audience is:

| Frontend | Stack | Target | Notes |
|:---|:---|:---|:---|
| **Vue** | [Nuxt.js](https://nuxt.com/) + [shadcn-vue](https://www.shadcn-vue.com/) | Web (desktop & mobile) | Supports SSR & SSG — great when SEO is a priority |
| **React** | [Next.js](https://nextjs.org/) + [shadcn/ui](https://ui.shadcn.com/) | Web (desktop & mobile) | Feature-equal to Vue; static export (`output: 'export'`) for simple Nginx hosting |
| **Taro** | [Taro](https://docs.taro.zone/en/docs/) + React + [shadcn/ui](https://ui.shadcn.com/) | WeChat Mini Program & H5 | Best for WeChat ecosystems (scan / share / official-account funnels) |
| **Flutter** | [Flutter](https://flutter.dev/) + [BLoC](https://bloclibrary.dev/) | iOS / Android native app | One codebase for both mobile stores, offline & push ready |

## Quick Start

You don't need to deploy all four frontends or every optional observability component just to try it locally.

### Prerequisites

- Go 1.25+
- Docker & Docker Compose
- Node.js 20.19+ & pnpm (required for the Admin Vite dev server)
- `buf` (only needed when modifying `.proto` files)

### 1. Start Local Dependencies

```bash
cd backend

# Windows
.\scripts\docker\libs_only.ps1

# Linux / macOS
./scripts/docker/libs_only.sh
```

### 2. Run the Backend

```bash
# Recommended: gow CLI (auto-discovers app/*/service)
gow run core
gow run admin
# Optional C-end API service
gow run app
```

### 3. Run the Admin Console & One Frontend

```bash
# Admin console (http://localhost:15999)
cd frontend/admin
pnpm install && pnpm dev

# Pick one app frontend (e.g. React: http://localhost:15001)
cd frontend/app/react
pnpm install && pnpm dev
```

Default seeded account on a fresh environment: `admin` / `admin`.

### Common Backend Codegen Commands

```bash
cd backend

make api       # Generate Protobuf / HTTP / gRPC Go code
make openapi   # Generate OpenAPI spec (embedded for API Sync)
make ts        # Generate TypeScript clients for frontends
make gen       # ent + api + openapi
make test      # Run tests
```

> Full setup details: [Backend Docs](./backend/README.md) · [Scripts & Workflows](./backend/scripts/WORKFLOWS_AND_BEST_PRACTICES.md)

## Full Feature List

### Social Distribution (10 Platforms)

| Feature | Description |
|:---|:---|
| Social Accounts | Bluesky, Mastodon, DEV.to, Telegram, WordPress, WeChat Official Account, Nostr, Weibo, LinkedIn, and cnblogs (MetaWeblog) — verified on save, AES-GCM encrypted at rest, masked on read |
| Content Distribution | Per-platform title/copy overrides, scheduled or instant publishing, full state-machine tracking & one-click retry |
| Publishing Calendar | Calendar/list dual view for monthly scheduling |
| Engagement Stats | Likes/replies/reposts snapshots with manual refresh & periodic sync |

### AI Assistant & Agent Orchestration

| Feature | Description |
|:---|:---|
| AI Agent Orchestration | Visual canvas with 5 node types (`start / knowledge / LLM / condition / end`), live SSE node trace, run ledger & token metering |
| Knowledge Base RAG | Upload `txt / md / docx / pdf` → auto-chunk & vectorize into `pgvector`, retrieved directly into chat context |
| AI Query (Text-to-SQL) | Natural language → read-only SQL → structured results with table whitelist & fail-closed tenant predicates |
| Model Providers | OpenAI-compatible endpoints (cloud APIs or local Ollama), encrypted API keys, usage metering |
| Chat Assistant | SSE streaming chat with CMS read-only tools (content overview, post lookup, comment stats) |
| Semantic Search | Vectorized post search in global `Ctrl+K`, incremental & full rebuild |
| AI Content Generation | One-click drafts for titles, summaries, bodies, page titles, category/tag descriptions, and comment replies |
| Safety Insights | Rule-based 24h audit anomaly scan with LLM summary (platform admins) |
| Usage Stats | Full metering across chat/generation/embedding with monthly rollups & export |

### Content, Collaboration & Growth

| Feature | Description |
|:---|:---|
| Realtime Co-editing | Live conflict-free merging and shared cursors (embedded `ygo` engine, per-content + language rooms) |
| Collaborative Edit Locks | Redis heartbeat soft lock banner to prevent blind concurrent overwrites |
| Content Versioning | Automatic snapshots on save, line-level diff against current draft, one-click restore |
| Draft Preview | Short-lived signed tokens for one-click new-tab draft previews |
| Page Builder | Section-based editor with 14 block types (rich text, gallery, form, etc.) rendered across frontends |
| Content Experiments | A/B random splits and audience targeting (locale/device/login/params) with conversion tracking |
| Review Workflow | Submit → approve/reject with author notifications (inbox + email) & role-gated API permissions |
| Content Modeling | Visual custom models (text, number, rich text, image, file, relations) |
| Core CMS | Posts, categories, tags, comments, multi-site, native i18n, redirects (nginx map export), form submissions |
| Headless & GraphQL API | RESTful OpenAPI + read-only GraphQL endpoint (`:6702`) + HMAC-signed async Webhooks |

### Security, Multi-tenancy & Operations

| Feature | Description |
|:---|:---|
| Multi-tenancy & RBAC | Tenant isolation with auto-seeded roles/admins, menu/API/data three-level permissions |
| AccessKey (AK/SK) | Tenant-level machine credentials, short-lived JWT token exchange, IP+AK rate limiting |
| Tenant Quotas | Hard gates & 80% watermark alerts for users, storage, API calls, and AI tokens |
| Login & Password Policy | Four-dimension IP/time/device/region allow/deny lists; password complexity, history & expiry checks |
| Backup & Restore | Async backup of 24 core tables to S3-compatible storage (prefix-isolated) with ID-preserving empty-DB restore |
| Operations & Audit | File/OSS manager, dictionaries, API auto-sync, cron scheduler, online sessions, server & Redis monitors, login/operation logs |

## Under the Hood: Go Microservice Blueprint

If you're here for the architecture — **GoWind Content Hub** also serves as a clean, practical reference implementation for **go-kratos** business services:

| Layer | Technology | Role |
|:---|:---|:---|
| Language & Framework | [Go 1.25+](https://go.dev/) + [go-kratos](https://go-kratos.dev/) | Dual HTTP / gRPC services (`core`, `admin`, `app`) |
| DI | Hand-written `wiring.go` | Zero reflection/Wire magic (`make register` scaffolds new modules) |
| ORM & Database | [Ent](https://entgo.io/) + [PostgreSQL](https://www.postgresql.org/) (`pgvector`) / [MySQL](https://www.mysql.com/) | Type-safe schema & vector search |
| API Contract | [Protobuf](https://protobuf.dev/) + [buf.build](https://buf.build/) | Single source of truth for Go, OpenAPI & TypeScript clients |
| Storage & Cache | [Redis](https://redis.io/) + [SeaweedFS](https://github.com/seaweedfs/seaweedfs) | Caching, locks, queues, S3-compatible object storage |
| AuthZ | [Casbin](https://casbin.org/) / [OPA](https://www.openpolicyagent.org/) | Policy-driven authorization |
| Optional Enterprise Infra | [OpenSearch](https://opensearch.org/) · [Etcd](https://etcd.io/) / [Consul](https://www.consul.io/) · [Jaeger](https://www.jaegertracing.io/) + [OpenTelemetry](https://opentelemetry.io/) | Enable when scaling out |

### Project Structure

```
go-wind-cms/
├── backend/
│   ├── api/                        # .proto sources & generated Go / TS / OpenAPI
│   ├── app/
│   │   ├── admin/service/          # Admin BFF (REST :6600, SSE :6601, Collab WS :6602)
│   │   ├── app/service/            # App BFF (REST :6700, SSE :6701, GraphQL :6702)
│   │   └── core/service/           # Core business logic & Ent data layer
│   ├── pkg/                        # Shared auth, crypto, OSS, middleware, viewer...
│   └── scripts/                    # Docker / deployment scripts
├── frontend/
│   ├── admin/                      # React 19 + Ant Design 6 + ProComponents
│   └── app/                        # react (Next.js) / vue (Nuxt) / taro / flutter_app
└── docs/                           # Design docs, drills & screenshots
```

## Contributing

Contributions are welcome — especially **small, self-contained PRs** like:

- Adding a new **social distribution platform adapter**
- Improving translations (`en` / `zh-CN` / `ja-JP`) & docs
- Submitting bug reports, feature requests, or frontend polish

Check open [Issues](../../issues) or open a [Pull Request](../../pulls).

## Contact

- WeChat: `yang_lin_bo` (Note: `go-wind-cms`)
- Juejin Column: [go-wind-cms](https://juejin.cn/column/7541283508041826367)

## License

Licensed under the [MIT License](./LICENSE).

## Acknowledgements

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

Thanks to [JetBrains](https://jb.gg/OpenSource) for providing free GoLand & WebStorm open source licenses.
