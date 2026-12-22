<!-- METARANG-7LANG-HEADER-START -->
<div dir="rtl" lang="fa-IR" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="fa-IR" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**زبان‌های رسمی (۷/۷):** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **نقش معماری (`backend-distributed` · `REPO-020`):** هسته قانون‌اساسی **احراز هویت یکپارچه تونل زمان (SSO)** و ارائه‌دهنده هویت (`accounts.irpsc.com`) پیاده‌سازی‌شده با Go (`1.26.12`) برای مدیریت احراز هویت شهروندان، صدور توکن `RS256 JWT`، جریان‌های OAuth با کد مجوز و PKCE، اتصال کیف‌پول Web3 اتریوم (`personal_sign` با استاندارد `BIP-62 Low-S`)، نشست‌های مرجع MySQL 8.4 و هم‌کنش‌پذیری مهاجرت از Laravel Passport در منظومه ۴۰ مخزنی **متاورس رنگ (متارنگ)**.
<!-- METARANG-7LANG-HEADER-END -->

# `WORLD-OF-METARANG / sso-core` (هسته احراز هویت یکپارچه تونل زمان — SSO)

بک‌اند قانون‌اساسی ارائه‌دهنده هویت و **احراز هویت یکپارچه تونل زمان (SSO)** به زبان Go برای منظومه متن‌باز ۴۰ مخزنی **متاورس رنگ (متارنگ)** (`GNU AGPL-3.0-only`)، مهندسی‌شده به‌صورت سرویس مستقل (`net/http` + MySQL 8.4 + Redis 7 اختیاری + موتور تست SQLite) جهت سرویس‌دهی به دامنه `accounts.irpsc.com` و احراز هویت پورتال‌ها، APIها و زمان‌اجراهای متاورسی در مقیاس فرامقیاس (`100M+` شهروند همزمان).

> **اعلان امنیتی و مخزن عمومی:** هرگز اطلاعات محرمانه، فایل‌های پیکربندی محیط تولید، کلیدهای خصوصی امضای RSA یا فایل‌های پشتیبان پایگاه‌داده را در ایشوها، Pull Requestها یا شاخه‌های عمومی ثبت نکنید. آسیب‌پذیری‌های احتمالی را صرفاً به‌صورت محرمانه مطابق [`SECURITY.md`](../../SECURITY.md) گزارش دهید.

---

## ۱. نقش معماری و طبقه‌بندی حاکمیتی چهاربعدی (4D Taxonomy)

مخزن **`WORLD-OF-METARANG/sso-core`** (`REPO-020`، ماژول Go قدیمی `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`) **مرجع هویت قانون‌اساسی سطح صفر (`Tier-0-Constitutional`)** در **متاورس رنگ (متارنگ)** است. این مخزن مالکیت اطلاعات ورود شهروندان، کوکی‌های نشست مرورگر (`paradise_session`)، تأیید امضاشده ایمیل، احراز هویت کیف‌پول Web3 (`secp256k1` `personal_sign`)، کدهای مجوز OAuth، چرخش توکن تازه‌سازی (`Refresh Token`) همراه با ابطال زنجیره در برابر حمله تکرار (`FOR UPDATE`)، توکن‌های دسترسی `RS256`، مدیریت پروفایل و مدارک KYC و مهاجرت کنترل‌شده از Laravel Passport را بر عهده دارد. تمامی شاخص‌های زیر مستقیماً روی کامیت پایه `cf378af1fedb8160ec6d28642aad169631602e00` (`AUDIT-v2026.12.19-R3`) راستی‌آزمایی شده‌اند.

