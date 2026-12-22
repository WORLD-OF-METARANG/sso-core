<!-- METARANG-7LANG-HEADER-START -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ja-JP" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**公式言語 (7/7):** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **アーキテクチャ上の役割 (`backend-distributed` · `REPO-020`):** Go (`1.26.12`) で実装された憲法級タイムトンネル・シングルサインオン (`Time-Tunnel SSO`) およびアイデンティティプロバイダ中核 (`accounts.irpsc.com`)。40 リポジトリ構成の **Metarang オープンソースメタバース** エコシステム全体において、市民認証、`RS256 JWT` 発行、OAuth 認可コード／PKCE フロー、Ethereum Web3 ウォレット連携 (`personal_sign`・`BIP-62 Low-S`)、MySQL 8.4 権威セッション管理、および Laravel Passport 移行互換性を統括します。
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `sso-core`（Time-Tunnel SSO・アイデンティティプロバイダ中核）

40 リポジトリ構成の **Metarang オープンソースメタバース**（`GNU AGPL-3.0-only`）における憲法級 Go アイデンティティプロバイダ兼シングルサインオン（`SSO`）バックエンドです。完全分離型バックエンド（`net/http` + MySQL 8.4 + オプションの Redis 7 + SQLite テストエンジン）として `accounts.irpsc.com` を提供し、同時接続市民 `100M+` のハイパースケール目標に向けて下流ポータル、API、メタバースランタイムを認証します。

> **セキュリティ開示および公開リポジトリに関する注意:** 認証情報、本番設定ファイル、RSA 秘密鍵、データベースダンプを Issue・Pull Request・公開ブランチに決してコミットしないでください。脆弱性の疑いがある場合は [`SECURITY.md`](../../SECURITY.md) に従い非公開で報告してください。

---

## 1. アーキテクチャ上の役割と 4 次元ガバナンス分類（4D Taxonomy）

`WORLD-OF-METARANG/sso-core`（`REPO-020`、レガシー Go モジュール `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`）は、**Metarang オープンソースメタバース** の **Tier-0 憲法級アイデンティティ権威（`Tier-0-Constitutional`）** です。市民資格情報、ブラウザセッション Cookie（`paradise_session`）、署名付きメール検証、Web3 ウォレット認証（`secp256k1` `personal_sign`）、OAuth 認可コード、`FOR UPDATE` によるリプレイ検知・系統失効付きリフレッシュトークンローテーション、`RS256` アクセストークン、プロフィール／KYC メディア処理、および制御された Laravel Passport 移行を所管します。以下の全指標はベースラインコミット `cf378af1fedb8160ec6d28642aad169631602e00`（`AUDIT-v2026.12.19-R3`）から直接検証されています。

