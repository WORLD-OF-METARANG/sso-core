<!-- METARANG-7LANG-HEADER-START -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="en-US" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Official Languages (7/7):** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **Architectural Role (`backend-distributed` · `REPO-020`):** Constitutional Go (`1.26.12`) Time-Tunnel Single Sign-On (`SSO`) & Identity Provider Core (`accounts.irpsc.com`) governing citizen authentication, RS256 JWT issuance, OAuth authorization-code/PKCE flows, Ethereum `personal_sign` (`BIP-62 Low-S`) Web3 wallet linking, MySQL 8.4 authoritative sessions, and Laravel Passport migration interoperability across the 40-repository **WORLD-OF-METARANG** ecosystem.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `sso-core` (`Time-Tunnel SSO & Identity Provider Core`)

Constitutional Go identity provider and Single Sign-On backend for the 40-repository **WORLD-OF-METARANG** open-source metaverse ecosystem (`GNU AGPL-3.0-only`), architected as a decoupled backend (`net/http` + MySQL 8.4 + optional Redis 7 + SQLite test engine) serving `accounts.irpsc.com` and authenticating downstream portals, APIs, and metaverse runtimes at hyperscale (`100M+` concurrent citizen target).

> **Security Disclosure & Public Repository Notice:** Never commit credentials, production configuration files, private RSA signing keys, or database dumps to issues, Pull Requests, or public branches. Report suspected vulnerabilities privately according to [`SECURITY.md`](SECURITY.md).

---

## 1. Architectural Role & 4D Governance Taxonomy

`WORLD-OF-METARANG/sso-core` (`REPO-020`, legacy Go module `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`) is the **Tier-0 Constitutional Identity Authority** for **WORLD-OF-METARANG**. It owns citizen credentials, browser session cookies (`paradise_session`), signed email verification, Web3 wallet authentication (`secp256k1` `personal_sign`), OAuth authorization codes, refresh-token rotation with `FOR UPDATE` replay-family revocation, RS256 access tokens, profile/KYC media handling, and controlled Laravel Passport migration. Every metric below is verified directly against baseline commit `cf378af1fedb8160ec6d28642aad169631602e00` (`AUDIT-v2026.12.19-R3`).

