<!-- METARANG-7LANG-HEADER-START -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="zh-CN" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**官方语言 (7/7)：** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **架构定位 (`backend-distributed` · `REPO-020`)：** 基于 Go (`1.26.12`) 构建的宪法级时空隧道单点登录 (`Time-Tunnel SSO`) 与身份提供者核心 (`accounts.irpsc.com`)，负责 **Metarang 国际开源元宇宙** 40 仓库生态中的公民身份认证、`RS256 JWT` 签发、OAuth 授权码与 PKCE 流程、以太坊 Web3 钱包绑定 (`personal_sign` / `BIP-62 Low-S`)、MySQL 8.4 权威会话管理以及 Laravel Passport 迁移互操作。
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `sso-core`（时空隧道单点登录与身份提供者核心）

面向 40 仓库 **Metarang 国际开源元宇宙**（`GNU AGPL-3.0-only`）的宪法级 Go 身份认证与单点登录后端，采用完全解耦的后端服务架构（`net/http` + MySQL 8.4 + 可选 Redis 7 + SQLite 测试引擎），服务 `accounts.irpsc.com`，并为面向 `100M+` 并发公民超大规模目标的门户、API 与元宇宙运行时提供身份认证支撑。

> **安全披露与公开仓库声明：** 严禁在 Issue、Pull Request 或公开分支中提交任何凭据、生产环境配置、RSA 私钥或数据库备份文件。请严格按照 [`SECURITY.md`](../../SECURITY.md) 的私密渠道报告潜在漏洞。

---

## 1. 架构定位与四维治理分类（4D Governance Taxonomy）

`WORLD-OF-METARANG/sso-core`（`REPO-020`，历史 Go 模块路径 `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`）是 **Metarang 国际开源元宇宙** 的 **第 0 层宪法级身份权威（`Tier-0-Constitutional`）**。该仓库负责公民凭据、浏览器会话 Cookie（`paradise_session`）、签名邮箱验证、Web3 钱包认证（`secp256k1` `personal_sign`）、OAuth 授权码、基于 `FOR UPDATE` 防重放家族吊销的刷新令牌轮换、`RS256` 访问令牌、个人资料/KYC 媒体处理以及受控的 Laravel Passport 数据迁移。以下所有指标均直接核验自基线提交 `cf378af1fedb8160ec6d28642aad169631602e00`（`AUDIT-v2026.12.19-R3`）。