| ガバナンス次元 | 検証済み実測値（Ground-Truth） | 公式参照元 |
| :--- | :--- | :--- |
| **リポジトリ ID と Go モジュール** | `REPO-020` · `WORLD-OF-METARANG/sso-core`（`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`、`go1.26.12`） | `go.mod`、`audit-engine/catalog/index-40-repos.json` |
| **次元 1 — 専門領域（Science Branch）** | `backend-distributed`（分散バックエンド・アイデンティティ設計） | `audit-engine/catalog/index-40-repos.json` |
| **次元 2 — 実行プレーン（Execution Plane）** | `Backend-Go-Laravel`（`go-http-oauth21-sso-core`） | `audit-engine/catalog/index-40-repos.json` |
| **次元 3 — 重要度ティア（Criticality Tier）** | `Tier-0-Constitutional`（市民アイデンティティ根幹権威） | `audit-engine/catalog/index-40-repos.json` |
| **次元 4 — 監査バージョンと成熟度** | `AUDIT-v2026.12.19-R3` · 監査準備度 **`83%`** | `audit-engine` フォレンジック保管庫 |
| **ベースライン SHA (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **コードベース規模** | 管理ファイル **`218`** 件（`.pyc` バイナリ `0` 件）・非テストモジュール **`125`** 件にわたり非テストコード **`21,521`** 行（総コード **`27,231`** 行） | `origin/main` の直接 AST / git スキャン |
| **公開エクスポートシンボル** | インデックス済み AST／ワークフローシンボル **`311`** 件 | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **自動テストスイート** | Go テストファイル **`51`** 件（トップレベル `Test*` 関数 `126` 件、`t.Run` サブテスト `10` 件、テストコード `5,710` 行）；Go `1.26` ツールチェーン必須；`cmd/*` バイナリ 7 件中 5 件および `internal/infrastructure/cache` 10 件中 9 件が未テスト | テストスイート直接フォレンジック監査 |
| **ライセンスとコード所有権** | `AGPL-3.0-only` · グローバル CODEOWNER `@hosseinqadiri` | `LICENSE`、`.github/CODEOWNERS` |
| **アトミックロック連携ピア (`Atomic-Lock Peers`)** | `sso-web`、`shared-sdk`、`shared-contracts`、`core-microservices`、`ci-actions` | クロスリポジトリ依存メッシュ |
| **主要ドメインと Bale 作業グループ** | `accounts.irpsc.com`、`world.metarang.com` · Bale グループ `repo:sso-core`（`team_chat_id: 5893559597`） | `github-bale-router/kv-seed.json` |

---

## 2. クロスリポジトリ構成と実行トポロジー

`sso-core` は Next.js 16 製のペルシア語 RTL フロントエンド（`WORLD-OF-METARANG/sso-web`）と厳格に分離されており、ビルド・テスト・デプロイのいずれにも Node.js を必要としません。`sso-web` は同一オリジンプロキシ経路（`/api/*`、`/oauth/*`、`/web3/*`、`/sanctum/csrf-cookie`、`/storage/*`、`/email/verify/*`）を通じてブラウザ認証トラフィックを中継し、下流サービス（`core-microservices`、`shop-3d-api`、`faqhub-api`、`world-3d-server`）および `shared-sdk` は OAuth と `RS256 JWT` によるアイデンティティ検証に依存します。Redis 7 キャッシュ有効時でも、資格情報・セッション・失効状態の最終権威データストアは常に MySQL 8.4 です。

### 2.1 クロスリポジトリ・トポロジーおよび影響範囲フローチャート

```mermaid
flowchart LR
    subgraph Clients["SSO クライアントおよび下流コンシューマ"]
        SSOWEB["sso-web (Next.js 16)\n同一オリジンプロキシ"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\n5秒メール送信キュー + 深夜クリーンアップ"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\n単一静的 RSA 鍵 (JWKS 計画中)"]
    end

    subgraph Data["永続化層および外部認証"]
        MYSQL["MySQL 8.4\n権威ユーザ · OAuth · セッション · RateLimits"]
        REDIS["Redis 7 (任意)\nユーザ・プロフィール読取キャッシュ"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / ローカルファイルメール"]
    end

    SSOWEB -->|"Cookie + CSRF + OAuth"| API
    SDK -. "スコープ不整合 (openid/citizen:read)" .-> API
    APPS -->|"RS256 Bearer および OAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### 2.2 Time-Tunnel SSO 認証および OAuth 認可シーケンス図

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as 市民ブラウザ / Web3 ウォレット
    participant Web as sso-web (Next.js プロキシ)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login または Web3 personal_sign (/api/web3/verify)
    Web->>API: Cookie および Origin/CSRF ヘッダを転送
    API->>DB: bcrypt / secp256k1 BIP-62 Low-S 検証後にセッション発行
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: redirect_uri 完全一致検証・SHA-256 認可コード保存 (TTL 5分)
    API-->>Citizen: 302 リダイレクト (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, クライアント認証)
    API->>DB: SELECT ... FOR UPDATE (リプレイ検知時は認可系統全体を失効)
    API->>Cache: ユーザキャッシュの無効化／更新
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## 3. コードベース構造・主要モジュール・エクスポートシンボル一覧

本リポジトリは Go の層状クリーンアーキテクチャ（`cmd/` -> `internal/transport/httpapi/` -> `internal/application/` -> `internal/domain/` -> `internal/infrastructure/`）を採用し、**`125`** 個の非テストモジュールと **`311`** 個のエクスポートシンボル、100% パラメータ化 SQL クエリ（`?`）、および許可リスト検証済み動的識別子（`QuoteIdentifier`）を備えています。

### 3.1 実行可能バイナリ（`cmd/*`）

| バイナリパス | LOC | 運用上の責務 |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | メイン HTTP API サーバ（`:8080`）。MySQL、任意の Redis、RSA JWT 署名器、Web3 検証器、メールキュー、組込 Swagger UI 5.34.0、およびグレースフルシャットダウン（Compose で `45s`）を配線。 |
| **`cmd/worker/main.go`** | `133` | 5 秒間隔で MySQL `mail_outbox` をポーリングしリトライ付き SMTP 送信を行う永続ワーカー兼、深夜の期限切れトークン／セッション定期クリーンアップ。 |
| **`cmd/migrate/main.go`** | `~60` | `mysql.Migrate` を呼び出してバージョン管理された MySQL スキーマ（`utf8mb4_general_ci`）を初期化・アップグレード。 |
| **`cmd/manage/main.go`** | `~140` | OAuth クライアント作成（`client:create --name --redirect-uri [--public]`）および制御された期限切れレコード削除（`cleanup [--apply]`）を行う管理 CLI。 |
| **`cmd/import/main.go`** | `~110` | Laravel Passport スナップショット、ローカルメディア、ファイルセッションの制御インポーター（`--apply`、`--media-root`、`--sessions-root`、`--session-lifetime`、`--source-timezone`）。既定は dry-run。 |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | ローカル開発用ダミーデータ生成器（`METARANG_LOCAL_FIXTURES`）。staging／production 環境では厳格に拒否されます。 |
| **`cmd/testdb/main.go`** | `~45` | `^paradise_e2e_[0-9]+_[0-9]+$` に厳格制限された Playwright E2E 専用一時データベース管理ツール（`--drop` 対応）。 |

### 3.2 主要内部パッケージおよびエクスポートシンボル

| モジュールパス | LOC | 主なエクスポートシンボル | アーキテクチャ責務とセキュリティ制御 |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`、`New` | HTTP ルータ、`TRUSTED_PROXY_CIDRS` の CIDR ウォークによるクライアント IP 解決、CORS/Origin 検証、セッションミドルウェア、`/healthz`、`/readyz`、レート制限フック。 |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`、`WriteHeader`、`Write` | Laravel 互換の Web フォームおよび Sanctum ブラウザ契約ハンドラ（`/login`、`/register`、`/password/*`、`/sanctum/csrf-cookie`）。 |
| **`internal/transport/httpapi/oauth.go`** および **`oauth_consent.go`** | `499` | *（HTTP ハンドラ）* | `/oauth/authorize`、`/api/oauth/authorize`、`/oauth/token`、`/oauth/revoke`、同意検証、Laravel Passport 互換トークン応答整形。 |
| **`internal/transport/httpapi/profile.go`**、**`contracts.go`**、**`web3.go`** | `565` | *（HTTP ハンドラ）* | 市民アカウント（`/api/account`）、KYC プロフィール・個人情報、アバター／書類アップロード、メール検証、Web3 ノンス／署名検証エンドポイント。 |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | 組込の読取専用 Swagger UI `5.34.0`（`/` および `/swagger/`）と OpenAPI 3.0.3 仕様（`/openapi.json`）を配信。 |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`、`SkipsAuthorization`、`SupportsGrant`、`Authorization`、`OAuthCode`、`OAuthTokens`、`TokenPair`、`GrantIdentity`、`AccessSigner`、`OAuthRepository`、`OAuth`、`OAuthError` | OAuth 認可コード発行（5 分間 SHA-256 TTL）、PKCE 検証、同意ポリシー評価、リフレッシュトークンローテーションおよび失効ロジック。 |
| **`internal/application/auth.go`** | `292` | `Auth`、`Digest`、`Register`、`Login`、`LoginRemember`、`AuthenticatePassword`、`StartSession`、`StartSessionFor`、`Authenticate`、`Logout`、`SendVerification`、`ForgotPassword` | 登録、パスワードログイン、remember-me、セッションライフサイクル、メール確認、パスワードリセット。 |
| **`internal/application/web3.go`** | `346` | `Web3`、`VerifyOutcome`、`LoginNonce`、`LaravelLoginNonce`、`LinkNonce`、`LaravelLinkNonce`、`Link`、`Verify` | 単一使用チャレンジノンス、Ethereum ウォレットログイン／紐付け、Metarang ウォレット登録照会（`POST /api/wallets/registered`）。 |
| **`internal/application/ports.go`**、**`profile.go`**、**`legacy_sessions.go`** | `301` | `Accounts`、`Sessions`、`Actions`、`Passwords`、`Mailer`、`PasswordSafety`、`Wallets`、`Challenges`、`Profiles`、`Profile`、`Update`、`Get`、`UpdateAvatar`、`LegacyCookieDecoder`、`RestoreLegacyCookie` | クリーンアーキテクチャのポート定義、プロフィール調停、旧 Laravel Cookie／remember-token セッション復元。 |
| **`internal/domain/account.go`**、**`profile.go`**、**`media.go`** | `315` | `Validation`、`User`、`ValidateIdentity`、`ValidatePassword`、`PersonalInfo`、`ValidNationalCode`、`Media`、`PublicProfile`、`ValidateImage`、`ValidateDocument` | 純粋ドメイン検証ルール（イラン国民番号チェックサム、パスワードポリシー、画像／文書の MIME・サイズ検証）。 |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`、`LoadJWT`、`SignAccess`、`VerifyAccess`、`MarshalJSON`、`UnmarshalJSON` | `alg:none` および `HS256` 鍵混同攻撃に耐性のある厳格な `RS256 JWT` 署名・検証。 |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | `btcec/v2`（`secp256k1`）による Ethereum `personal_sign`（`EIP-191`）署名復元と厳格な **BIP-62 Low-S** 展性拒否。 |
| **`internal/infrastructure/security/laravel_cookie.go`** および **`php_session.go`** | `276` | `DecodeCookie`、`ParseLaravelFileSession`、`LaravelPasswordMAC`、`SessionGuardHash`、`ParsePHPSession` | 移行時に利用する Laravel AES-256-CBC Cookie 復号および PHP シリアライズファイルセッション解析。 |
| **`internal/infrastructure/mysql/*`**（`store.go`、`migrate.go`、`oauth.go`、`web3.go`、`operations.go`、`login_limits.go`、`import*.go`） | `2,540` | `Store`、`DSN`、`Open`、`Migrate`、`ExchangeOAuthCode`、`RotateOAuthRefresh`、`UserByWallet`、`EnqueueMail`、`CheckRate`、`ReserveLoginAttempt`、`ImportLaravelWithOptions` | `SELECT ... FOR UPDATE` リプレイ保護、レート制限バケット、永続メール送信箱、Laravel インポーターを備えた権威 MySQL 8.4 永続層。 |
| **`internal/infrastructure/cache/*`**、**`sqlite/*`**、**`mail/smtp.go`** | `983` | `cache.Store`、`users.{ByID,ByEmail,SessionUser}`、`sqlite.{Store,Open,SavePersonalInfo}`、`mail.SMTP.{Send,SendMultipart}` | 任意 Redis 7 読取キャッシュ、純 Go SQLite（`modernc.org/sqlite`）テストストア、SMTP／ファイルメール送信アダプタ。 |

**主要 Go 依存パッケージ（`go.mod`）：** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`、`github.com/go-sql-driver/mysql v1.10.1`、`github.com/joho/godotenv v1.5.1`、`github.com/redis/go-redis/v9 v9.23.0`、`golang.org/x/crypto v0.59.0`、`modernc.org/sqlite v1.62.0`、テスト依存 `github.com/alicebob/miniredis/v2 v2.40.0`。

---

## 4. 契約・OAuth 2.1・JWKS・`shared-sdk`・`auth_bridge.proto` 検証マトリクス

`WORLD-OF-METARANG/sso-web`、`WORLD-OF-METARANG/shared-sdk`、`WORLD-OF-METARANG/shared-contracts`、`WORLD-OF-METARANG/core-microservices` に対するクロスリポジトリ・フォレンジック検証（`AUDIT-v2026.12.19-R3`）の正確な実測結果と進行中の是正タスクを以下に透明公開します：

| 契約／検証対象 | `origin/main` (`cf378af1fedb`) の実測状態 | 追跡 `Task-UID` |
| :--- | :--- | :---: |
| **`sso-web` プロキシおよび JSON 整合性** | `sso-web/src/proxy.ts`（`/api/*`、`/oauth/*`、`/web3/*`、`/sanctum/csrf-cookie`、`/storage/*`、`/email/verify/*`）および `User`/`PersonalInfo` JSON 契約と密接に一致。未登録ハンドラ `publicUser`（`httpapi/server.go:294`）はデッドコード。 | **整合済み**（`DEBT-SSO-01`） |
| **`shared-sdk` (`./sso`) 契約整合性** | **破壊的ドリフト：** `shared-sdk/src/sso/timeTunnelClient.ts` は `/oauth/authorize` で `['openid','profile','citizen:read']` を要求しますが、`application/oauth.go:171` は `/oauth/authorize` で空以外の全スコープを拒否し全体で `openid`/`citizen:read` を拒否します。また `passportTokens()`（`httpapi/oauth.go:333`）は `timeTunnelClient.ts:143-152` が期待する `scope`、`citizen_id`、`sub` を返却しません。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **実装率 `0%`：** `shared-contracts/proto/canonical/v1/auth_bridge.proto` に合致する gRPC リスナ、protobuf スタブ、`VerifyAccessToken` / `IntrospectCitizenSession` RPC が未実装です。 | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **OpenAPI 3.0.3 / 3.1 契約整合性** | `internal/transport/httpapi/openapi_operations.json`（54 操作、OpenAPI 3.0.3）は `shared-contracts/openapi/sso-core/openapi_operations.json` とバイト一致しますが、登録済み `7` ルート（`/logout`、`/email/verification-notification`、`/oauth/device*` 5 件）が欠落し、`L708` でパスワードグラント無効と誤記しており、`POST /api/oauth/authorize` 本文も乖離しています。 | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **OAuth 2.1・PKCE 準拠状態** | **非準拠（`SEC-SSO-03`）：** ダウングレード可能な PKCE `plain` を許容（`application/oauth.go:160,203-205`）、機密クライアントで PKCE を任意化（`L161`）、非推奨の ROPC `grant_type=password` を有効のまま残存（`httpapi/oauth.go:246,264-314`）、`POST /api/oauth/authorize` でセッション紐付け `auth_token` 同意検証を回避可能。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **RS256 JWT・JWKS・鍵ローテーション** | **部分的（`SEC-SSO-04`）：** 厳格な `RS256` `alg`/`typ` 検証を実施（`jwt.go:115`）していますが、`kid`、`iss`、`citizen_id` クレームが欠落し、単一の静的 RSA 鍵のみ読み込み（無停止鍵リング非対応）、`/.well-known/jwks.json` および `/.well-known/openid-configuration` 未提供、`OAuth.Revoke()` が期限切れ JWT で失敗し親認可・リフレッシュ系統を失効しません。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **SQL インジェクション耐性とパラメータ化** | **`100%` パラメータ化：** 全 `mysql/*`・`sqlite/*` クエリで `?` バインドを使用、動的識別子は `QuoteIdentifier`（`^[A-Za-z0-9_]+$`）を通過。MySQL DSN に TLS 切替がなく `MaxOpenConns(10)` が固定値です。 | `MR-SSO-04` / `MR-SSO-05` |
| **コミット済み SQL ダンプ (`SEC-SSO-01`)** | **重大（CRITICAL）：** 3 件の MySQL `--all-databases` フルダンプ（約 `15.3 MB`：`mysql_backup_2026-11-06_10-21-27.sql`、`ssogo-backup.sql`、`ssogo-backup.sql.gz`）が公開 `origin/main` に追跡されており、`8,207` 件の bcrypt ハッシュ、`8,202` 件のメール、KYC `personal_infos`、`oauth_clients` 秘密鍵、有効トークンが露出。直ちに git 履歴完全消去と全資格情報ローテーションが必要です。 | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### 4.1 進行中のフォレンジック・セキュリティ／ハイパースケール是正台帳

| 監査 ID | 深刻度 | 該当箇所 | 是正目標の要約 | 計画 `Task-UID` |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`、`ssogo-backup.sql`、`ssogo-backup.sql.gz` | 3 件の SQL ダンプを `main` および git 履歴から完全抹消し、露出した全 DB・OAuth・セッション・`APP_KEY`・RSA 秘密情報をローテーション。 | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`、`contracts.go:187-199`、`web_contracts.go:357-365` | 全 `isLegacyWeb` ルートに IP／アカウント単位レート制限を適用し、`POST /password/email` の `422` メール列挙オラクルを排除。 | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`、`httpapi/oauth.go:152-182,246,264-314` | PKCE `plain` 拒否、全クライアントへの `S256` 強制、`grant_type=password` 無効化、`POST /api/oauth/authorize` の `auth_token` 拘束を実施。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`、`httpapi/server.go:55-110`、`application/oauth.go:359-369` | `kid`/`iss`/`citizen_id`、複数鍵ローテーションリング、`/.well-known/jwks.json`、`/.well-known/openid-configuration`、期限切れ JWT の親認可失効を追加。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` + Go ソース内 19 件の旧コメント | `ai-spec-gate.needs` へ `security-gate` を追加、ワークフロー権限を最小権限化し、19 件のインライン静的解析抑制コメントを除去。 | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`、`profile.go:191-195`、`cache/cache.go:37,161`、`cmd/worker` | `POST /api/web3/verify` でメール確認済みを必須化、アバター送信を `http.MaxBytesReader` + `RemoveAll()` で制限、Redis から `password_hash` を除去、Cookie で `s.secure` を尊重、`cmd/worker` で SMTP TLS を強制。 | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`、`httpapi/server.go`、`mysql/{store,cleanup}.go` | レート制限とスライディングセッションのホットパスを Redis へ移行し、認証済み GET あたり 7〜9 回の MySQL クエリ（`FOR UPDATE` 書込 2〜3 回）と 3 重セッション照会を解消、`MaxOpenConns` を設定可能化し古い `rate_limits`/`mail_outbox` を定期削除。 | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`、`cache/*`、`go.mod`、`cmd/api/main.go:123` | `cmd/*`、`cache/*`、`shared-sdk`、OpenAPI 3.1 の単体／契約テストを追加、固定 `'fa'` を廃し `APP_LOCALE` を反映、未使用 `publicUser` ハンドラを削除。 | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### 4.2 API・CLI 利用スニペット

```bash
# 1. プロセス生存確認、依存準備状態 (MySQL/Redis)、およびライブ OpenAPI 3.0.3 仕様取得
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# 2. cmd/manage によるパブリック PKCE OAuth クライアント作成
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# 3. PKCE S256 検証子を用いた認可コードのトークン交換
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# 4. 認証済み市民アカウント照会およびトークン失効
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## 5. 正確なインストール・マイグレーション・ビルド・テスト手順

**前提要件:** Go **`1.26.12`**（`go.mod` に厳密準拠）、MySQL **`8.0.13+`** または **`8.4`**（専用データベース）、任意の Redis **`7`**、および `MAIL_MAILER=smtp` 時の SMTP リレー。

```bash
# 1. ローカル環境変数を設定（本番資格情報は絶対に使用しないこと）
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# 2. MySQL スキーマ初期化／アップグレード（utf8mb4_general_ci DB とテーブルを作成）
go run ./cmd/migrate

# 3. HTTP API サーバ (:8080) および SMTP 利用時の非同期メール／清掃ワーカー起動
go run ./cmd/api
go run ./cmd/worker

# 4. 任意：読取専用 Laravel Passport ソースからの制御インポート dry-run 検証
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# 5. 任意：ローカル開発用ダミーデータ投入（staging/production では厳格に拒否）
go run ./cmd/seed-local

# 6. 全本番・運用バイナリのビルド
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# 7. 静的検査と Go 自動テスト実行（隔離された使い捨て MySQL インスタンス上で実行）
go vet ./...
go test ./...
go test -race ./...
```

### Docker Compose デプロイ構成

- **フルマネージドバックエンド構成（`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`）：**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **Dokploy 向け API ポート公開オーバーライド（`compose.dokploy.yaml`）：**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **外部 MySQL／Redis 接続のバックエンド単体構成（`docker-compose.yml`）：**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## 6. 環境変数・ランタイム設定マトリクス

`.env.example` がサポート対象の全環境変数の正準仕様です。プロセスおよび CI の環境変数は常に `.env` より優先され、`ENV_FILE` を指定した場合は明示ファイルのみを読み込み、不在時は即座に失敗終了します。

| 環境変数 | 既定値（`.env.example`） | 用途および運用ガードレール |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | 実行モード（`development`、`staging`、`production`）。staging/production ではローカルフィクスチャを拒否し既定で HTTPS を強制。 |
| **`ENV_FILE`** | *（未設定）* | 明示的な dotenv ファイルパス（例：`deploy/production.env`）。指定時に読取不可なら起動失敗。 |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | `cmd/api` のバインドアドレス（コンテナ内は `0.0.0.0:8080`）。 |
| **`PUBLIC_URL`** | `http://localhost:3000` | Cookie・CSRF/Origin 検証・OAuth コールバックに用いるブラウザ向けフロントエンドオリジン（`sso-web`）。 |
| **`ALLOW_INSECURE_HTTP`** | `false` | 本番では必ず `false` を維持。`true` 指定時のみ非 HTTPS の `PUBLIC_URL` を許可。 |
| **`TRUSTED_PROXY_CIDRS`** | *（空）* | CIDR ウォークでクライアント IP 転送ヘッダを信頼するプロキシ CIDR のカンマ区切り一覧。 |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | 権威 MySQL 8.4 のホスト名および TCP ポート。 |
| **`MYSQL_DATABASE`** | `paradise` | 専用データベース名（`^[a-zA-Z0-9_]+$`）。テストを本番 DB に接続してはなりません。 |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *（空）* | デプロイ基盤のシークレットストアから注入する最小権限 MySQL 資格情報。 |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *（空）* / `0` | 任意の Redis 7 キャッシュ。到達不能時は `cmd/api` が警告を出力し MySQL のみで稼働継続。 |
| **`REDIS_USER_TTL_MINUTES`** | `10` | ユーザ単位リードスルーキャッシュの有効期間（分）。 |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | `RS256 JWT` 署名用の RSA 秘密鍵パス（公開鍵の同一性維持のため既存 Laravel 鍵を再利用可能）。 |
| **`APP_KEY`** | *（空 — 開発時は `var/app.key` を自動生成）* | 署名付き URL および旧 Cookie／セッション復号用の Laravel 互換署名鍵（`base64:` 接頭辞含む）。 |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *（Passport 既定の 1 暦年）* | アクセストークン、リフレッシュトークン、パーソナルトークン寿命の任意の正の Go 期間指定。 |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | 標準ブラウザセッションおよび remember-me Cookie の有効期間。 |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | API 基準の分あたりレート制限（Web3 は `10`/分、メール確認は `6`/分の個別予算）。 |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | Web3 署名メッセージ内の表示名、既定ロケール（`fa`）、タイムゾーン。 |
| **`Metarang_API`** | *（空）* | 未知 Web3 ウォレットを `POST /api/wallets/registered` で照会する上流 Metarang ホスト（未設定時は未知ウォレットに対し `502` 応答）。 |
| **`METARANG_LOCAL_FIXTURES`** | *（空）* | `cmd/seed-local` が生成する開発専用フィクスチャパス。staging/production では拒否。 |
| **`LARAVEL_MYSQL_DSN`** | *（空）* | Laravel 移行時に `cmd/import` のみが使用する読取専用ソース DSN。 |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *（空）* | Laravel ファイルセッション移行と `APP_KEY` 一致後のみ有効化するレガシー Cookie 名。 |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | ローカル `file` 出力、または `cmd/worker` 永続キュー経由の `smtp` 送信を選択（`sync` は開発専用）。 |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | SMTP ホスト、ポート、暗号化方式（`tls` STARTTLS、`ssl` 暗黙 TLS、ローカル用 `none`）。 |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *（空）* / *（空）* / `accounts@example.com` / `IRPSC` | SMTP 認証情報および送信元アドレス／表示名。 |

---

## 7. 例外なき 4 ゲート `ci-actions@v2` ガバナンス（Zero-Override）

`main` または `staging` 宛ての全 Pull Request は `.github/workflows/metarang-core.yml` により **`WORLD-OF-METARANG/ci-actions@v2`** を呼び出し、**4 つの必須 Zero-Override ハードゲート**で審査されます：

1. **`governance`（`reusable-pr-governance.yml@v2`）：** Conventional Commits、`git commit -s` による DCO 署名、有効な `Citizen-ID`（`HM-\d{4,10}`）、紐付く `WORLD-OF-METARANG/task-hub` `Task-UID`、および DCO／AGPL-3.0 ライセンス確認を強制します。
2. **`auto-ci`（`reusable-auto-ci.yml@v2`）および `domain-pr-gates`：** 決定論的な Go ビルド（`go build`）、静的検査（`go vet ./...`）、競合検知付きテスト（`go test -race ./...`）、およびドメイン固有ゲートを実行します。
3. **`security-gate`（`reusable-security-gate.yml@v2`）：** `Gitleaks` シークレットスキャン、`Semgrep SAST`、`Trivy` 依存／コンテナ CVE 検査、外部 GitHub Action の 40 文字 Commit SHA ピン留め、`LF` 改行検証を実施し、ソースコード内のインライン・セキュリティスキャナ抑制ディレクティブを全面禁止します。
4. **`ai-spec-gate`（`reusable-ai-spec-gate.yml@v2`）：** `gemini-spec-hard-gate` により、Pull Request の成果物が関連 `task-hub` 仕様に適合しているかを自動検証します。

> **CI 強化に関する監査注記（`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`）：** `AUDIT-v2026.12.19-R3` 監査では `sso-core` の CI について 3 件の P0 是正項目が記録されています：(1) 順次 AI キューを保証し Gemini `429` 競合を防ぐため `.github/workflows/metarang-core.yml`（37 行目）の `ai-spec-gate.needs` を `[governance]` から `[governance, security-gate]` へ更新；(2) ワークフロートップレベルの広範な `write` 権限をジョブ単位の最小権限へ縮小；(3) Go ソースファイル内の 19 件の旧インライン静的解析抑制コメントを除去。

---

## 8. `task-hub` Issue-First ワークフロー・XP 帰属・5 大ガバナンス保管庫

`main` への直接コミットは禁止されています。すべての実装・セキュリティ・ドキュメント貢献は、**XP 公平台帳（`XP Equity Ledger`）** へ検証可能な実績を記録するため、**Metarang オープンソースメタバース** の Issue-First プロトコルに従います：

1. **承認済み `Task-UID` から着手：** 有効な `METARANG-HUB-META` ブロックを持つ [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) のアクティブ Issue を担当・紐付けます（例：Wave 3 親 Issue [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106)（`MR-README-03-WAVE3`）とサブ Issue [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53)、または P0/P1 是正ロードマップ `MR-SSO-01`〜`MR-SSO-05`）。
2. **クロスリポジトリ影響範囲の検証：** OAuth 契約、JWT クレーム、セッション Cookie、スキーマ移行を変更する前に、`GEMINI.md` と `code-graph/snapshots/repos/sso-core.symbols.json` を確認し、`sso-web`、`shared-sdk`、`shared-contracts`、`core-microservices`、`ci-actions` への波及影響を精査します。
3. **DCO 署名・7 言語完全同期・バイリンガル引継書：** 全コミットに `git commit -s`（厳格な `LF` 改行）を付与し、`docs/tasks/<TASK-UID>/README.md` に英語・ペルシア語バイリンガル引継書を作成、ルート `README.md` と `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` の全 7 言語完全一致を維持し、PR 本文に `Task-UID`、`Citizen-ID`、`Closes WORLD-OF-METARANG/sso-core#<issue>` を明記します。
4. **紐付け Bale 作業グループでの連携：** GitHub イベントは `WORLD-OF-METARANG/github-bale-router` により `repo:sso-core`（`team_chat_id: 5893559597`）へ自動通知されます。
5. **5 大公式ガバナンス保管庫クロスリファレンス：**
   - **保管庫 1 — `audit-engine`（フォレンジック調書・機械解析）：** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **保管庫 2 — `code-graph`（AST シンボルスナップショット）：** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **保管庫 3 — `repo-topology`（40 リポジトリメッシュ・エージェント文脈）：** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **保管庫 4 — `executive-specs`（アーキテクチャ憲章）：** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **保管庫 5 — `metarang-media`（GEO ディスカバリ調書）：** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## ライブ・ガバナンス、リポジトリ間トポロジー＆マスターシート・グラフ

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **標準ロールとアーキテクチャ層:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **GOV-STAGE-11 デリバリー経路:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **ガバナンス制御プレーン:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [リビング憲法 `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **上流プロバイダー:** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **下流コンシューマー（`LOCKSTEP` ピア）:** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **登録済みコアアルゴリズム（`GOV-ALGO-10`）:** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [中央レジストリ](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **ライブ 10 タブ Master Google Sheet（公開コメント権限ディープリンク）:** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