| Governance Dimension | Verified Ground-Truth Value | Canonical Reference |
| :--- | :--- | :--- |
| **Repository ID & Go Module** | `REPO-020` · `WORLD-OF-METARANG/sso-core` (`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`, `go1.26.12`) | `go.mod`, `audit-engine/catalog/index-40-repos.json` |
| **Dimension 1 — Science Branch** | `backend-distributed` (Distributed Backend & Identity Architecture) | `audit-engine/catalog/index-40-repos.json` |
| **Dimension 2 — Execution Plane** | `Backend-Go-Laravel` (`go-http-oauth21-sso-core`) | `audit-engine/catalog/index-40-repos.json` |
| **Dimension 3 — Criticality Tier** | `Tier-0-Constitutional` (Root Citizen Identity Authority) | `audit-engine/catalog/index-40-repos.json` |
| **Dimension 4 — Audit Version & Readiness** | `AUDIT-v2026.12.19-R3` · **`83%`** Audit Readiness Score | `audit-engine` Forensic Vault |
| **Baseline Commit SHA (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **Codebase Footprint** | **`218`** tracked files (`0` `.pyc` binaries) · **`21,521`** non-test code LOC (`27,231` total code LOC) across **`125`** non-test modules | Direct AST & git scan of `origin/main` |
| **Exported Public Symbols** | **`311`** indexed AST / workflow symbols | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **Automated Test Suite** | **`51`** Go test files (`126` top-level `Test*` functions, `10` `t.Run` subtests, `5,710` test LOC); requires Go `1.26` toolchain; zero tests for 5 of 7 `cmd/*` binaries and 9 of 10 `internal/infrastructure/cache` files | Direct test suite forensic audit |
| **License & Code Ownership** | `AGPL-3.0-only` · Global CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **Atomic-Lock Peers** | `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices`, `ci-actions` | Cross-repo dependency mesh |
| **Primary Domains & Bale Group** | `accounts.irpsc.com`, `world.metarang.com` · Bale Working Group `repo:sso-core` (`team_chat_id: 5893559597`) | `github-bale-router/kv-seed.json` |

---

## 2. Cross-Repository Architecture & Execution Topology

`sso-core` is strictly decoupled from its Next.js 16 Persian RTL user interface (`WORLD-OF-METARANG/sso-web`) and requires no Node.js runtime to build, test, or deploy. `sso-web` proxies browser auth traffic over same-origin routes (`/api/*`, `/oauth/*`, `/web3/*`, `/sanctum/csrf-cookie`, `/storage/*`, `/email/verify/*`), while downstream services (`core-microservices`, `shop-3d-api`, `faqhub-api`, `world-3d-server`) and client runtimes (`shared-sdk`) rely on OAuth and RS256 JWT identity assertions. MySQL 8.4 remains the authoritative system of record for credentials, sessions, and revocations even when Redis 7 caching is enabled.

### 2.1 Cross-Repository Topology & Blast-Radius Flowchart

```mermaid
flowchart LR
    subgraph Clients["SSO Clients & Downstream Consumers"]
        SSOWEB["sso-web (Next.js 16)\nSame-Origin Proxy"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\n5s Mail Outbox + Midnight Cleanup"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\nSingle Static RSA Key (JWKS Roadmap)"]
    end

    subgraph Data["Persistence & External Auth"]
        MYSQL["MySQL 8.4\nAuthoritative Users · OAuth · Sessions · RateLimits"]
        REDIS["Redis 7 (Optional)\nRead-Through User/Profile Cache"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / File Mail Outbox"]
    end

    SSOWEB -->|"Cookie + CSRF + OAuth"| API
    SDK -. "Scope Drift (openid/citizen:read)" .-> API
    APPS -->|"RS256 Bearer & OAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### 2.2 Time-Tunnel SSO Authentication & OAuth Authorization Sequence

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as Citizen Browser / Wallet
    participant Web as sso-web (Next.js Proxy)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login or Web3 personal_sign (/api/web3/verify)
    Web->>API: Forward Cookie + Origin/CSRF Headers
    API->>DB: Verify bcrypt / secp256k1 BIP-62 Low-S + Mint Session
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: Validate exact redirect_uri & store SHA-256 auth code (5m TTL)
    API-->>Citizen: 302 Redirect (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, client auth)
    API->>DB: SELECT ... FOR UPDATE (replay revokes grant family)
    API->>Cache: Invalidate/refresh user cache entry
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## 3. Codebase Anatomy & Key Modules / Exported Symbols

The codebase follows a layered Go clean-architecture layout (`cmd/` -> `internal/transport/httpapi/` -> `internal/application/` -> `internal/domain/` -> `internal/infrastructure/`), indexing **`125`** non-test modules and **`311`** exported symbols with 100% parameterized SQL queries (`?`) and allowlisted dynamic identifiers (`QuoteIdentifier`).

### 3.1 Executable Binaries (`cmd/*`)

| Binary Path | LOC | Operational Responsibility |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | Primary HTTP API server (`:8080`), wiring MySQL, optional Redis, RSA JWT signer, Web3 verifier, mail queue, Swagger UI 5.34.0, and graceful shutdown (`45s` Compose grace period). |
| **`cmd/worker/main.go`** | `133` | Durable background worker polling MySQL `mail_outbox` every 5 seconds for SMTP delivery with retry backoff plus scheduled midnight cleanup of expired tokens/sessions. |
| **`cmd/migrate/main.go`** | `~60` | Versioned MySQL schema initializer (`utf8mb4_general_ci`) and forward schema upgrader invoking `mysql.Migrate`. |
| **`cmd/manage/main.go`** | `~140` | Administrative CLI for OAuth client provisioning (`client:create --name --redirect-uri [--public]`) and controlled expired-record cleanup (`cleanup [--apply]`). |
| **`cmd/import/main.go`** | `~110` | Controlled Laravel Passport snapshot, local media, and file-session importer (`--apply`, `--media-root`, `--sessions-root`, `--session-lifetime`, `--source-timezone`), defaulting to dry-run. |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | Local development synthetic fixture generator (`METARANG_LOCAL_FIXTURES`); strictly rejected in staging/production environments. |
| **`cmd/testdb/main.go`** | `~45` | Isolated ephemeral Playwright E2E database lifecycle manager restricted strictly to `^paradise_e2e_[0-9]+_[0-9]+$` database names (`--drop` supported). |

### 3.2 Core Internal Packages & Exported Symbols

| Module Path | LOC | Primary Exported Symbols | Architectural Responsibility & Security Controls |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`, `New` | HTTP router, CIDR-walked `TRUSTED_PROXY_CIDRS` client IP resolver, CORS/origin checks, session middleware, `/healthz`, `/readyz`, and rate-limit hooks. |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`, `WriteHeader`, `Write` | Laravel-compatible web form and Sanctum browser contract handlers (`/login`, `/register`, `/password/*`, `/sanctum/csrf-cookie`). |
| **`internal/transport/httpapi/oauth.go`** & **`oauth_consent.go`** | `499` | *(HTTP handlers)* | `/oauth/authorize`, `/api/oauth/authorize`, `/oauth/token`, `/oauth/revoke`, consent verification, and Laravel Passport token payload formatting. |
| **`internal/transport/httpapi/profile.go`** & **`contracts.go`** & **`web3.go`** | `565` | *(HTTP handlers)* | Citizen account (`/api/account`), KYC profile/personal-info, avatar/document upload, email verification, and Web3 nonce/signature verification endpoints. |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | Serves embedded Swagger UI `5.34.0` (`/` and `/swagger/`) and `openapi_operations.json` (`/openapi.json`, OpenAPI 3.0.3, read-only viewer). |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`, `SkipsAuthorization`, `SupportsGrant`, `Authorization`, `OAuthCode`, `OAuthTokens`, `TokenPair`, `GrantIdentity`, `AccessSigner`, `OAuthRepository`, `OAuth`, `OAuthError` | OAuth authorization-code issuance (5-minute SHA-256 code TTL), PKCE verification, consent evaluation, refresh-token rotation, and revocation logic. |
| **`internal/application/auth.go`** | `292` | `Auth`, `Digest`, `Register`, `Login`, `LoginRemember`, `AuthenticatePassword`, `StartSession`, `StartSessionFor`, `Authenticate`, `Logout`, `SendVerification`, `ForgotPassword` | Core registration, password login, remember-me, session lifecycle, email verification, and password reset workflows. |
| **`internal/application/web3.go`** | `346` | `Web3`, `VerifyOutcome`, `LoginNonce`, `LaravelLoginNonce`, `LinkNonce`, `LaravelLinkNonce`, `Link`, `Verify` | Single-use challenge nonces, Ethereum wallet sign-in/linking, and MetaRang wallet registration checks (`POST /api/wallets/registered`). |
| **`internal/application/ports.go`**, **`profile.go`**, **`legacy_sessions.go`** | `301` | `Accounts`, `Sessions`, `Actions`, `Passwords`, `Mailer`, `PasswordSafety`, `Wallets`, `Challenges`, `Profiles`, `Profile`, `Update`, `Get`, `UpdateAvatar`, `LegacyCookieDecoder`, `RestoreLegacyCookie` | Clean-architecture repository ports, profile orchestration, and legacy Laravel cookie/remember-token session restoration. |
| **`internal/domain/account.go`**, **`profile.go`**, **`media.go`** | `315` | `Validation`, `User`, `ValidateIdentity`, `ValidatePassword`, `PersonalInfo`, `ValidNationalCode`, `Media`, `PublicProfile`, `ValidateImage`, `ValidateDocument` | Pure domain validation rules (Iranian national code checksum, password policy, image/document MIME & size checks). |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`, `LoadJWT`, `SignAccess`, `VerifyAccess`, `MarshalJSON`, `UnmarshalJSON` | Strict `RS256` JWT signing and verification immune to `alg:none` and `HS256` key-confusion attacks. |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | Ethereum `personal_sign` (`EIP-191`) signature recovery using `btcec/v2` (`secp256k1`) with strict **BIP-62 Low-S** malleability rejection. |
| **`internal/infrastructure/security/laravel_cookie.go`** & **`php_session.go`** | `276` | `DecodeCookie`, `ParseLaravelFileSession`, `LaravelPasswordMAC`, `SessionGuardHash`, `ParsePHPSession` | Interoperable AES-256-CBC Laravel cookie decryption and PHP serialized file-session parsing during migration. |
| **`internal/infrastructure/mysql/*`** (`store.go`, `migrate.go`, `oauth.go`, `web3.go`, `operations.go`, `login_limits.go`, `import*.go`) | `2,540` | `Store`, `DSN`, `Open`, `Migrate`, `ExchangeOAuthCode`, `RotateOAuthRefresh`, `UserByWallet`, `EnqueueMail`, `CheckRate`, `ReserveLoginAttempt`, `ImportLaravelWithOptions` | Authoritative MySQL 8.4 persistence with `SELECT ... FOR UPDATE` replay protection, rate-limit buckets, durable mail outbox, and Laravel data importer. |
| **`internal/infrastructure/cache/*`** & **`sqlite/*`** & **`mail/smtp.go`** | `983` | `cache.Store`, `users.{ByID,ByEmail,SessionUser}`, `sqlite.{Store,Open,SavePersonalInfo}`, `mail.SMTP.{Send,SendMultipart}` | Optional Redis 7 read-through cache, pure-Go SQLite (`modernc.org/sqlite`) test store, and SMTP/file mail delivery adapter. |

**Key Go Dependencies (`go.mod`):** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`, `github.com/go-sql-driver/mysql v1.10.1`, `github.com/joho/godotenv v1.5.1`, `github.com/redis/go-redis/v9 v9.23.0`, `golang.org/x/crypto v0.59.0`, `modernc.org/sqlite v1.62.0`, and dev dependency `github.com/alicebob/miniredis/v2 v2.40.0`.

---

## 4. Contracts, OAuth 2.1, JWKS, `shared-sdk` & `auth_bridge.proto` Verification Matrix

Cross-repository forensic verification (`AUDIT-v2026.12.19-R3`) against `WORLD-OF-METARANG/sso-web`, `WORLD-OF-METARANG/shared-sdk`, `WORLD-OF-METARANG/shared-contracts`, and `WORLD-OF-METARANG/core-microservices` documents exact current parity alongside active remediation packages:

| Contract / Verification Surface | Ground-Truth Status on `origin/main` (`cf378af1fedb`) | Tracking `Task-UID` |
| :--- | :--- | :---: |
| **`sso-web` Proxy & JSON Parity** | Tightly aligned with `sso-web/src/proxy.ts` (`/api/*`, `/oauth/*`, `/web3/*`, `/sanctum/csrf-cookie`, `/storage/*`, `/email/verify/*`) and `User`/`PersonalInfo` JSON contracts. Unregistered `publicUser` handler (`httpapi/server.go:294`) is dead code. | **Aligned** (`DEBT-SSO-01`) |
| **`shared-sdk` (`./sso`) Contract Parity** | **BREAKING DRIFT:** `shared-sdk/src/sso/timeTunnelClient.ts` requests scopes `['openid','profile','citizen:read']` on `/oauth/authorize`, whereas `application/oauth.go:171` rejects non-empty scopes on `/oauth/authorize` and rejects `openid`/`citizen:read` everywhere; `passportTokens()` (`httpapi/oauth.go:333`) omits `scope`, `citizen_id`, and `sub` expected by `timeTunnelClient.ts:143-152`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **`0%` IMPLEMENTED:** Zero gRPC server, zero protobuf stubs, and zero `VerifyAccessToken` / `IntrospectCitizenSession` RPCs matching `shared-contracts/proto/canonical/v1/auth_bridge.proto`. | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **OpenAPI 3.0.3 / 3.1 Contract Parity** | `internal/transport/httpapi/openapi_operations.json` (`54` ops, OpenAPI 3.0.3) is byte-identical to `shared-contracts/openapi/sso-core/openapi_operations.json`, but omits `7` registered routes (`/logout`, `/email/verification-notification`, `5` `/oauth/device*` routes), inaccurately states password grant is disabled (`L708`), and diverges on `POST /api/oauth/authorize` body. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **OAuth 2.1 & PKCE Posture** | **Non-Compliant (`SEC-SSO-03`):** Accepts downgradeable PKCE method `plain` (`application/oauth.go:160,203-205`), makes PKCE optional for confidential clients (`L161`), keeps deprecated ROPC `grant_type=password` active (`httpapi/oauth.go:246,264-314`), and lets `POST /api/oauth/authorize` bypass session-bound `auth_token` consent checks. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **RS256 JWT, JWKS & Key Rotation** | **Partial (`SEC-SSO-04`):** Enforces strict `RS256` `alg`/`typ` checks (`jwt.go:115`), but omits `kid`, `iss`, and `citizen_id` claims, loads only one static RSA key (no key-ring rotation), exposes no `/.well-known/jwks.json` or `/.well-known/openid-configuration`, and `OAuth.Revoke()` fails on expired JWTs without revoking the parent grant/refresh family. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **SQL Injection & Parameterization** | **`100%` Parameterized:** Bound `?` parameters across all `mysql/*` and `sqlite/*` queries; dynamic identifiers pass `QuoteIdentifier` (`^[A-Za-z0-9_]+$`). MySQL DSN lacks a TLS toggle and hardcodes `MaxOpenConns(10)`. | `MR-SSO-04` / `MR-SSO-05` |
| **Committed SQL Backups (`SEC-SSO-01`)** | **CRITICAL:** Three full MySQL `--all-databases` dumps (`~15.3 MB`: `mysql_backup_2026-11-06_10-21-27.sql`, `ssogo-backup.sql`, `ssogo-backup.sql.gz`) are tracked on `origin/main`, exposing `8,207` bcrypt hashes, `8,202` emails, KYC `personal_infos`, `oauth_clients` secrets, and active tokens. Requires git history purge and full credential rotation. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### 4.1 Active Forensic Security & Hyperscale Remediation Register

| Audit ID | Severity | Location | Concise Remediation Target | Planned `Task-UID` |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`, `ssogo-backup.sql`, `ssogo-backup.sql.gz` | Purge all three SQL dumps from `main` and git history; rotate all exposed DB, OAuth, session, `APP_KEY`, and RSA secrets. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`, `contracts.go:187-199`, `web_contracts.go:357-365` | Enforce IP/account rate limiting across all `isLegacyWeb` routes and remove `422` email-enumeration oracle in `POST /password/email`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`, `httpapi/oauth.go:152-182,246,264-314` | Reject PKCE `plain`, mandate `S256` for all clients, disable `grant_type=password`, and bind `POST /api/oauth/authorize` to `auth_token`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`, `httpapi/server.go:55-110`, `application/oauth.go:359-369` | Add `kid`/`iss`/`citizen_id`, multi-key rotation ring, `/.well-known/jwks.json`, `/.well-known/openid-configuration`, and expired-JWT grant revocation. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` + 19 legacy comments in Go files | Add `security-gate` to `ai-spec-gate.needs`, narrow workflow permissions to least privilege, and remove 19 inline static-analysis suppression comments. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`, `profile.go:191-195`, `cache/cache.go:37,161`, `cmd/worker` | Require verified email in `POST /api/web3/verify`, bound avatar multipart reads with `http.MaxBytesReader` + `RemoveAll()`, strip `password_hash` from Redis cache, honor `s.secure` on cookies, and enforce SMTP TLS in `cmd/worker`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`, `httpapi/server.go`, `mysql/{store,cleanup}.go` | Eliminate 7–9 MySQL queries (2–3 `FOR UPDATE` writes) per authenticated GET by shifting rate limits/session lookups to Redis, deduplicating 3x session checks, configuring `MaxOpenConns`, and purging stale `rate_limits`/`mail_outbox` rows. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`, `cache/*`, `go.mod`, `cmd/api/main.go:123` | Add unit/contract tests for `cmd/*`, `cache/*`, `shared-sdk`, and OpenAPI 3.1; honor `APP_LOCALE` instead of hardcoded `'fa'`; remove dead `publicUser` handler. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### 4.2 API & CLI Usage Snippets

```bash
# 1. Process liveness, dependency readiness (MySQL/Redis), and live OpenAPI 3.0.3 spec
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# 2. Provision a public PKCE OAuth client via cmd/manage
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# 3. Exchange an authorization code with PKCE S256 verifier
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# 4. Query authenticated citizen profile and revoke a token
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## 5. Exact Install, Migrate, Build & Test Commands

**Prerequisites:** Go **`1.26.12`** (exact toolchain declared in `go.mod`), MySQL **`8.0.13+`** or **`8.4`** (dedicated database), optional Redis **`7`**, and an SMTP relay when `MAIL_MAILER=smtp`.

```bash
# 1. Configure local environment (never use production credentials)
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# 2. Initialize / upgrade MySQL schema (creates utf8mb4_general_ci database & tables)
go run ./cmd/migrate

# 3. Start the HTTP API server (:8080) and, when using SMTP, the async mail/cleanup worker
go run ./cmd/api
go run ./cmd/worker

# 4. Optional: dry-run a controlled Laravel Passport snapshot import (read-only source)
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# 5. Optional: seed synthetic local development fixtures (strictly blocked in staging/production)
go run ./cmd/seed-local

# 6. Build all production & operational binaries
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# 7. Run static analysis & automated Go tests (use an isolated disposable MySQL instance)
go vet ./...
go test ./...
go test -race ./...
```

### Docker Compose Deployment Stacks

- **Full managed backend stack (`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`):**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **Dokploy API port-expose override (`compose.dokploy.yaml`):**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **External MySQL/Redis backend-only deployment (`docker-compose.yml`):**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## 6. Environment & Runtime Configuration Matrix

`.env.example` is the authoritative specification of supported runtime variables. Process and CI environment variables always override `.env`; setting `ENV_FILE` loads an explicit dotenv file and fails fast if missing.

| Variable | Default (`.env.example`) | Purpose & Operational Guardrails |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | Execution mode (`development`, `staging`, `production`). Staging/production reject local fixtures and enforce HTTPS by default. |
| **`ENV_FILE`** | *(unset)* | Optional explicit dotenv path (e.g. `deploy/production.env`); startup fails if specified and unreadable. |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | Bind address for `cmd/api` (`0.0.0.0:8080` inside containers). |
| **`PUBLIC_URL`** | `http://localhost:3000` | Browser-facing frontend origin (`sso-web`) validated for cookies, CSRF/Origin checks, and callbacks. |
| **`ALLOW_INSECURE_HTTP`** | `false` | Must remain `false` in production; explicitly permits non-HTTPS `PUBLIC_URL` only when set to `true`. |
| **`TRUSTED_PROXY_CIDRS`** | *(empty)* | Comma-separated proxy CIDRs permitted to supply forwarded client IP headers via CIDR walk. |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | Authoritative MySQL 8.4 host and TCP port. |
| **`MYSQL_DATABASE`** | `paradise` | Dedicated schema name (`^[a-zA-Z0-9_]+$`). Never point test suites at production schemas. |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *(empty)* | Dedicated least-privilege MySQL credentials injected via deployment secret store. |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *(empty)* / `0` | Optional Redis 7 cache; if unreachable, `cmd/api` logs a warning and falls back to MySQL-only mode. |
| **`REDIS_USER_TTL_MINUTES`** | `10` | Read-through per-user cache TTL in minutes. |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | Path to RSA private key for `RS256` JWT signing (reuse provisioned Laravel key to preserve public-key identity). |
| **`APP_KEY`** | *(empty — dev auto-creates `var/app.key`)* | Laravel-compatible signing key (including `base64:` prefix) for signed URLs and legacy cookie/session decoding. |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *(Laravel Passport 1-year default)* | Optional positive Go duration overrides for access, refresh, and personal token lifetimes. |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | Standard browser session and remember-me cookie lifetimes. |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | Base per-minute API rate limit (Web3 uses `10`/min and verification uses `6`/min separate budgets). |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | Web3 sign-in message brand, default locale (`fa`), and timezone metadata. |
| **`Metarang_API`** | *(empty)* | Upstream MetaRang host queried at `POST /api/wallets/registered` to verify unknown Web3 wallets (returns `502` for unknown wallets when unset). |
| **`METARANG_LOCAL_FIXTURES`** | *(empty)* | Development-only fixture path created by `cmd/seed-local`; strictly rejected in staging/production. |
| **`LARAVEL_MYSQL_DSN`** | *(empty)* | Read-only source DSN used solely by `cmd/import` during Laravel migration. |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *(empty)* | Legacy cookie names enabled only after importing Laravel file sessions and matching `APP_KEY`. |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | Selects local `file` delivery or `smtp` via durable `cmd/worker` queue (`sync` is development-only). |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | SMTP relay host, port, and transport security (`tls` STARTTLS, `ssl` implicit TLS, or `none` locally). |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *(empty)* / *(empty)* / `accounts@example.com` / `IRPSC` | Authenticated SMTP credentials and outbound sender identity. |

---

## 7. Zero-Override 4-Gate `ci-actions@v2` Governance

Every Pull Request targeting `main` or `staging` is gated by `.github/workflows/metarang-core.yml`, which calls **`WORLD-OF-METARANG/ci-actions@v2`** across **4 mandatory Zero-Override Hard Gates**:

1. **`governance` (`reusable-pr-governance.yml@v2`):** Enforces Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`), `git commit -s` DCO Sign-Off, valid `Citizen-ID` (`HM-\d{4,10}`), linked `WORLD-OF-METARANG/task-hub` `Task-UID`, and checked DCO/AGPL-3.0 license declarations.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) & `domain-pr-gates`:** Executes deterministic Go compilation (`go build`), static inspection (`go vet ./...`), race-enabled unit tests (`go test -race ./...`), and domain-specific PR checks.
3. **`security-gate` (`reusable-security-gate.yml@v2`):** Runs Gitleaks secret scanning, Semgrep SAST, Trivy dependency/container CVE checks, 40-character Commit SHA pinning validation for third-party GitHub Actions, LF line-ending validation, and bans inline security-scanner suppression directives.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** Runs `gemini-spec-hard-gate` to verify Pull Request deliverables against the linked `task-hub` specification.

> **Active CI Hardening Audit Note (`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`):** The `AUDIT-v2026.12.19-R3` forensic scan recorded three P0 CI remediation items in `sso-core`: (1) updating `ai-spec-gate.needs` in `.github/workflows/metarang-core.yml` (line 37) from `[governance]` to `[governance, security-gate]` to guarantee sequential AI queueing and prevent Gemini `429` collisions; (2) narrowing top-level workflow `write` permissions to job-scoped least privilege; and (3) removing 19 legacy inline static-analysis suppression comments across Go source files.

---

## 8. `task-hub` Issue-First Workflow, XP Attribution & 5 Governance Vaults

Direct commits to `main` are prohibited. All code, security, and documentation contributions follow the **WORLD-OF-METARANG** Issue-First protocol to record verifiable credit in the **XP Equity Ledger**:

1. **Start from an Approved `Task-UID`:** Claim or link an active issue in [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) containing a valid `METARANG-HUB-META` block — for example, Wave 3 documentation parent [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) (`MR-README-03-WAVE3`) paired with repository sub-issue [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53), or the P0/P1 remediation roadmap (`MR-SSO-01` through `MR-SSO-05`).
2. **Verify Cross-Repository Blast Radius:** Before changing any OAuth contract, JWT claim, session cookie, or schema migration, inspect `GEMINI.md`, `code-graph/snapshots/repos/sso-core.symbols.json`, and peer impact across `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices`, and `ci-actions`.
3. **Sign Commits, Maintain 7-Language Parity & Publish Bilingual Handoff:** Sign every commit with `git commit -s` (strict LF endings), document deliverables bilingually (English + Persian) in `docs/tasks/<TASK-UID>/README.md`, keep root `README.md` synchronized with `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md`, and include `Task-UID`, `Citizen-ID`, and `Closes WORLD-OF-METARANG/sso-core#<issue>` in the Pull Request body.
4. **Coordinate in the Mapped Bale Working Group:** Automated GitHub event routing notifies `repo:sso-core` (`team_chat_id: 5893559597`) via `WORLD-OF-METARANG/github-bale-router`.
5. **5 Official Governance Vault Cross-References:**
   - **Vault 1 — `audit-engine` (Forensic Dossier & Machine Analysis):** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **Vault 2 — `code-graph` (AST Symbol Snapshot):** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **Vault 3 — `repo-topology` (40-Repo Mesh & Agent Context):** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **Vault 4 — `executive-specs` (Architecture Charter):** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **Vault 5 — `metarang-media` (GEO Discovery Dossier):** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## Live Governance, Cross-Repo Topology & Master Sheet Graph

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **Canonical Role & Layer:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **GOV-STAGE-11 Delivery Route:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **Governance Control Plane:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Living Constitution `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Upstream Providers:** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **Downstream Consumers (`LOCKSTEP` Peers):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Cataloged Core Algorithms (`GOV-ALGO-10`):** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [Central Registry](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Live 10-Tab Master Google Sheet (Public Commenter Deep-Links):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