| 治理维度 | 已核验基准真值（Ground-Truth） | 权威来源 |
| :--- | :--- | :--- |
| **仓库编号与 Go 模块** | `REPO-020` · `WORLD-OF-METARANG/sso-core`（`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`，`go1.26.12`） | `go.mod`、`audit-engine/catalog/index-40-repos.json` |
| **维度 1 — 学科分支** | `backend-distributed`（分布式后端与身份架构） | `audit-engine/catalog/index-40-repos.json` |
| **维度 2 — 执行平面** | `Backend-Go-Laravel`（`go-http-oauth21-sso-core`） | `audit-engine/catalog/index-40-repos.json` |
| **维度 3 — 关键性等级** | `Tier-0-Constitutional`（公民身份根权威） | `audit-engine/catalog/index-40-repos.json` |
| **维度 4 — 审计版本与就绪度** | `AUDIT-v2026.12.19-R3` · 审计就绪度 **`83%`** | `audit-engine` 取证档案库 |
| **基线提交 SHA (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **代码库规模** | **`218`** 个受控文件（`0` 个 `.pyc` 二进制文件）· **`21,521`** 行非测试代码（总代码 **`27,231`** 行），分布于 **`125`** 个非测试模块 | `origin/main` 直接 AST 与 git 扫描 |
| **导出公共符号** | **`311`** 个已索引 AST / 工作流符号 | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **自动化测试套件** | **`51`** 个 Go 测试文件（`126` 个顶层 `Test*` 函数、`10` 个 `t.Run` 子测试、`5,710` 行测试代码）；需 Go `1.26` 工具链；7 个 `cmd/*` 二进制中有 5 个以及 10 个 `internal/infrastructure/cache` 文件中有 9 个尚无测试 | 测试套件直接取证审计 |
| **开源许可与代码所有权** | `AGPL-3.0-only` · 全局 CODEOWNER `@hosseinqadiri` | `LICENSE`、`.github/CODEOWNERS` |
| **原子锁协同节点 (`Atomic-Lock Peers`)** | `sso-web`、`shared-sdk`、`shared-contracts`、`core-microservices`、`ci-actions` | 跨仓库依赖网格 |
| **主域名与 Bale 工作组** | `accounts.irpsc.com`、`world.metarang.com` · Bale 工作组 `repo:sso-core`（`team_chat_id: 5893559597`） | `github-bale-router/kv-seed.json` |

---

## 2. 跨仓库架构与执行拓扑

`sso-core` 与其 Next.js 16 波斯语 RTL 前端（`WORLD-OF-METARANG/sso-web`）完全解耦，构建、测试和部署均无需 Node.js 环境。`sso-web` 通过同源代理路由（`/api/*`、`/oauth/*`、`/web3/*`、`/sanctum/csrf-cookie`、`/storage/*`、`/email/verify/*`）转发浏览器认证流量，而下游后端服务（`core-microservices`、`shop-3d-api`、`faqhub-api`、`world-3d-server`）与客户端运行库（`shared-sdk`）则依赖 OAuth 协议与 `RS256 JWT` 身份断言。即便启用 Redis 7 缓存，MySQL 8.4 始终是凭据、会话与吊销状态的唯一权威真值源。

### 2.1 跨仓库拓扑与影响半径流程图

```mermaid
flowchart LR
    subgraph Clients["SSO 客户端与下游消费者"]
        SSOWEB["sso-web (Next.js 16)\n同源反向代理"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\n5秒邮件队列 + 午夜定时清理"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\n单一静态 RSA 密钥 (JWKS 规划中)"]
    end

    subgraph Data["持久化层与外部认证"]
        MYSQL["MySQL 8.4\n权威用户 · OAuth · 会话 · 限流"]
        REDIS["Redis 7 (可选)\n用户与资料读穿透缓存"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / 本地文件邮件队列"]
    end

    SSOWEB -->|"Cookie + CSRF + OAuth"| API
    SDK -. "Scope 契约偏移 (openid/citizen:read)" .-> API
    APPS -->|"RS256 Bearer 与 OAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### 2.2 时空隧道 SSO 认证与 OAuth 授权时序图

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as 公民浏览器 / Web3 钱包
    participant Web as sso-web (Next.js 代理)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login 或 Web3 personal_sign (/api/web3/verify)
    Web->>API: 转发 Cookie 与 Origin/CSRF 请求头
    API->>DB: 校验 bcrypt / secp256k1 BIP-62 Low-S 并签发会话
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: 精确校验 redirect_uri 并存储 SHA-256 授权码 (5 分钟 TTL)
    API-->>Citizen: 302 重定向 (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, 客户端认证)
    API->>DB: SELECT ... FOR UPDATE (重放攻击将吊销整条授权链)
    API->>Cache: 失效或刷新用户缓存记录
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## 3. 代码库解剖、关键模块与导出符号表

代码库遵循清晰的分层 Go 清洁架构（`cmd/` -> `internal/transport/httpapi/` -> `internal/application/` -> `internal/domain/` -> `internal/infrastructure/`），共索引 **`125`** 个非测试模块与 **`311`** 个导出符号，全量 SQL 查询采用 100% 参数化绑定（`?`）与白名单标识符转义（`QuoteIdentifier`）。

### 3.1 可执行二进制程序（`cmd/*`）

| 二进制路径 | 代码行数 | 运维职责 |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | 主 HTTP API 服务（`:8080`），装配 MySQL、可选 Redis、RSA JWT 签名器、Web3 校验器、邮件队列、内嵌 Swagger UI 5.34.0 及优雅停机（Compose 中为 `45s`）。 |
| **`cmd/worker/main.go`** | `133` | 持久化后台工作进程，每 5 秒轮询 MySQL `mail_outbox` 执行带退避重试的 SMTP 投递，并执行午夜过期令牌与会话清理任务。 |
| **`cmd/migrate/main.go`** | `~60` | 版本化 MySQL 表结构初始化（`utf8mb4_general_ci`）与前向升级工具，调用 `mysql.Migrate`。 |
| **`cmd/manage/main.go`** | `~140` | 运维管理 CLI，支持 OAuth 客户端创建（`client:create --name --redirect-uri [--public]`）及受控过期记录清理（`cleanup [--apply]`）。 |
| **`cmd/import/main.go`** | `~110` | 受控的 Laravel Passport 快照、本地媒体与文件会话导入工具（`--apply`、`--media-root`、`--sessions-root`、`--session-lifetime`、`--source-timezone`），默认仅执行 dry-run。 |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | 本地开发合成测试数据生成器（`METARANG_LOCAL_FIXTURES`）；在 staging 与 production 环境中严格拒绝运行。 |
| **`cmd/testdb/main.go`** | `~45` | Playwright 端到端测试隔离数据库生命周期工具，严格限定库名匹配 `^paradise_e2e_[0-9]+_[0-9]+$`（支持 `--drop`）。 |

### 3.2 核心内部包与导出符号

| 模块路径 | 代码行数 | 主要导出符号 | 架构职责与安全控制 |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`、`New` | HTTP 路由、基于 `TRUSTED_PROXY_CIDRS` 的 CIDR 链式客户端 IP 解析、CORS/Origin 校验、会话中间件、`/healthz`、`/readyz` 与限流钩子。 |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`、`WriteHeader`、`Write` | 兼容 Laravel 的 Web 表单与 Sanctum 浏览器契约处理器（`/login`、`/register`、`/password/*`、`/sanctum/csrf-cookie`）。 |
| **`internal/transport/httpapi/oauth.go`** 与 **`oauth_consent.go`** | `499` | *（HTTP 处理器）* | `/oauth/authorize`、`/api/oauth/authorize`、`/oauth/token`、`/oauth/revoke`、授权同意校验与 Laravel Passport 令牌响应格式封装。 |
| **`internal/transport/httpapi/profile.go`**、**`contracts.go`** 与 **`web3.go`** | `565` | *（HTTP 处理器）* | 公民账户（`/api/account`）、KYC 个人资料、头像/证件上传、邮箱验证以及 Web3 随机数与签名校验接口。 |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | 提供内嵌只读 Swagger UI `5.34.0`（`/` 与 `/swagger/`）及 OpenAPI 3.0.3 规范文件（`/openapi.json`）。 |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`、`SkipsAuthorization`、`SupportsGrant`、`Authorization`、`OAuthCode`、`OAuthTokens`、`TokenPair`、`GrantIdentity`、`AccessSigner`、`OAuthRepository`、`OAuth`、`OAuthError` | OAuth 授权码签发（5 分钟 SHA-256 TTL）、PKCE 校验、授权同意评估、刷新令牌轮换与令牌吊销逻辑。 |
| **`internal/application/auth.go`** | `292` | `Auth`、`Digest`、`Register`、`Login`、`LoginRemember`、`AuthenticatePassword`、`StartSession`、`StartSessionFor`、`Authenticate`、`Logout`、`SendVerification`、`ForgotPassword` | 注册、密码登录、记住登录状态（remember-me）、会话生命周期、邮箱验证与密码重置流程。 |
| **`internal/application/web3.go`** | `346` | `Web3`、`VerifyOutcome`、`LoginNonce`、`LaravelLoginNonce`、`LinkNonce`、`LaravelLinkNonce`、`Link`、`Verify` | 一次性挑战随机数、以太坊钱包登录/绑定以及 Metarang 钱包注册查询（`POST /api/wallets/registered`）。 |
| **`internal/application/ports.go`**、**`profile.go`** 与 **`legacy_sessions.go`** | `301` | `Accounts`、`Sessions`、`Actions`、`Passwords`、`Mailer`、`PasswordSafety`、`Wallets`、`Challenges`、`Profiles`、`Profile`、`Update`、`Get`、`UpdateAvatar`、`LegacyCookieDecoder`、`RestoreLegacyCookie` | 清洁架构仓储端口定义、资料编排及旧版 Laravel Cookie/remember-token 会话恢复。 |
| **`internal/domain/account.go`**、**`profile.go`** 与 **`media.go`** | `315` | `Validation`、`User`、`ValidateIdentity`、`ValidatePassword`、`PersonalInfo`、`ValidNationalCode`、`Media`、`PublicProfile`、`ValidateImage`、`ValidateDocument` | 纯领域校验规则（伊朗国民身份证校验码、密码策略、图片/文档 MIME 与体积限制）。 |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`、`LoadJWT`、`SignAccess`、`VerifyAccess`、`MarshalJSON`、`UnmarshalJSON` | 严格 `RS256 JWT` 签发与验签，彻底防御 `alg:none` 与 `HS256` 密钥混淆攻击。 |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | 基于 `btcec/v2`（`secp256k1`）实现以太坊 `personal_sign`（`EIP-191`）公钥恢复并严格执行 **BIP-62 Low-S** 防延展性校验。 |
| **`internal/infrastructure/security/laravel_cookie.go`** 与 **`php_session.go`** | `276` | `DecodeCookie`、`ParseLaravelFileSession`、`LaravelPasswordMAC`、`SessionGuardHash`、`ParsePHPSession` | 迁移期间使用的 Laravel AES-256-CBC Cookie 解密与 PHP 序列化文件会话解析器。 |
| **`internal/infrastructure/mysql/*`**（`store.go`、`migrate.go`、`oauth.go`、`web3.go`、`operations.go`、`login_limits.go`、`import*.go`） | `2,540` | `Store`、`DSN`、`Open`、`Migrate`、`ExchangeOAuthCode`、`RotateOAuthRefresh`、`UserByWallet`、`EnqueueMail`、`CheckRate`、`ReserveLoginAttempt`、`ImportLaravelWithOptions` | 权威 MySQL 8.4 持久化层，提供 `SELECT ... FOR UPDATE` 防重放保护、限流桶、持久化邮件出站箱与 Laravel 导入器。 |
| **`internal/infrastructure/cache/*`**、**`sqlite/*`** 与 **`mail/smtp.go`** | `983` | `cache.Store`、`users.{ByID,ByEmail,SessionUser}`、`sqlite.{Store,Open,SavePersonalInfo}`、`mail.SMTP.{Send,SendMultipart}` | 可选 Redis 7 读穿透缓存、纯 Go SQLite（`modernc.org/sqlite`）测试存储及 SMTP/文件邮件发送适配器。 |

**核心 Go 依赖（`go.mod`）：** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`、`github.com/go-sql-driver/mysql v1.10.1`、`github.com/joho/godotenv v1.5.1`、`github.com/redis/go-redis/v9 v9.23.0`、`golang.org/x/crypto v0.59.0`、`modernc.org/sqlite v1.62.0`，以及测试依赖 `github.com/alicebob/miniredis/v2 v2.40.0`。

---

## 4. 契约、OAuth 2.1、JWKS、`shared-sdk` 与 `auth_bridge.proto` 验证矩阵

针对 `WORLD-OF-METARANG/sso-web`、`WORLD-OF-METARANG/shared-sdk`、`WORLD-OF-METARANG/shared-contracts` 与 `WORLD-OF-METARANG/core-microservices` 的跨仓库取证核验（`AUDIT-v2026.12.19-R3`）透明呈现当前一致性状态及活跃整改工作包：

| 契约 / 核验面 | `origin/main` (`cf378af1fedb`) 实测真值状态 | 跟踪 `Task-UID` |
| :--- | :--- | :---: |
| **`sso-web` 代理与 JSON 一致性** | 与 `sso-web/src/proxy.ts`（`/api/*`、`/oauth/*`、`/web3/*`、`/sanctum/csrf-cookie`、`/storage/*`、`/email/verify/*`）及 `User`/`PersonalInfo` JSON 契约紧密一致；未注册的 `publicUser` 处理器（`httpapi/server.go:294`）为死代码。 | **已对齐**（`DEBT-SSO-01`） |
| **`shared-sdk` (`./sso`) 契约一致性** | **破坏性偏移：** `shared-sdk/src/sso/timeTunnelClient.ts` 在 `/oauth/authorize` 请求 `['openid','profile','citizen:read']`，但 `application/oauth.go:171` 拒绝 `/oauth/authorize` 上任何非空 scope 并在全局拒绝 `openid`/`citizen:read`；`passportTokens()`（`httpapi/oauth.go:333`）缺少 `timeTunnelClient.ts:143-152` 期望的 `scope`、`citizen_id` 与 `sub` 字段。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **`0%` 实现：** 尚无 gRPC 监听服务、无 protobuf 生成桩代码，也未实现 `shared-contracts/proto/canonical/v1/auth_bridge.proto` 定义的 `VerifyAccessToken` / `IntrospectCitizenSession` RPC。 | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **OpenAPI 3.0.3 / 3.1 契约一致性** | `internal/transport/httpapi/openapi_operations.json`（54 个操作，OpenAPI 3.0.3）与 `shared-contracts/openapi/sso-core/openapi_operations.json` 字节级一致，但遗漏了 7 条已注册路由（`/logout`、`/email/verification-notification`、5 条 `/oauth/device*`），在 `L708` 错误宣称已禁用密码模式，且与 `POST /api/oauth/authorize` 请求体不一致。 | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **OAuth 2.1 与 PKCE 合规态势** | **不合规（`SEC-SSO-03`）：** 允许可降级的 PKCE `plain` 方法（`application/oauth.go:160,203-205`），对机密客户端未强制 PKCE（`L161`），仍保留已废弃的 ROPC `grant_type=password`（`httpapi/oauth.go:246,264-314`），且允许 `POST /api/oauth/authorize` 绕过会话绑定的 `auth_token` 同意校验。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **RS256 JWT、JWKS 与密钥轮换** | **部分实现（`SEC-SSO-04`）：** 严格校验 `RS256` `alg`/`typ`（`jwt.go:115`），但缺少 `kid`、`iss` 与 `citizen_id` 声明，仅加载单一静态 RSA 密钥（无零停机密钥环轮换），未暴露 `/.well-known/jwks.json` 与 `/.well-known/openid-configuration`，且 `OAuth.Revoke()` 在已过期 JWT 上失败而未吊销父授权与刷新令牌家族。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **SQL 注入防护与参数化** | **`100%` 参数化：** `mysql/*` 与 `sqlite/*` 全量使用 `?` 绑定参数；动态标识符经 `QuoteIdentifier`（`^[A-Za-z0-9_]+$`）校验。MySQL DSN 缺少 TLS 开关且硬编码 `MaxOpenConns(10)`。 | `MR-SSO-04` / `MR-SSO-05` |
| **已提交 SQL 备份文件 (`SEC-SSO-01`)** | **严重（CRITICAL）：** 三个完整 MySQL `--all-databases` 备份文件（约 `15.3 MB`：`mysql_backup_2026-11-06_10-21-27.sql`、`ssogo-backup.sql`、`ssogo-backup.sql.gz`）被提交至公开 `origin/main`，暴露 `8,207` 条 bcrypt 哈希、`8,202` 个邮箱、KYC `personal_infos`、`oauth_clients` 密钥及活跃令牌，需立即清理 Git 历史并全面轮换凭据。 | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### 4.1 活跃取证安全与超大规模性能整改台账

| 审计编号 | 严重级 | 源码位置 | 整改目标摘要 | 规划 `Task-UID` |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`、`ssogo-backup.sql`、`ssogo-backup.sql.gz` | 从 `main` 与 Git 历史彻底清除三份 SQL 备份并轮换全部已暴露的数据库、OAuth、会话、`APP_KEY` 与 RSA 密钥。 | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`、`contracts.go:187-199`、`web_contracts.go:357-365` | 对所有 `isLegacyWeb` 路由强制执行 IP/账户限流，并消除 `POST /password/email` 返回 `422` 造成的邮箱枚举漏洞。 | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`、`httpapi/oauth.go:152-182,246,264-314` | 拒绝 PKCE `plain`，对全部客户端强制 `S256`，禁用 `grant_type=password`，并将 `POST /api/oauth/authorize` 绑定至会话 `auth_token`。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`、`httpapi/server.go:55-110`、`application/oauth.go:359-369` | 新增 `kid`/`iss`/`citizen_id` 声明、多密钥轮换环、`/.well-known/jwks.json`、`/.well-known/openid-configuration` 以及过期 JWT 的父授权吊销。 | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` 及 Go 源码中 19 处历史注释 | 为 `ai-spec-gate.needs` 添加 `security-gate`，收紧工作流顶层写权限至最小权限，并移除 19 处内联静态分析抑制注释。 | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`、`profile.go:191-195`、`cache/cache.go:37,161`、`cmd/worker` | 在 `POST /api/web3/verify` 强制校验已验证邮箱，为头像上传增加 `http.MaxBytesReader` + `RemoveAll()`，从 Redis 缓存剥离 `password_hash`，在 Cookie 中遵循 `s.secure` 并在 `cmd/worker` 强制 SMTP TLS。 | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`、`httpapi/server.go`、`mysql/{store,cleanup}.go` | 将限流与滑动会话热路径迁至 Redis，消除每次已认证 GET 触发 7–9 次 MySQL 查询（含 2–3 次 `FOR UPDATE` 写锁）及 3 次重复会话校验，支持配置 `MaxOpenConns`，并定期清理过期 `rate_limits`/`mail_outbox` 记录。 | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`、`cache/*`、`go.mod`、`cmd/api/main.go:123` | 补齐 `cmd/*`、`cache/*`、`shared-sdk` 与 OpenAPI 3.1 单元测试与契约测试；读取 `APP_LOCALE` 替代硬编码 `'fa'`；移除无效 `publicUser` 处理器。 | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### 4.2 API 与 CLI 实战示例

```bash
# 1. 检查进程存活、依赖就绪状态 (MySQL/Redis) 与实时 OpenAPI 3.0.3 规范
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# 2. 通过 cmd/manage 创建公开 PKCE OAuth 客户端
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# 3. 使用 PKCE S256 verifier 交换授权码
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# 4. 查询已认证公民账户并吊销令牌
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## 5. 精确安装、迁移、构建与测试命令

**环境前提：** Go **`1.26.12`**（与 `go.mod` 精确一致）、MySQL **`8.0.13+`** 或 **`8.4`**（独立专用数据库）、可选 Redis **`7`**，以及当 `MAIL_MAILER=smtp` 时的 SMTP 中继服务。

```bash
# 1. 配置本地开发环境（严禁使用生产凭据）
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# 2. 初始化或升级 MySQL 表结构（自动创建 utf8mb4_general_ci 数据库与数据表）
go run ./cmd/migrate

# 3. 启动 HTTP API 服务 (:8080)；启用 SMTP 时并行启动异步邮件/清理工作进程
go run ./cmd/api
go run ./cmd/worker

# 4. 可选：对只读 Laravel Passport 源库执行受控迁移 dry-run 演练
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# 5. 可选：生成本地开发合成数据（在 staging/production 环境中严格阻断）
go run ./cmd/seed-local

# 6. 编译全部生产与运维二进制程序
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# 7. 运行静态检查与 Go 自动化测试（仅连接隔离的一次性 MySQL 实例）
go vet ./...
go test ./...
go test -race ./...
```

### Docker Compose 部署方案

- **全托管后端栈（`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`）：**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **Dokploy 端口暴露叠加配置（`compose.dokploy.yaml`）：**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **对接外部 MySQL/Redis 的纯后端部署（`docker-compose.yml`）：**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## 6. 环境变量与运行时配置矩阵

`.env.example` 是所有受支持运行时配置项的权威定义。进程与 CI 环境变量始终覆盖 `.env`；设置 `ENV_FILE` 会显式加载指定文件并在缺失时快速失败。

| 环境变量 | 默认值（`.env.example`） | 作用与运维护栏 |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | 运行模式（`development`、`staging`、`production`）。预发/生产环境禁用本地测试数据并默认强制 HTTPS。 |
| **`ENV_FILE`** | *（未设置）* | 可选显式 dotenv 路径（如 `deploy/production.env`）；指定但不可读时拒绝启动。 |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | `cmd/api` 监听地址（容器内为 `0.0.0.0:8080`）。 |
| **`PUBLIC_URL`** | `http://localhost:3000` | 浏览器访问的前端源站（`sso-web`），用于校验 Cookie、CSRF/Origin 与 OAuth 回调。 |
| **`ALLOW_INSECURE_HTTP`** | `false` | 生产环境必须保持 `false`；仅在显式设为 `true` 时允许非 HTTPS 的 `PUBLIC_URL`。 |
| **`TRUSTED_PROXY_CIDRS`** | *（空）* | 允许通过 CIDR 链传递真实客户端 IP 的受信任代理网段列表。 |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | 权威 MySQL 8.4 主机与 TCP 端口。 |
| **`MYSQL_DATABASE`** | `paradise` | 专用数据库名（`^[a-zA-Z0-9_]+$`）；严禁将测试指向生产库。 |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *（空）* | 通过部署密钥管理系统注入的最小权限 MySQL 凭据。 |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *（空）* / `0` | 可选 Redis 7 缓存；不可达时 `cmd/api` 记录告警并降级为纯 MySQL 运行。 |
| **`REDIS_USER_TTL_MINUTES`** | `10` | 单用户读穿透缓存过期时间（分钟）。 |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | `RS256 JWT` 签名用 RSA 私钥路径（可复用原 Laravel 私钥以保持公钥身份一致）。 |
| **`APP_KEY`** | *（空 — 开发环境自动生成 `var/app.key`）* | 兼容 Laravel 的签名密钥（含 `base64:` 前缀），用于签名 URL 及旧版 Cookie/会话解密。 |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *（Passport 默认 1 个日历年）* | 可选正值 Go 时长，用于覆盖访问、刷新与个人令牌有效期。 |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | 标准浏览器会话与“记住我”Cookie 生命周期。 |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | 基础 API 每分钟限流阈值（Web3 独立预算 `10`/分钟，邮件验证独立预算 `6`/分钟）。 |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | Web3 签名消息展示名、默认语言（`fa`）与时区。 |
| **`Metarang_API`** | *（空）* | 上游 Metarang 主机，通过 `POST /api/wallets/registered` 核验未知 Web3 钱包（未配置时未知钱包返回 `502`）。 |
| **`METARANG_LOCAL_FIXTURES`** | *（空）* | `cmd/seed-local` 生成的本地开发数据路径；预发/生产环境严格拒绝。 |
| **`LARAVEL_MYSQL_DSN`** | *（空）* | 仅供 `cmd/import` 使用的只读 Laravel 源库连接串。 |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *（空）* | 仅在导入 Laravel 文件会话并匹配 `APP_KEY` 后启用的旧版 Cookie 名称。 |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | 选择本地文件投递 `file` 或经由 `cmd/worker` 持久化队列的 `smtp`（`sync` 仅限开发）。 |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | SMTP 主机、端口与加密模式（`tls` STARTTLS、`ssl` 隐式 TLS 或本地 `none`）。 |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *（空）* / *（空）* / `accounts@example.com` / `IRPSC` | SMTP 认证凭据与发件人标识。 |

---

## 7. 零豁免四重硬门禁治理（`ci-actions@v2`）

所有面向 `main` 或 `staging` 分支的 Pull Request 均受 `.github/workflows/metarang-core.yml` 管控，调用 **`WORLD-OF-METARANG/ci-actions@v2`** 执行 **4 道强制零豁免硬门禁（`Zero-Override`）**：

1. **`governance`（`reusable-pr-governance.yml@v2`）：** 强制校验 Conventional Commits 规范、`git commit -s` DCO 签署、合法 `Citizen-ID`（`HM-\d{4,10}`）、关联的 `WORLD-OF-METARANG/task-hub` `Task-UID` 及 DCO / AGPL-3.0 许可声明。
2. **`auto-ci`（`reusable-auto-ci.yml@v2`）与 `domain-pr-gates`：** 执行确定性 Go 编译（`go build`）、静态检查（`go vet ./...`）、竞态检测测试（`go test -race ./...`）及领域专项门禁。
3. **`security-gate`（`reusable-security-gate.yml@v2`）：** 执行 `Gitleaks` 密钥扫描、`Semgrep SAST` 静态安全分析、`Trivy` 依赖/容器漏洞检查、第三方 GitHub Action 40 位 Commit SHA 锁定、`LF` 换行符校验，并严禁任何源码内联安全扫描抑制指令。
4. **`ai-spec-gate`（`reusable-ai-spec-gate.yml@v2`）：** 运行 `gemini-spec-hard-gate`，逐项核验 Pull Request 交付物是否与关联的 `task-hub` 规范完全一致。

> **CI 加固审计说明（`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`）：** `AUDIT-v2026.12.19-R3` 取证扫描在 `sso-core` 的 CI 中记录了三项 P0 整改：（1）将 `.github/workflows/metarang-core.yml` 第 37 行 `ai-spec-gate.needs` 由 `[governance]` 更新为 `[governance, security-gate]`，以实现顺序 AI 排队并避免 Gemini `429` 限流冲突；（2）将顶层宽泛 `write` 权限收窄至任务级最小权限；（3）清除 Go 源码中的 19 处历史内联静态分析抑制注释。

---

## 8. `task-hub` Issue-First 工作流、XP 归属与 5 大治理档案库

禁止直接向 `main` 分支提交代码。所有工程、安全与文档贡献均须遵循 **Metarang 国际开源元宇宙** Issue-First 协议，以便在 **XP 公平账本（`XP Equity Ledger`）** 中记录可验证贡献：

1. **从已批准的 `Task-UID` 启动：** 在 [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) 认领或关联带有合法 `METARANG-HUB-META` 元数据块的活跃 Issue — 例如 Wave 3 文档父任务 [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106)（`MR-README-03-WAVE3`）及子任务 [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53)，或 P0/P1 安全整改路线图（`MR-SSO-01` 至 `MR-SSO-05`）。
2. **评估跨仓库影响半径：** 修改任何 OAuth 契约、JWT 声明、会话 Cookie 或数据库迁移前，务必核查 `GEMINI.md`、`code-graph/snapshots/repos/sso-core.symbols.json` 以及对 `sso-web`、`shared-sdk`、`shared-contracts`、`core-microservices` 与 `ci-actions` 的联动影响。
3. **DCO 签署、7 语言同步与双语交付文档：** 所有提交必须使用 `git commit -s`（严格 `LF` 换行），在 `docs/tasks/<TASK-UID>/README.md` 发布中英/英波双语交付说明，保持根目录 `README.md` 与 `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` 全深度一致，并在 PR 正文中标注 `Task-UID`、`Citizen-ID` 及 `Closes WORLD-OF-METARANG/sso-core#<issue>`。
4. **Bale 映射工作组协同：** GitHub 事件通过 `WORLD-OF-METARANG/github-bale-router` 自动路由通知至 `repo:sso-core`（`team_chat_id: 5893559597`）。
5. **5 大官方治理档案库交叉索引：**
   - **档案库 1 — `audit-engine`（深度取证报告与机器分析）：** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **档案库 2 — `code-graph`（AST 符号快照）：** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **档案库 3 — `repo-topology`（40 仓库拓扑与 AI 代理上下文）：** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **档案库 4 — `executive-specs`（执行架构宪章）：** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **档案库 5 — `metarang-media`（GEO 发现档案）：** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## 实时治理、跨仓库拓扑与主表（Master Sheet）图谱

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **规范角色与架构层:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **GOV-STAGE-11 交付路径:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **治理控制平面仓库:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [动态治理宪章 `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **上游提供方:** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **下游消费方（`LOCKSTEP` 协同节点）:** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **已编目核心算法（`GOV-ALGO-10`）:** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [中央注册表](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **10 标签页主 Google Sheet 实时公开链接（Commenter 权限）:** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
