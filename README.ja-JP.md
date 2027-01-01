<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Content Hub" />

# GoWind Content Hub（風行）

**オープンソース・セルフホスト型の AI コンテンツハブ & マルチチャネル配信プラットフォーム。**<br/>
1 つの Go バックエンドで **Web サイト**、**WeChat ミニプログラム**、**Flutter アプリ** を駆動。**リアルタイム共同編集**、**pgvector RAG / AI Agent オーケストレーション**、**10 プラットフォーム SNS 自動配信** を標準搭載。

[![License](https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?style=flat-square&logo=vue.js&logoColor=white)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-19.x-61DAFB?style=flat-square&logo=react&logoColor=white)](https://react.dev/)
[![Flutter](https://img.shields.io/badge/Flutter-3.x-02569B?style=flat-square&logo=flutter&logoColor=white)](https://flutter.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.9-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go-kratos.dev/)
[![codecov](https://img.shields.io/codecov/c/github/tx7do/go-wind-cms?style=flat-square&logo=codecov)](https://codecov.io/gh/tx7do/go-wind-cms)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-cms?style=flat-square)](https://github.com/tx7do/go-wind-cms/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

[デモ](#デモ) · [選ばれる理由](#gowind-content-hub-が選ばれる理由) · [クイックスタート](#クイックスタート) · [機能一覧](#機能一覧) · [アーキテクチャ](#アーキテクチャgo-マイクロサービス設計)

[English](./README.md) | [中文](./README.zh-CN.md) | **日本語**

</div>

---

## GoWind Content Hub が選ばれる理由

多くの CMS は「記事管理」で終わります。**GoWind Content Hub** は MIT ライセンスの単一コードベースで、**AI 支援執筆 → リアルタイム共同編集 → マルチクライアント配信 → 10 プラットフォーム SNS 自動投稿** までを一気通貫でつなぎます。

- **1 回の執筆で 10 の SNS へ配信** — Bluesky、Mastodon、DEV.to、Telegram、WordPress、WeChat 公式アカウント、Nostr、Weibo、LinkedIn、cnblogs（MetaWeblog）に対応。プラットフォーム別の文面オーバーライド、カレンダー予約、状態マシン再試行、エンゲージメント取得を内蔵。
- **AI ワークスペース内蔵（クラウド / ローカル Ollama 対応）** — 8 種類ノードの **AI Agent オーケストレーション**キャンバス（開始 / 知識検索 / LLM / 条件 / HTTP / ループ / 人間承認 / 終了）＋ SSE リアルタイム軌跡、**pgvector RAG** ナレッジベース、ガードレール付き **AI SQL クエリ**、セマンティック検索（`Ctrl+K`）、ワンクリック記事生成。
- **リアルタイム共同編集** — 組み込み Go CRDT エンジン（`ygo`）による競合なしマージとカーソル共有、編集ソフトロック、自動スナップショット＆行差分、署名付き下書きプレビュー、A/B コンテンツ実験。
- **1 つの Go バックエンド、4 つのフロントエンド** — 同一コンテンツを **React (Next.js)**、**Vue (Nuxt.js)**、**Taro（WeChat ミニプログラム / H5）**、**Flutter（iOS / Android）** から利用可能。必要なものだけ選んでデプロイできます。
- **本番品質の Go 基盤** — `go-kratos` + `Ent` + `Protobuf` ベース。マルチテナント、RBAC、AK/SK マシン認証情報、テナントクォータ、ログイン/パスワードポリシー、30 テーブルのバックアップ・リストアを搭載。

## デモ

> 共通デモアカウント：`admin` / `admin`

| 種類 | URL | 技術スタック |
|:---|:---|:---|
| **管理画面** | [admin.cms.gowind.cloud](https://admin.cms.gowind.cloud) | React 19 + Ant Design 6 + ProComponents |
| **Vue Web** | [vue.cms.gowind.cloud](https://vue.cms.gowind.cloud) | Nuxt.js + shadcn-vue（SSR / SSG） |
| **React Web** | [react.cms.gowind.cloud](https://react.cms.gowind.cloud) | Next.js + shadcn/ui（静的エクスポート） |
| **Taro ミニプログラム / H5** | [taro.cms.gowind.cloud](https://taro.cms.gowind.cloud) | Taro + React + shadcn/ui |
| **Flutter アプリ（Web プレビュー）** | [flutter.cms.gowind.cloud](https://flutter.cms.gowind.cloud) | Flutter + BLoC |
| **API ドキュメント** | [管理画面 Swagger](https://api.admin.cms.gowind.cloud/docs/) · [フロント Swagger](https://api.cms.gowind.cloud/docs/) | Protobuf から自動生成 |

## スクリーンショット

### 管理画面ハイライト

| AI Agent オーケストレーション | SNS 配信カレンダー |
|:---:|:---:|
| <img src="./docs/images/admin_ai_agent_canvas.png" alt="AI Agent オーケストレーションキャンバス"/> | <img src="./docs/images/admin_social_calendar.png" alt="SNS 配信カレンダー"/> |

| 投稿エディタ（Markdown + AI 生成 + SNS 配信） | 分析ダッシュボード |
|:---:|:---:|
| <img src="./docs/images/admin_post_edit.png" alt="投稿エディタ"/> | <img src="./docs/images/admin_analysis.png" alt="分析ダッシュボード"/> |

### 1 つのバックエンド、4 つのフロントエンド

| React（Next.js） | Vue（Nuxt.js） |
|:---:|:---:|
| <img src="./docs/images/react_app_homepage.png" alt="React フロントエンドホーム"/> | <img src="./docs/images/vue_app_homepage.png" alt="Vue フロントエンドホーム"/> |
| <img src="./docs/images/react_app_post_detail.png" alt="React フロントエンド投稿詳細"/> | <img src="./docs/images/vue_app_post_detail.png" alt="Vue フロントエンド投稿詳細"/> |

| Taro（WeChat ミニプログラム / H5） | Flutter（iOS / Android） |
|:---:|:---:|
| <img src="./docs/images/taro_app_homepage.png" alt="ミニプログラムホーム" width="220"/> <img src="./docs/images/taro_app_post_detail.png" alt="ミニプログラム投稿詳細" width="220"/> | <img src="./docs/images/flutter_app_homepage.png" alt="Flutter ホーム" width="320"/> <img src="./docs/images/flutter_app_post_detail.png" alt="Flutter 投稿詳細" width="320"/> |

## フロントエンドを選ぶ（4 つ全部は不要）

バックエンドは **1 つだけ** です。公開されたコンテンツは 4 つのフロントエンドすべてが同じデータを参照するため、読者の接点に合うものだけデプロイしてください。

| フロントエンド | 技術スタック | 動作環境 | 備考 |
|:---|:---|:---|:---|
| **Vue** | [Nuxt.js](https://nuxt.com/) + [shadcn-vue](https://www.shadcn-vue.com/) | Web（PC / スマホ） | SSR / SSG 対応、SEO 重視のサイト向け |
| **React** | [Next.js](https://nextjs.org/) + [shadcn/ui](https://ui.shadcn.com/) | Web（PC / スマホ） | Vue 版と機能同等。静的エクスポート（`output: 'export'`）で Nginx 直配信が容易 |
| **Taro** | [Taro](https://docs.taro.zone/en/docs/) + React + [shadcn/ui](https://ui.shadcn.com/) | WeChat ミニプログラム / H5 | WeChat エコシステム（QR 流入・共有）向け |
| **Flutter** | [Flutter](https://flutter.dev/) + [BLoC](https://bloclibrary.dev/) | iOS / Android ネイティブ | 単一コードベースで両ストア配信、オフライン・プッシュ通知対応 |

## クイックスタート

ローカル試用に 4 つのフロントエンドすべてを起動する必要はありません。

### 前提条件

- Go 1.26+
- Docker & Docker Compose
- Node.js 20.19+ & pnpm（管理画面 Vite 開発サーバーで必須）
- `gow` CLI（推奨）：`go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest`
- `buf`（`.proto` 変更時のみ必要）

### 1. 依存サービスの起動

```bash
cd backend

# Windows
.\scripts\docker\libs_only.ps1

# Linux / macOS
./scripts/docker/libs_only.sh
```

### 2. バックエンドの起動

`backend/` で各サービスを**別々のターミナル**から起動します：

```bash
# ターミナル 1：コアビジネス＆データサービス
gow run core

# ターミナル 2：管理画面 BFF (REST :6600, SSE :6601, 共同編集 WS :6602)
gow run admin

# ターミナル 3（任意）：アプリ BFF (REST :6700, SSE :6701, GraphQL :6702)
gow run app
```

### 3. 管理画面とフロントエンド 1 つの起動

```bash
# 管理画面 (http://localhost:15999)
cd frontend/admin
pnpm install && pnpm dev

# 任意のフロントエンド 1 つ（例：React http://localhost:15001）
cd frontend/app/react
pnpm install && pnpm dev
```

新規環境ではデフォルト管理者 `admin` / `admin` が自動作成されます。

### よく使うコード生成コマンド

```bash
cd backend

make api       # Protobuf / HTTP / gRPC Go コード生成
make openapi   # OpenAPI 仕様生成（API 同期用にバイナリへ埋め込み）
make ts        # フロントエンド向け TypeScript クライアント生成
make gen       # ent + api + openapi
make test      # テスト実行
```

> 詳細：[バックエンドドキュメント](./backend/README.md) · [スクリプトガイド](./backend/scripts/WORKFLOWS_AND_BEST_PRACTICES.md)

## 機能一覧

### SNS 配信（10 プラットフォーム）

| 機能 | 説明 |
|:---|:---|
| ソーシャルアカウント | Bluesky、Mastodon、DEV.to、Telegram、WordPress、WeChat 公式アカウント、Nostr、Weibo、LinkedIn、cnblogs（MetaWeblog）— 保存時検証、AES-GCM 暗号化保存、読み取り時マスク |
| コンテンツ配信 | プラットフォーム別タイトル・本文上書き、予約/即時投稿、状態マシン追跡＆ワンクリック再試行 |
| 投稿カレンダー | カレンダー / リスト切替による月次スケジュール管理 |
| エンゲージメント統計 | いいね・返信・リポストのスナップショット取得、手動更新＆定期同期 |

### AI アシスタント & Agent オーケストレーション

| 機能 | 説明 |
|:---|:---|
| AI Agent オーケストレーション | 8 種類ノード（開始 / 知識検索 / LLM / 条件 / HTTP / ループ / 人間承認 / 終了）のビジュアルキャンバス、SSE リアルタイム軌跡、実行台帳＆トークン計測 |
| ナレッジベース RAG | `txt / md / docx / pdf` を自動チャンク＆`pgvector` へベクトル化し、チャット文脈へ注入 |
| AI クエリ（Text-to-SQL） | 自然言語 → 読み取り専用 SQL → 構造化結果（テーブルホワイトリスト＆テナント fail-closed） |
| モデルプロバイダー | OpenAI 互換（クラウド API / ローカル Ollama）、API キー暗号化、利用量記録 |
| チャットアシスタント | SSE ストリーミング対話、CMS 読み取り専用ツール連携 |
| セマンティック検索 | グローバル `Ctrl+K` のベクトル投稿検索（増分＆全量再構築） |
| AI コンテンツ生成 | 記事タイトル/要約/本文、ページタイトル、カテゴリ/タグ説明、コメント返信をワンクリック生成 |
| 安全インサイト | 24h 監査異常のルール検出＋LLM サマリー（プラットフォーム管理者向け） |
| 利用統計 | チャット/生成/embedding の全量計測、月次集計＆エクスポート |

### コンテンツ・共同編集・グロース

| 機能 | 説明 |
|:---|:---|
| リアルタイム共同編集 | 競合なしマージ＆カーソル共有（組み込み `ygo` エンジン、コンテンツ+言語ルーム） |
| 共同編集ロック | Redis ハートビートソフトロックによる同時上書き防止 |
| コンテンツバージョン | 保存時自動スナップショット、行差分比較＆ワンクリック復元 |
| 下書きプレビュー | 短命署名トークンによる新規タブ下書きプレビュー |
| ページビルダー | 14 種ブロック対応のセクションエディター（マルチフロントエンド描画） |
| コンテンツ実験 | A/B ランダム分割・ターゲット配信（locale/デバイス/ログイン/パラメータ）＆コンバージョン計測 |
| 承認ワークフロー | レビュー申請 → 承認/却下（受信箱＋メール通知＆API ロール制御） |
| コンテンツモデリング | カスタムモデル（テキスト/数値/リッチテキスト/画像/ファイル/リレーション） |
| コア CMS | 記事、カテゴリ、タグ、コメント、マルチサイト、ネイティブ i18n（全 5 フロントエンドで 14 言語＋RTL `ar-SA` 対応）、リダイレクト（nginx map 出力）、フォーム送信 |
| Headless & GraphQL API | RESTful OpenAPI + 読み取り専用 GraphQL（`:6702`）+ HMAC 署名非同期 Webhook |

### セキュリティ・マルチテナント・運用

| 機能 | 説明 |
|:---|:---|
| マルチテナント & RBAC | テナント分離と自動初期化、メニュー / API / データ 3 レベル権限 |
| AccessKey（AK/SK） | テナント単位のマシン認証情報、短期 JWT 交換、IP+AK レート制限 |
| テナントクォータ | ユーザー / ストレージ / API 呼び出し / AI トークンのハードゲート＆80% 警告 |
| ログイン & パスワードポリシー | IP/時間/デバイス/地域の 4 軸許可/拒否リスト、パスワード複雑度・履歴・有効期限チェック |
| バックアップ・リストア | 中核 30 テーブル（ID/権限/組織 24 + 監査ログ 6）を S3 互換ストレージへ非同期バックアップ（接頭辞分離）、空 DB ID 保持リストア |
| 運用 & 監査 | ファイル/OSS、辞書、API 自動同期、Cron、オンラインセッション、サーバー/Redis モニター、ログイン/操作ログ |

## アーキテクチャ：Go マイクロサービス設計

**GoWind Content Hub** は、実務向けの **go-kratos** リファレンス実装としても活用できます。

| レイヤー | 技術 | 役割 |
|:---|:---|:---|
| 言語 & フレームワーク | [Go 1.26+](https://go.dev/) + [go-kratos](https://go-kratos.dev/) | HTTP / gRPC デュアルサービス（`core`, `admin`, `app`） |
| DI | 手書き `wiring.go` | リフレクション/Wire 不要（`make register` で新規登録） |
| ORM & DB | [Ent](https://entgo.io/) + [PostgreSQL](https://www.postgresql.org/)（`pgvector`）/ [MySQL](https://www.mysql.com/) | 型安全スキーマ＆ベクトル検索 |
| API 契約 | [Protobuf](https://protobuf.dev/) + [buf.build](https://buf.build/) | Go / OpenAPI / TypeScript の単一真源 |
| ストレージ & キャッシュ | [Redis](https://redis.io/) + [SeaweedFS](https://github.com/seaweedfs/seaweedfs) | キャッシュ、ロック、キュー、S3 互換ストレージ |
| 認可 | [Casbin](https://casbin.org/) / [OPA](https://www.openpolicyagent.org/) | ポリシーベース認可 |
| オプション基盤 | [OpenSearch](https://opensearch.org/) · [Etcd](https://etcd.io/) / [Consul](https://www.consul.io/) · [Jaeger](https://www.jaegertracing.io/) + [OpenTelemetry](https://opentelemetry.io/) | スケールアウト時に有効化 |

```mermaid
flowchart LR
    subgraph Clients["クライアント"]
        A["管理画面<br/>React 19 + Ant Design 6"]
        C1["React (Next.js)"]
        C2["Vue (Nuxt.js)"]
        C3["Taro (ミニプログラム / H5)"]
        C4["Flutter (iOS / Android)"]
    end

    subgraph Services["Go バックエンド (go-kratos)"]
        ADM["admin-service<br/>REST :6600 · SSE :6601 · Collab :6602"]
        APP["app-service<br/>REST :6700 · SSE :6701 · GraphQL :6702"]
        CORE["core-service<br/>Ent + ビジネスロジック"]
    end

    subgraph Infra["インフラ"]
        PG[("PostgreSQL / pgvector")]
        RD[("Redis")]
        S3[("SeaweedFS (S3)")]
    end

    A --> ADM
    C1 & C2 & C3 & C4 --> APP
    ADM -->|"gRPC"| CORE
    APP -->|"gRPC"| CORE
    CORE --> PG & RD & S3
```

### プロジェクト構造

```
go-wind-cms/
├── backend/
│   ├── api/                        # .proto ソース＆生成 Go / TS / OpenAPI
│   ├── app/
│   │   ├── admin/service/          # 管理画面 BFF (REST :6600, SSE :6601, Collab WS :6602)
│   │   ├── app/service/            # アプリ BFF (REST :6700, SSE :6701, GraphQL :6702)
│   │   └── core/service/           # コアロジック＆Ent データ層
│   ├── pkg/                        # 共通認証・暗号化・OSS・ミドルウェア・viewer...
│   └── scripts/                    # Docker / デプロイスクリプト
├── frontend/
│   ├── admin/                      # React 19 + Ant Design 6 + ProComponents
│   └── app/                        # react (Next.js) / vue (Nuxt) / taro / flutter_app
└── docs/                           # 設計ドキュメント・訓練手順・スクリーンショット
```

## コントリビューション

以下のような**小さく完結した PR** を歓迎します：

- 新しい **SNS 配信プラットフォームアダプター** の追加
- 多言語翻訳（UI 14 言語 / ドキュメント `en`・`zh-CN`・`ja-JP`）やドキュメントの改善
- バグ報告、機能提案、フロントエンド UI 改善

[Issues](https://github.com/tx7do/go-wind-cms/issues) や [Pull Requests](https://github.com/tx7do/go-wind-cms/pulls) をご確認ください。コード生成手順と規約は [CONTRIBUTING.md](./CONTRIBUTING.md) にまとめています。

セキュリティ脆弱性の報告については [SECURITY.md](./SECURITY.md) をご覧ください。

## お問い合わせ

- Email: [yanglinbo@gmail.com](mailto:yanglinbo@gmail.com)
- GitHub Discussions: [tx7do/go-wind-cms Discussions](https://github.com/tx7do/go-wind-cms/discussions)
- WeChat 個人アカウント：`yang_lin_bo`（備考：`go-wind-cms`）
- 掘金コラム：[go-wind-cms](https://juejin.cn/column/7541283508041826367)

## ライセンス

[MIT License](./LICENSE) の下で公開されています。

## 謝辞

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

[JetBrains](https://jb.gg/OpenSource) から無料の GoLand & WebStorm オープンソースライセンスを提供していただき、感謝いたします。