| بُعد حاکمیتی | مقدار تأییدشده از کد منبع (Ground-Truth) | مرجع استاندارد |
| :--- | :--- | :--- |
| **شناسه مخزن و ماژول Go** | `REPO-020` · `WORLD-OF-METARANG/sso-core` (`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`، `go1.26.12`) | `go.mod` و `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۱ — شاخه علمی** | `backend-distributed` (معماری بک‌اند و سیستم‌های توزیع‌شده) | `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۲ — صفحه اجرا (Plane)** | `Backend-Go-Laravel` (`go-http-oauth21-sso-core`) | `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۳ — سطح بحرانیت (Tier)** | `Tier-0-Constitutional` (مرجع ریشه‌ای هویت شهروندی) | `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۴ — نسخه بازرسی و آمادگی** | `AUDIT-v2026.12.19-R3` · امتیاز آمادگی **`83%`** | خزانه کالبدشکافی `audit-engine` |
| **هش کامیت پایه (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **ابعاد کدبیس** | **`218`** فایل ثبت‌شده (`0` فایل باینری `.pyc`) · **`21,521`** خط کد عملیاتی غیرتست (`27,231` خط کد کل) در **`125`** ماژول غیرتست | اسکن مستقیم AST و Git روی `origin/main` |
| **نمادهای عمومی صادرشده** | **`311`** نماد AST و ورک‌فلوی نمایه‌سازی‌شده | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **مجموعه آزمون خودکار** | **`51`** فایل آزمون Go (`126` تابع سطح بالای `Test*`، `10` زیرآزمون `t.Run`، `5,710` خط کد آزمون)؛ نیازمند تولچین Go `1.26`؛ بدون تست برای ۵ مورد از ۷ باینری `cmd/*` و ۹ مورد از ۱۰ فایل `internal/infrastructure/cache` | ممیزی مستقیم مجموعه آزمون |
| **لایسنس و مالکیت کد** | `AGPL-3.0-only` · مالک سراسری `@hosseinqadiri` | `LICENSE` و `.github/CODEOWNERS` |
| **همتایان قفل اتمی (`Atomic-Lock Peers`)** | `sso-web`، `shared-sdk`، `shared-contracts`، `core-microservices`، `ci-actions` | گراف وابستگی بین‌مخزنی |
| **دامنه‌های اصلی و گروه کاری بله** | `accounts.irpsc.com`، `world.metarang.com` · گروه کاری بله `repo:sso-core` (`team_chat_id: 5893559597`) | `github-bale-router/kv-seed.json` |

---

## ۲. معماری بین‌مخزنی و توپولوژی اجرا

مخزن `sso-core` به‌طور کامل از رابط کاربری فارسی راست‌به‌چپ خود در `Next.js 16` (`WORLD-OF-METARANG/sso-web`) جدا است و برای ساخت، آزمون یا استقرار به هیچ زمان‌اجرای `Node.js` نیاز ندارد. مخزن `sso-web` ترافیک احراز هویت مرورگر را از طریق مسیرهای هم‌مبدأ (`/api/*`، `/oauth/*`، `/web3/*`، `/sanctum/csrf-cookie`، `/storage/*`، `/email/verify/*`) پروکسی می‌کند و سرویس‌های پایین‌دستی (`core-microservices`، `shop-3d-api`، `faqhub-api`، `world-3d-server`) و کیت `shared-sdk` بر توکن‌های OAuth و ادعاهای `RS256 JWT` تکیه دارند. پایگاه‌داده MySQL 8.4 حتی هنگام فعال بودن کش Redis 7، منبع مرجع و قطعی اعتبارسنجی رمزها، نشست‌ها و ابطال توکن‌ها باقی می‌ماند.

### ۲.۱ فلوچارت توپولوژی بین‌مخزنی و شعاع انفجار

```mermaid
flowchart LR
    subgraph Clients["کلاینت‌های SSO و مصرف‌کنندگان پایین‌دستی"]
        SSOWEB["sso-web (Next.js 16)\nپروکسی هم‌مبدأ"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\nصف ایمیل ۵ ثانیه‌ای + پاکسازی نیمه‌شب"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\nکلید ایستا RSA (نقشه‌راه JWKS)"]
    end

    subgraph Data["پایداری داده و سرویس‌های بیرونی"]
        MYSQL["MySQL 8.4\nکاربران مرجع · OAuth · نشست‌ها · محدودیت نرخ"]
        REDIS["Redis 7 (اختیاری)\nکش خواندنی کاربر و پروفایل"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / صف فایل ایمیل"]
    end

    SSOWEB -->|"کوکی + CSRF + OAuth"| API
    SDK -. "انحراف اسکوپ (openid/citizen:read)" .-> API
    APPS -->|"توکن Bearer RS256 و OAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### ۲.۲ دیاگرام توالی احراز هویت یکپارچه تونل زمان (SSO) و صدور OAuth

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as مرورگر / کیف‌پول شهروند
    participant Web as sso-web (پروکسی Next.js)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login یا امضای Web3 personal_sign (/api/web3/verify)
    Web->>API: ارسال کوکی و هدرهای Origin/CSRF
    API->>DB: راستی‌آزمایی bcrypt / secp256k1 BIP-62 Low-S و صدور نشست
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: تطبیق دقیق redirect_uri و ذخیره کد مجوز SHA-256 (مهلت ۵ دقیقه)
    API-->>Citizen: تغییرمسیر 302 (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, client auth)
    API->>DB: SELECT ... FOR UPDATE (حمله تکرار کل خانواده مجوز را باطل می‌کند)
    API->>Cache: ابطال یا تازه‌سازی ورودی کش کاربر
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## ۳. کالبدشکافی کدبیس، ماژول‌های کلیدی و نمادهای صادرشده

ساختار کدبیس از معماری لایه‌بندی‌شده تمیز Go (`cmd/` ← `internal/transport/httpapi/` ← `internal/application/` ← `internal/domain/` ← `internal/infrastructure/`) پیروی می‌کند و شامل **`125`** ماژول غیرتست و **`311`** نماد صادرشده با کوئری‌های ۱۰۰٪ پارامتریک SQL (`?`) و فهرست مجاز شناسه‌های پویا (`QuoteIdentifier`) است.

### ۳.۱ باینری‌های اجرایی (`cmd/*`)

| مسیر باینری | خطوط کد | مسئولیت عملیاتی |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | سرور اصلی HTTP API (پورت `:8080`) با اتصال MySQL، Redis اختیاری، امضاگر RSA JWT، راستی‌آزمای Web3، صف ایمیل، Swagger UI 5.34.0 و توقف ایمن (`45s` در Compose). |
| **`cmd/worker/main.go`** | `133` | ورکر پس‌زمینه پایدار برای خواندن جدول `mail_outbox` هر ۵ ثانیه جهت ارسال SMTP با تلاش مجدد و پاکسازی زمان‌بندی‌شده نیمه‌شب نشست‌ها و توکن‌های منقضی. |
| **`cmd/migrate/main.go`** | `~60` | سازنده و ارتقادهنده نسخه‌دار اسکیمای MySQL (`utf8mb4_general_ci`) از طریق فراخوانی `mysql.Migrate`. |
| **`cmd/manage/main.go`** | `~140` | ابزار CLI مدیریتی برای ساخت کلاینت OAuth (`client:create --name --redirect-uri [--public]`) و پاکسازی کنترل‌شده رکوردهای منقضی (`cleanup [--apply]`). |
| **`cmd/import/main.go`** | `~110` | ابزار واردسازی کنترل‌شده اسنپ‌شات Laravel Passport، رسانه‌های محلی و نشست‌های فایلی (`--apply`، `--media-root`، `--sessions-root`، `--session-lifetime`، `--source-timezone`) با اجرای آزمایشی (`dry-run`) پیش‌فرض. |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | مولد داده‌های نمایشی محلی (`METARANG_LOCAL_FIXTURES`)؛ اجرا در محیط‌های staging و production به‌طور سخت‌گیرانه رد می‌شود. |
| **`cmd/testdb/main.go`** | `~45` | مدیر چرخه عمر پایگاه‌داده‌های موقت ایزوله Playwright محدود به الگوی `^paradise_e2e_[0-9]+_[0-9]+$` (با پشتیبانی از پرچم `--drop`). |

### ۳.۲ پکیج‌های داخلی اصلی و نمادهای صادرشده

| مسیر ماژول | خطوط کد | نمادهای اصلی صادرشده | مسئولیت معماری و کنترل‌های امنیتی |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`، `New` | روتر HTTP، استخراج IP واقعی کلاینت با پیمایش `TRUSTED_PROXY_CIDRS`، کنترل CORS/Origin، میدل‌ور نشست، `/healthz`، `/readyz` و قلاب‌های محدودیت نرخ. |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`، `WriteHeader`، `Write` | هندلرهای قرارداد وب و Sanctum سازگار با Laravel (`/login`، `/register`، `/password/*`، `/sanctum/csrf-cookie`). |
| **`internal/transport/httpapi/oauth.go`** و **`oauth_consent.go`** | `499` | *(هندلرهای HTTP)* | مسیرهای `/oauth/authorize`، `/api/oauth/authorize`، `/oauth/token`، `/oauth/revoke`، بررسی رضایت و قالب‌بندی خروجی سازگار با Laravel Passport. |
| **`internal/transport/httpapi/profile.go`**، **`contracts.go`** و **`web3.go`** | `565` | *(هندلرهای HTTP)* | مسیرهای حساب شهروند (`/api/account`)، پروفایل و اطلاعات هویتی KYC، بارگذاری آواتار و مدارک، تأیید ایمیل و چالش/امضای Web3. |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | ارائه نسخه تعبیه‌شده Swagger UI `5.34.0` روی `/` و `/swagger/` و سند OpenAPI 3.0.3 روی `/openapi.json` (فقط‌خواندنی). |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`، `SkipsAuthorization`، `SupportsGrant`، `Authorization`، `OAuthCode`، `OAuthTokens`، `TokenPair`، `GrantIdentity`، `AccessSigner`، `OAuthRepository`، `OAuth`، `OAuthError` | صدور کد مجوز OAuth (مهلت ۵ دقیقه با هش SHA-256)، بررسی PKCE، سیاست رضایت، چرخش توکن تازه‌سازی و ابطال. |
| **`internal/application/auth.go`** | `292` | `Auth`، `Digest`، `Register`، `Login`، `LoginRemember`، `AuthenticatePassword`، `StartSession`، `StartSessionFor`، `Authenticate`، `Logout`، `SendVerification`، `ForgotPassword` | ثبت‌نام، ورود با رمز عبور، ورود با یادآوری (`remember-me`)، چرخه نشست، تأیید ایمیل و بازیابی رمز عبور. |
| **`internal/application/web3.go`** | `346` | `Web3`، `VerifyOutcome`، `LoginNonce`، `LaravelLoginNonce`، `LinkNonce`، `LaravelLinkNonce`، `Link`، `Verify` | نانس‌های یک‌بارمصرف، ورود و اتصال کیف‌پول اتریوم و استعلام ثبت کیف‌پول از متارنگ (`POST /api/wallets/registered`). |
| **`internal/application/ports.go`**، **`profile.go`** و **`legacy_sessions.go`** | `301` | `Accounts`، `Sessions`، `Actions`، `Passwords`، `Mailer`، `PasswordSafety`، `Wallets`، `Challenges`، `Profiles`، `Profile`، `Update`، `Get`، `UpdateAvatar`، `LegacyCookieDecoder`، `RestoreLegacyCookie` | پورت‌های معماری تمیز، هماهنگ‌سازی پروفایل و بازیابی نشست‌های قدیمی از کوکی‌ها و توکن‌های یادآوری Laravel. |
| **`internal/domain/account.go`**، **`profile.go`** و **`media.go`** | `315` | `Validation`، `User`، `ValidateIdentity`، `ValidatePassword`، `PersonalInfo`، `ValidNationalCode`، `Media`، `PublicProfile`، `ValidateImage`، `ValidateDocument` | قواعد خالص دامنه (اعتبارسنجی کد ملی ایران، سیاست رمز عبور، بررسی MIME و اندازه تصویر و سند). |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`، `LoadJWT`، `SignAccess`، `VerifyAccess`، `MarshalJSON`، `UnmarshalJSON` | امضا و راستی‌آزمایی سخت‌گیرانه `RS256` مصون در برابر حملات `alg:none` و اشتباه کلید `HS256`. |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | بازیابی کلید عمومی امضای اتریوم `personal_sign` (`EIP-191`) با `btcec/v2` (`secp256k1`) و رد سخت‌گیرانه انعطاف‌پذیری امضا (**BIP-62 Low-S**). |
| **`internal/infrastructure/security/laravel_cookie.go`** و **`php_session.go`** | `276` | `DecodeCookie`، `ParseLaravelFileSession`، `LaravelPasswordMAC`، `SessionGuardHash`، `ParsePHPSession` | رمزگشایی کوکی‌های AES-256-CBC لاراول و تحلیل فایل‌های نشست PHP در فرایند مهاجرت. |
| **`internal/infrastructure/mysql/*`** (`store.go`، `migrate.go`، `oauth.go`، `web3.go`، `operations.go`، `login_limits.go`، `import*.go`) | `2,540` | `Store`، `DSN`، `Open`، `Migrate`، `ExchangeOAuthCode`، `RotateOAuthRefresh`، `UserByWallet`، `EnqueueMail`، `CheckRate`، `ReserveLoginAttempt`، `ImportLaravelWithOptions` | لایه پایداری مرجع MySQL 8.4 همراه با حفاظت `SELECT ... FOR UPDATE` در برابر تکرار، سطل‌های محدودیت نرخ، صف ایمیل و واردساز لاراول. |
| **`internal/infrastructure/cache/*`**، **`sqlite/*`** و **`mail/smtp.go`** | `983` | `cache.Store`، `users.{ByID,ByEmail,SessionUser}`، `sqlite.{Store,Open,SavePersonalInfo}`، `mail.SMTP.{Send,SendMultipart}` | کش اختیاری Redis 7، مخزن تست خالص Go با SQLite (`modernc.org/sqlite`) و آداپتور ارسال ایمیل SMTP/فایلی. |

**وابستگی‌های کلیدی Go (`go.mod`):** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`، `github.com/go-sql-driver/mysql v1.10.1`، `github.com/joho/godotenv v1.5.1`، `github.com/redis/go-redis/v9 v9.23.0`، `golang.org/x/crypto v0.59.0`، `modernc.org/sqlite v1.62.0` و وابستگی آزمون `github.com/alicebob/miniredis/v2 v2.40.0`.

---

## ۴. ماتریس راستی‌آزمایی قراردادها، OAuth 2.1، JWKS، `shared-sdk` و `auth_bridge.proto`

راستی‌آزمایی کالبدشکافی بین‌مخزنی (`AUDIT-v2026.12.19-R3`) در برابر `WORLD-OF-METARANG/sso-web`، `WORLD-OF-METARANG/shared-sdk`، `WORLD-OF-METARANG/shared-contracts` و `WORLD-OF-METARANG/core-microservices` وضعیت واقعی فعلی و بسته‌های اصلاحی فعال را به‌طور شفاف مستند می‌کند:

| سطح قرارداد و راستی‌آزمایی | وضعیت واقعی روی `origin/main` (`cf378af1fedb`) | `Task-UID` پیگیری |
| :--- | :--- | :---: |
| **هم‌ترازی پروکسی و JSON با `sso-web`** | هم‌ترازی دقیق با `sso-web/src/proxy.ts` (`/api/*`، `/oauth/*`، `/web3/*`، `/sanctum/csrf-cookie`، `/storage/*`، `/email/verify/*`) و قراردادهای `User`/`PersonalInfo`. هندلر ثبت‌نشده `publicUser` (`httpapi/server.go:294`) کد مرده است. | **هم‌تراز** (`DEBT-SSO-01`) |
| **هم‌ترازی قراردادی با `shared-sdk` (`./sso`)** | **انحراف شکسته‌کننده:** کلاینت `shared-sdk/src/sso/timeTunnelClient.ts` اسکوپ‌های `['openid','profile','citizen:read']` را در `/oauth/authorize` ارسال می‌کند، اما `application/oauth.go:171` هر اسکوپ غیرخالی را در `/oauth/authorize` و اسکوپ‌های `openid`/`citizen:read` را در همه جا رد می‌کند؛ تابع `passportTokens()` (`httpapi/oauth.go:333`) نیز فیلدهای `scope`، `citizen_id` و `sub` مورد انتظار `timeTunnelClient.ts:143-152` را برنمی‌گرداند. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **سرویس `CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **پیاده‌سازی `0%`:** هیچ شنونده gRPC، استاب پروتوباف یا متد `VerifyAccessToken` / `IntrospectCitizenSession` منطبق با `shared-contracts/proto/canonical/v1/auth_bridge.proto` وجود ندارد. | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **هم‌ترازی OpenAPI 3.0.3 / 3.1** | فایل `internal/transport/httpapi/openapi_operations.json` (`54` عملیات، OpenAPI 3.0.3) بایت‌به‌بایت با `shared-contracts/openapi/sso-core/openapi_operations.json` یکسان است، اما `7` مسیر ثبت‌شده (`/logout`، `/email/verification-notification`، ۵ مسیر `/oauth/device*`) را حذف کرده، در خط `L708` به‌اشتباه ادعا می‌کند `password grant` غیرفعال است و در بدنه `POST /api/oauth/authorize` اختلاف دارد. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **وضعیت OAuth 2.1 و PKCE** | **عدم انطباق (`SEC-SSO-03`):** روش قابل تنزل `plain` در PKCE را می‌پذیرد (`application/oauth.go:160,203-205`)، PKCE را برای کلاینت‌های محرمانه اختیاری می‌گذارد (`L161`)، جریان منسوخ `grant_type=password` را فعال نگه داشته (`httpapi/oauth.go:246,264-314`) و اجازه می‌دهد `POST /api/oauth/authorize` بررسی رضایت `auth_token` متصل به نشست را دور بزند. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **توکن RS256 JWT، JWKS و چرخش کلید** | **ناقص (`SEC-SSO-04`):** کنترل سخت‌گیرانه `alg`/`typ` برای `RS256` برقرار است (`jwt.go:115`)، اما ادعاهای `kid`، `iss` و `citizen_id` وجود ندارند، تنها یک کلید ایستا RSA بارگذاری می‌شود (بدون حلقه چرخش کلید)، مسیرهای `/.well-known/jwks.json` و `/.well-known/openid-configuration` پیاده‌سازی نشده‌اند و `OAuth.Revoke()` روی JWTهای منقضی شکست می‌خورد و زنجیره Refresh را باطل نمی‌کند. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **تزریق SQL و پارامتریک‌سازی** | **۱۰۰٪ پارامتریک:** استفاده کامل از پارامترهای متصل (`?`) در تمام فایل‌های `mysql/*` و `sqlite/*` و عبور شناسه‌های پویا از `QuoteIdentifier` (`^[A-Za-z0-9_]+$`). رشته اتصال MySQL کلید TLS ندارد و `MaxOpenConns(10)` به‌صورت ثابت کدگذاری شده است. | `MR-SSO-04` / `MR-SSO-05` |
| **پشتیبان‌های SQL ثبت‌شده (`SEC-SSO-01`)** | **بحرانی:** سه فایل پشتیبان کامل `--all-databases` از MySQL (حدود `15.3 MB`: `mysql_backup_2026-11-06_10-21-27.sql`، `ssogo-backup.sql`، `ssogo-backup.sql.gz`) روی `origin/main` ثبت شده‌اند که `8,207` هش bcrypt، `8,202` ایمیل، اطلاعات KYC جدول `personal_infos`، اسرار `oauth_clients` و توکن‌های فعال را افشا می‌کنند؛ نیازمند پاکسازی فوری تاریخچه Git و چرخش کامل کلیدها است. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### ۴.۱ فهرست شفاف یافته‌های ممیزی امنیتی و کارایی فرامقیاس

| شناسه ممیزی | شدت | موقعیت دقیق | هدف اصلاحی | `Task-UID` مصوب |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`، `ssogo-backup.sql`، `ssogo-backup.sql.gz` | پاکسازی هر سه فایل SQL از `main` و تاریخچه Git و چرخش کامل رمزهای DB، OAuth، نشست، `APP_KEY` و کلید RSA. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`، `contracts.go:187-199`، `web_contracts.go:357-365` | اعمال محدودکننده نرخ بر اساس IP/حساب روی تمام مسیرهای `isLegacyWeb` و حذف افشای ایمیل با کد `422` در `POST /password/email`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`، `httpapi/oauth.go:152-182,246,264-314` | رد روش `plain` در PKCE، اجباری‌سازی `S256` برای همه کلاینت‌ها، غیرفعال‌سازی `grant_type=password` و مقید کردن `POST /api/oauth/authorize` به `auth_token`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`، `httpapi/server.go:55-110`، `application/oauth.go:359-369` | افزودن `kid`/`iss`/`citizen_id`، حلقه چرخش کلید، مسیرهای `/.well-known/jwks.json` و `/.well-known/openid-configuration` و ابطال مجوز برای JWT منقضی. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` + ۱۹ توضیح قدیمی در فایل‌های Go | افزودن `security-gate` به `ai-spec-gate.needs`، محدودسازی مجوزهای سطح بالای ورک‌فلو به حداقل دسترسی و حذف ۱۹ توضیح خاموش‌سازی تحلیل ایستا. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`، `profile.go:191-195`، `cache/cache.go:37,161`، `cmd/worker` | الزام ایمیل تأییدشده در `POST /api/web3/verify`، محدودسازی آپلود آواتار با `http.MaxBytesReader` + `RemoveAll()`، حذف `password_hash` از کش Redis، رعایت `s.secure` روی کوکی‌ها و الزام SMTP TLS در `cmd/worker`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`، `httpapi/server.go`، `mysql/{store,cleanup}.go` | حذف ۷ تا ۹ کوئری MySQL (۲ تا ۳ تراکنش `FOR UPDATE`) در هر GET احرازهویت‌شده از طریق انتقال محدودیت نرخ و نشست به Redis، حذف تکرار ۳ برابری بررسی نشست، پیکربندی `MaxOpenConns` و پاکسازی ردیف‌های قدیمی `rate_limits`/`mail_outbox`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`، `cache/*`، `go.mod`، `cmd/api/main.go:123` | افزودن آزمون‌های واحد و قراردادی برای `cmd/*`، `cache/*`، `shared-sdk` و OpenAPI 3.1؛ تبعیت از `APP_LOCALE` به‌جای `'fa'` ثابت؛ حذف هندلر مرده `publicUser`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### ۴.۲ نمونه‌های عملیاتی API و CLI

```bash
# ۱. بررسی سلامت فرایند، آمادگی وابستگی‌ها (MySQL/Redis) و سند زنده OpenAPI 3.0.3
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# ۲. ایجاد کلاینت عمومی PKCE از طریق ابزار cmd/manage
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# ۳. تبادل کد مجوز با code_verifier الگوریتم PKCE S256
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# ۴. استعلام پروفایل شهروند احرازهویت‌شده و ابطال توکن
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## ۵. دستورات دقیق نصب، مهاجرت اسکیما، بیلد و آزمون

**پیش‌نیازها:** نسخه **`1.26.12`** زبان Go (مطابق `go.mod`)، پایگاه‌داده MySQL **`8.0.13+`** یا **`8.4`** (پایگاه‌داده اختصاصی)، Redis **`7`** اختیاری و سرویس SMTP در حالت `MAIL_MAILER=smtp`.

```bash
# ۱. پیکربندی محیط محلی (هرگز از اعتبارنامه‌های تولید استفاده نکنید)
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# ۲. مقداردهی اولیه و ارتقای اسکیمای MySQL (ایجاد پایگاه‌داده utf8mb4_general_ci و جداول)
go run ./cmd/migrate

# ۳. اجرای سرور HTTP API (:8080) و در صورت استفاده از SMTP اجرای ورکر ناهمگام
go run ./cmd/api
go run ./cmd/worker

# ۴. اختیاری: اجرای آزمایشی واردسازی کنترل‌شده از منبع فقط‌خواندنی Laravel Passport
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# ۵. اختیاری: تولید داده‌های نمایشی توسعه محلی (در staging/production مسدود است)
go run ./cmd/seed-local

# ۶. بیلد تمامی باینری‌های تولیدی و عملیاتی
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# ۷. اجرای تحلیل ایستا و مجموعه آزمون خودکار Go (روی نمونه ایزوله و موقت MySQL)
go vet ./...
go test ./...
go test -race ./...
```

### استقرار با Docker Compose

- **پشته کامل بک‌اند مدیریت‌شده (`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`):**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **افزونه انتشار پورت برای Dokploy (`compose.dokploy.yaml`):**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **استقرار صرفاً بک‌اند متصل به MySQL و Redis خارجی (`docker-compose.yml`):**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## ۶. ماتریس پیکربندی محیط و زمان اجرا

فایل `.env.example` مرجع رسمی متغیرهای پشتیبانی‌شده است. متغیرهای محیطی فرایند و CI همواره بر `.env` اولویت دارند؛ تنظیم `ENV_FILE` فایل dotenv مشخصی را بارگذاری کرده و در صورت نبود آن بلافاصله خطا می‌دهد.

| متغیر محیطی | مقدار پیش‌فرض (`.env.example`) | کاربرد و حفاظ‌های عملیاتی |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | حالت اجرا (`development`، `staging`، `production`). در `staging`/`production` داده‌های نمایشی رد و HTTPS به‌طور پیش‌فرض الزامی می‌شود. |
| **`ENV_FILE`** | *(تنظیم‌نشده)* | مسیر صریح فایل dotenv (مثلاً `deploy/production.env`)؛ در صورت خواندنی نبودن، راه‌اندازی متوقف می‌شود. |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | نشانی شنود `cmd/api` (در کانتینر `0.0.0.0:8080`). |
| **`PUBLIC_URL`** | `http://localhost:3000` | مبدأ مرورگری فرانت‌اند (`sso-web`) برای راستی‌آزمایی کوکی‌ها، CSRF/Origin و بازگشت‌های OAuth. |
| **`ALLOW_INSECURE_HTTP`** | `false` | در محیط تولید باید `false` بماند؛ تنها در صورت `true` بودن، `PUBLIC_URL` غیرامن HTTP مجاز می‌شود. |
| **`TRUSTED_PROXY_CIDRS`** | *(خالی)* | فهرست CIDRهای پروکسی‌های معتمد مجاز به ارسال IP واقعی کلاینت. |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | میزبان و پورت TCP پایگاه‌داده مرجع MySQL 8.4. |
| **`MYSQL_DATABASE`** | `paradise` | نام اسکیمای اختصاصی (`^[a-zA-Z0-9_]+$`). هرگز تست‌ها را به پایگاه‌داده تولید متصل نکنید. |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *(خالی)* | اعتبارنامه اختصاصی کم‌دسترسی MySQL تزریق‌شده از مدیریت اسرار استقرار. |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *(خالی)* / `0` | کش اختیاری Redis 7؛ در صورت دسترس‌نبودن، `cmd/api` هشدار ثبت کرده و روی MySQL ادامه می‌دهد. |
| **`REDIS_USER_TTL_MINUTES`** | `10` | مدت نگهداری کش خواندنی هر کاربر بر حسب دقیقه. |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | مسیر کلید خصوصی RSA برای امضای `RS256 JWT` (برای حفظ هویت کلید عمومی از کلید لاراول استفاده مجدد شود). |
| **`APP_KEY`** | *(خالی — ساخت خودکار `var/app.key` در توسعه)* | کلید امضای سازگار با Laravel (با پیشوند `base64:`) برای لینک‌های امضاشده و رمزگشایی کوکی‌های قدیمی. |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *(پیش‌فرض یک‌ساله Passport)* | بازه‌های مثبت Go جهت بازنویسی عمر توکن‌های دسترسی، تازه‌سازی و شخصی. |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | عمر نشست استاندارد مرورگر و کوکی یادآوری ورود. |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | سقف پایه درخواست API در دقیقه (مسیرهای Web3 بودجه `10` و تأیید ایمیل بودجه `6` در دقیقه دارند). |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | عنوان برنامه در پیام امضای Web3، زبان پیش‌فرض (`fa`) و منطقه زمانی. |
| **`Metarang_API`** | *(خالی)* | میزبان بالادستی متارنگ برای بررسی کیف‌پول‌های ناشناس در `POST /api/wallets/registered` (در نبود آن کیف‌پول ناشناس `502` برمی‌گرداند). |
| **`METARANG_LOCAL_FIXTURES`** | *(خالی)* | مسیر داده‌های نمایشی ساخته‌شده توسط `cmd/seed-local`؛ در محیط‌های staging/production مسدود است. |
| **`LARAVEL_MYSQL_DSN`** | *(خالی)* | رشته اتصال فقط‌خواندنی منبع Laravel صرفاً برای ابزار `cmd/import`. |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *(خالی)* | نام کوکی‌های قدیمی که فقط پس از واردسازی نشست‌های لاراول و تطبیق `APP_KEY` فعال می‌شوند. |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | انتخاب تحویل محلی `file` یا `smtp` از طریق صف پایدار `cmd/worker` (حالت `sync` صرفاً توسعه‌ای است). |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | میزبان، پورت و رمزنگاری SMTP (`tls` برای STARTTLS، `ssl` برای TLS ضمنی یا `none` در محیط محلی). |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *(خالی)* / *(خالی)* / `accounts@example.com` / `IRPSC` | اعتبارنامه احراز هویت SMTP و هویت فرستنده ایمیل. |

---

## ۷. حاکمیت دروازه‌های چهارگانه بدون استثنای `ci-actions@v2`

هر درخواست کشش (`Pull Request`) به شاخه `main` یا `staging` توسط `.github/workflows/metarang-core.yml` با فراخوانی **`WORLD-OF-METARANG/ci-actions@v2`** از **۴ دروازه سخت بدون استثنا (`Zero-Override`)** عبور می‌کند:

1. **`governance` (`reusable-pr-governance.yml@v2`):** الزام به پیام کامیت استاندارد (`Conventional Commits`)، امضای حقوقی `git commit -s` (DCO)، شناسه شهروندی معتبر (`HM-\d{4,10}`)، اتصال به `Task-UID` در `WORLD-OF-METARANG/task-hub` و تأیید تعهدنامه DCO و مجوز `AGPL-3.0`.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) و `domain-pr-gates`:** اجرای قطعی کامپایل Go (`go build`)، بررسی ایستا (`go vet ./...`)، آزمون‌های هم‌روندی (`go test -race ./...`) و کنترل‌های اختصاصی دامنه.
3. **`security-gate` (`reusable-security-gate.yml@v2`):** اسکن اسرار با `Gitleaks`، تحلیل ایستا با `Semgrep SAST`، بررسی آسیب‌پذیری با `Trivy`، الزام پین ۴۰ کاراکتری SHA اکشن‌های شخص ثالث، الزام پایان خط `LF` و ممنوعیت کامل دستورالعمل‌های خاموش‌سازی درون‌کدی اسکنرهای امنیتی.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** اجرای `gemini-spec-hard-gate` برای راستی‌آزمایی تحویل‌دادنی‌های PR در برابر مشخصات تسک مرجع در `task-hub`.

> **یادداشت ممیزی سخت‌سازی CI (`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`):** بازرسی `AUDIT-v2026.12.19-R3` سه اقدام P0 در CI مخزن `sso-core` ثبت کرده است: (۱) به‌روزرسانی `ai-spec-gate.needs` در خط ۳۷ فایل `.github/workflows/metarang-core.yml` از `[governance]` به `[governance, security-gate]` جهت صف‌بندی متوالی هوش مصنوعی و پیشگیری از خطای `429`؛ (۲) محدودسازی مجوزهای سطح بالای `write` به حداقل دسترسی سطح هر Job؛ و (۳) حذف ۱۹ توضیح قدیمی خاموش‌سازی تحلیل ایستا در فایل‌های Go.

---

## ۸. جریان کار Issue-First در `task-hub`، ثبت امتیاز XP و ۵ خزانه حاکمیتی

کامیت مستقیم روی شاخه `main` ممنوع است. تمامی مشارکت‌های فنی، امنیتی و مستندسازی برای ثبت اعتبار قابل‌راستی‌آزمایی در **دفترکل منصفانه امتیاز XP و رزومه بین‌المللی** از پروتکل Issue-First پیروی می‌کنند:

1. **آغاز از `Task-UID` مصوب:** کار را از یک ایشوی فعال در [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) دارای بلوک `METARANG-HUB-META` آغاز کنید — از جمله ایشوی والد موج سوم [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) (`MR-README-03-WAVE3`) و زیر‌ایشوی [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53)، یا نقشه‌راه اصلاحی P0/P1 (`MR-SSO-01` تا `MR-SSO-05`).
2. **بررسی شعاع انفجار بین‌مخزنی:** پیش از تغییر هر قرارداد OAuth، ادعای JWT، کوکی نشست یا مهاجرت اسکیما، فایل `GEMINI.md` و اسنپ‌شات `code-graph/snapshots/repos/sso-core.symbols.json` را برای اثر روی `sso-web`، `shared-sdk`، `shared-contracts`، `core-microservices` و `ci-actions` بررسی نمایید.
3. **امضای DCO، هم‌ترازی ۷ زبانه و تحویل دوزبانه:** تمام کامیت‌ها را با `git commit -s` و پایان خط `LF` امضا کنید، مستند تحویل دوزبانه (انگلیسی + فارسی) را در `docs/tasks/<TASK-UID>/README.md` منتشر کنید، هم‌ترازی کامل `README.md` را با `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` حفظ نمایید و مقادیر `Task-UID`، `Citizen-ID` و `Closes WORLD-OF-METARANG/sso-core#<issue>` را در متن PR درج کنید.
4. **هماهنگی در گروه کاری بله (`Bale`):** مسیریابی خودکار رویدادهای GitHub از طریق `WORLD-OF-METARANG/github-bale-router` به گروه `repo:sso-core` (`team_chat_id: 5893559597`) اطلاع‌رسانی می‌کند.
5. **پیوند به هر ۵ خزانه حاکمیتی رسمی:**
   - **خزانه ۱ — `audit-engine` (پرونده کالبدشکافی و تحلیل ماشینی):** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **خزانه ۲ — `code-graph` (اسنپ‌شات نمادهای AST):** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **خزانه ۳ — `repo-topology` (توپولوژی ۴۰ مخزنی و راهنمای ایجنت):** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **خزانه ۴ — `executive-specs` (منشور معماری اجرایی):** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **خزانه ۵ — `metarang-media` (پرونده شاخص GEO):** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## گراف زندهٔ حاکمیت، توپولوژی میان‌مخزنی و گوگل‌شیت مرکزی

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **نقش رسمی و لایهٔ معماری:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **مسیر تحویل GOV-STAGE-11:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **مخزن‌های صفحهٔ کنترل حاکمیت:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [قانون اساسی زنده `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **تأمین‌کنندگان بالادستی:** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **مصرف‌کنندگان پایین‌دستی (همتایان `LOCKSTEP`):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **الگوریتم‌های ثبت‌شدهٔ هسته (`GOV-ALGO-10`):** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [رجیستری مرکزی](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **گوگل‌شیت مرکزی ۱۰ تبه (لینک‌های مستقیم عمومی با سطح Commenter):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->

</div>
