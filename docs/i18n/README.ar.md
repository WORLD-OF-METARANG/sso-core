<!-- METARANG-7LANG-HEADER-START -->
<div dir="rtl" lang="ar-SA" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ar-SA" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**اللغات الرسمية (٧/٧):** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **الدور المعماري (`backend-distributed` · `REPO-020`):** النواة الدستورية لبوابة الدخول الموحد نفق الزمن (`SSO`) ومزوّد الهوية (`accounts.irpsc.com`) المبنية بلغة Go (`1.26.12`) لحوكمة مصادقة المواطنين وإصدار رموز `RS256 JWT` وتدفقات OAuth برمز التفويض وPKCE وربط محافظ إيثريوم Web3 (`personal_sign` وفق `BIP-62 Low-S`) والجلسات المرجعية في MySQL 8.4 وتوافق الترحيل من Laravel Passport عبر منظومة **عالم متارنغ** المكوّنة من ٤٠ مستودعاً.
<!-- METARANG-7LANG-HEADER-END -->

# `WORLD-OF-METARANG / sso-core` (نواة الدخول الموحد نفق الزمن ومزوّد الهوية)

الخلفية الدستورية لمزوّد الهوية والدخول الموحد (`SSO`) بلغة Go لمنظومة **عالم متارنغ** مفتوحة المصدر المكوّنة من ٤٠ مستودعاً (`GNU AGPL-3.0-only`)، والمصممة كخدمة خلفية مفصولة تماماً (`net/http` + MySQL 8.4 + Redis 7 اختياري + محرك اختبارات SQLite) لخدمة النطاق `accounts.irpsc.com` ومصادقة البوابات وواجهات البرمجة وبيئات الميتافيرس على نطاق فائق يتجاوز `100M+` مواطن متزامن.

> **تنبيه الأمان والمستودع العام:** يُحظر تماماً إيداع بيانات الاعتماد أو ملفات تهيئة الإنتاج أو مفاتيح توقيع RSA الخاصة أو نسخ قواعد البيانات الاحتياطية في القضايا أو طلبات السحب أو الفروع العامة. يُرجى الإبلاغ عن الثغرات المحتملة بشكل سري وفق [`SECURITY.md`](../../SECURITY.md).

---

## ١. الدور المعماري والتصنيف الحوكمي رباعي الأبعاد (4D Taxonomy)

يمثّل المستودع **`WORLD-OF-METARANG/sso-core`** (`REPO-020`، وحدة Go القديمة `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`) **سلطة الهوية الدستورية من الفئة صفر (`Tier-0-Constitutional`)** في **عالم متارنغ**. يتولى المستودع إدارة بيانات اعتماد المواطنين وملفات تعريف الارتباط لجلسات المتصفح (`paradise_session`) والتحقق الموقّع للبريد الإلكتروني ومصادقة محافظ Web3 (`secp256k1` `personal_sign`) ورموز تفويض OAuth وتدوير رموز التحديث مع إبطال سلسلة التفويض ضد هجمات الإعادة عبر `FOR UPDATE` ورموز الوصول `RS256` وملفات تعريف/وسائط KYC والترحيل المضبوط من Laravel Passport. تم التحقق من جميع المؤشرات أدناه مباشرةً على الالتزام الأساسي `cf378af1fedb8160ec6d28642aad169631602e00` (`AUDIT-v2026.12.19-R3`).

| البُعد الحوكمي | القيمة الموثّقة من الشيفرة المصدرية (Ground-Truth) | المرجع المعياري |
| :--- | :--- | :--- |
| **معرّف المستودع ووحدة Go** | `REPO-020` · `WORLD-OF-METARANG/sso-core` (`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`، `go1.26.12`) | `go.mod` و`audit-engine/catalog/index-40-repos.json` |
| **البُعد ١ — الفرع العلمي** | `backend-distributed` (هندسة الخلفيات والأنظمة الموزّعة) | `audit-engine/catalog/index-40-repos.json` |
| **البُعد ٢ — مستوى التنفيذ (Plane)** | `Backend-Go-Laravel` (`go-http-oauth21-sso-core`) | `audit-engine/catalog/index-40-repos.json` |
| **البُعد ٣ — فئة الأهمية (Tier)** | `Tier-0-Constitutional` (سلطة الهوية الجذرية للمواطنين) | `audit-engine/catalog/index-40-repos.json` |
| **البُعد ٤ — إصدار التدقيق والجاهزية** | `AUDIT-v2026.12.19-R3` · درجة الجاهزية **`83%`** | خزينة التدقيق الجنائي `audit-engine` |
| **تجزئة الالتزام الأساسي (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **بصمة الشيفرة المصدرية** | **`218`** ملفاً متعقباً (`0` ملفات `.pyc`) · **`21,521`** سطر شيفرة تشغيلية غير اختبارية (`27,231` سطراً إجمالياً) عبر **`125`** وحدة غير اختبارية | الفحص المباشر لـ AST وGit على `origin/main` |
| **الرموز العامة المصدّرة** | **`311`** رمزاً مفهرساً من AST وسير العمل | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **حزمة الاختبارات الآلية** | **`51`** ملف اختبار Go (`126` دالة `Test*` عليا، `10` اختبارات فرعية `t.Run`، `5,710` أسطر اختبار)؛ تتطلب سلسلة أدوات Go `1.26`؛ صفر اختبارات لـ ٥ من أصل ٧ ثنائيات `cmd/*` و٩ من أصل ١٠ ملفات `internal/infrastructure/cache` | التدقيق الجنائي المباشر لحزمة الاختبارات |
| **الترخيص وملكية الشيفرة** | `AGPL-3.0-only` · المالك العام `@hosseinqadiri` | `LICENSE` و`.github/CODEOWNERS` |
| **النظراء المرتبطون بقفل ذري (`Atomic-Lock`)** | `sso-web`، `shared-sdk`، `shared-contracts`، `core-microservices`، `ci-actions` | شبكة التبعيات بين المستودعات |
| **النطاقات الأساسية ومجموعة عمل Bale** | `accounts.irpsc.com`، `world.metarang.com` · مجموعة عمل Bale `repo:sso-core` (`team_chat_id: 5893559597`) | `github-bale-router/kv-seed.json` |

---

## ٢. المعمارية العابرة للمستودعات وطوبولوجيا التنفيذ

تم فصل `sso-core` بالكامل عن واجهة المستخدم المبنية بـ `Next.js 16` (`WORLD-OF-METARANG/sso-web`) ولا يحتاج إلى بيئة `Node.js` للبناء أو الاختبار أو النشر. تقوم `sso-web` بتوجيه حركة مصادقة المتصفح عبر مسارات نفس الأصل (`/api/*`، `/oauth/*`، `/web3/*`، `/sanctum/csrf-cookie`، `/storage/*`، `/email/verify/*`)، بينما تعتمد الخدمات المستهلكة (`core-microservices`، `shop-3d-api`، `faqhub-api`، `world-3d-server`) وحزمة `shared-sdk` على تأكيدات الهوية عبر OAuth ورموز `RS256 JWT`. وتبقى قاعدة بيانات MySQL 8.4 المرجع المعتمد الوحيد لبيانات الاعتماد والجلسات والإبطال حتى عند تفعيل التخزين المؤقت في Redis 7.

### ٢.١ مخطط طوبولوجيا المستودعات ونطاق التأثير

```mermaid
flowchart LR
    subgraph Clients["عملاء SSO والخدمات المستهلكة"]
        SSOWEB["sso-web (Next.js 16)\nوكيل نفس الأصل"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\nصندوق البريد كل ٥ ثوانٍ + تنظيف منتصف الليل"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\nمفتاح RSA ثابت وحيد (خارطة JWKS)"]
    end

    subgraph Data["التخزين الدائم والأنظمة الخارجية"]
        MYSQL["MySQL 8.4\nالمستخدمون المرجعيون · OAuth · الجلسات · حدود المعدل"]
        REDIS["Redis 7 (اختياري)\nذاكرة قراءة مؤقتة للمستخدمين والملفات الشخصية"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / صندوق بريد ملفات"]
    end

    SSOWEB -->|"ملفات ارتباط + CSRF + OAuth"| API
    SDK -. "انحراف النطاقات (openid/citizen:read)" .-> API
    APPS -->|"رموز Bearer RS256 وOAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### ٢.٢ تسلسل مصادقة الدخول الموحد نفق الزمن وإصدار OAuth

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as متصفح / محفظة المواطن
    participant Web as sso-web (وكيل Next.js)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login أو توقيع Web3 personal_sign (/api/web3/verify)
    Web->>API: تمرير ملف تعريف الارتباط وترويسات Origin/CSRF
    API->>DB: التحقق من bcrypt / secp256k1 BIP-62 Low-S وإنشاء الجلسة
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: مطابقة redirect_uri بدقة وحفظ رمز التفويض SHA-256 (مهلة ٥ دقائق)
    API-->>Citizen: إعادة توجيه 302 (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, client auth)
    API->>DB: SELECT ... FOR UPDATE (الإعادة تُبطل عائلة التفويض بالكامل)
    API->>Cache: إبطال أو تحديث سجل المستخدم في الذاكرة المؤقتة
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## ٣. تشريح الشيفرة المصدرية والوحدات الرئيسية والرموز المصدّرة

تتبع الشيفرة بنية معمارية نظيفة متعددة الطبقات بلغة Go (`cmd/` ← `internal/transport/httpapi/` ← `internal/application/` ← `internal/domain/` ← `internal/infrastructure/`)، وتفهرس **`125`** وحدة غير اختبارية و**`311`** رمزاً مصدّراً مع استعلامات SQL معيارية بنسبة ١٠٠٪ (`?`) ومعرّفات ديناميكية محصورة بقائمة سماح (`QuoteIdentifier`).

### ٣.١ الثنائيات التنفيذية (`cmd/*`)

| مسار الثنائي | أسطر الشيفرة | المسؤولية التشغيلية |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | خادم HTTP API الرئيسي (`:8080`) الذي يربط MySQL وRedis الاختياري وموقّع RSA JWT ومتحقق Web3 وقائمة البريد وSwagger UI 5.34.0 والإغلاق الآمن (`45s` في Compose). |
| **`cmd/worker/main.go`** | `133` | عامل خلفي متين يفحص جدول `mail_outbox` كل ٥ ثوانٍ لإرسال SMTP مع إعادة المحاولة، بالإضافة إلى تنظيف مجدول منتصف الليل للرموز والجلسات المنتهية. |
| **`cmd/migrate/main.go`** | `~60` | مُهيّئ ومُرقّي مخطط MySQL المؤرّخ بالإصدارات (`utf8mb4_general_ci`) عبر استدعاء `mysql.Migrate`. |
| **`cmd/manage/main.go`** | `~140` | أداة CLI إدارية لإنشاء عملاء OAuth (`client:create --name --redirect-uri [--public]`) وتنظيف السجلات المنتهية بشكل مضبوط (`cleanup [--apply]`). |
| **`cmd/import/main.go`** | `~110` | مستورد مضبوط للقطات Laravel Passport والوسائط المحلية وجلسات الملفات (`--apply`، `--media-root`، `--sessions-root`، `--session-lifetime`، `--source-timezone`)، بوضع تجريبي (`dry-run`) افتراضياً. |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | مولّد بيانات تجريبية اصطناعية للتطوير المحلي (`METARANG_LOCAL_FIXTURES`)؛ مرفوض قطعياً في بيئات staging وproduction. |
| **`cmd/testdb/main.go`** | `~45` | مدير دورة حياة قواعد بيانات Playwright المؤقتة المعزولة، مقيّد حصرياً بالنمط `^paradise_e2e_[0-9]+_[0-9]+$` (مع دعم `--drop`). |

### ٣.٢ الحزم الداخلية الأساسية والرموز المصدّرة

| مسار الوحدة | أسطر الشيفرة | أبرز الرموز المصدّرة | المسؤولية المعمارية والضوابط الأمنية |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`، `New` | موجّه HTTP ومستخرج عنوان IP عبر `TRUSTED_PROXY_CIDRS` وفحوص CORS/Origin ووسيط الجلسات و`/healthz` و`/readyz` وخطافات تحديد المعدل. |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`، `WriteHeader`، `Write` | معالجات نماذج الويب وعقود Sanctum المتوافقة مع Laravel (`/login`، `/register`، `/password/*`، `/sanctum/csrf-cookie`). |
| **`internal/transport/httpapi/oauth.go`** و**`oauth_consent.go`** | `499` | *(معالجات HTTP)* | نقاط `/oauth/authorize` و`/api/oauth/authorize` و`/oauth/token` و`/oauth/revoke` والتحقق من الموافقة وتنسيق استجابات Laravel Passport. |
| **`internal/transport/httpapi/profile.go`** و**`contracts.go`** و**`web3.go`** | `565` | *(معالجات HTTP)* | حساب المواطن (`/api/account`)، الملف الشخصي ومعلومات KYC، رفع الصور الرمزية والوثائق، التحقق من البريد الإلكتروني وتحديات/تواقيع Web3. |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | يقدم Swagger UI `5.34.0` المدمج (`/` و`/swagger/`) ووثيقة OpenAPI 3.0.3 (`/openapi.json`، عرض للقراءة فقط). |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`، `SkipsAuthorization`، `SupportsGrant`، `Authorization`، `OAuthCode`، `OAuthTokens`، `TokenPair`، `GrantIdentity`، `AccessSigner`، `OAuthRepository`، `OAuth`، `OAuthError` | إصدار رموز تفويض OAuth (مهلة ٥ دقائق بتجزئة SHA-256)، التحقق من PKCE، تقييم الموافقة، تدوير رموز التحديث والإبطال. |
| **`internal/application/auth.go`** | `292` | `Auth`، `Digest`، `Register`، `Login`، `LoginRemember`، `AuthenticatePassword`، `StartSession`، `StartSessionFor`، `Authenticate`، `Logout`، `SendVerification`، `ForgotPassword` | التسجيل، الدخول بكلمة المرور، تذكّرني (`remember-me`)، دورة حياة الجلسة، التحقق من البريد وإعادة تعيين كلمة المرور. |
| **`internal/application/web3.go`** | `346` | `Web3`، `VerifyOutcome`، `LoginNonce`، `LaravelLoginNonce`، `LinkNonce`، `LaravelLinkNonce`، `Link`، `Verify` | أرقام تحدٍ أحادية الاستخدام، الدخول بمحفظة إيثريوم وربطها وفحص تسجيل المحفظة عبر `POST /api/wallets/registered`. |
| **`internal/application/ports.go`** و**`profile.go`** و**`legacy_sessions.go`** | `301` | `Accounts`، `Sessions`، `Actions`، `Passwords`، `Mailer`، `PasswordSafety`، `Wallets`، `Challenges`، `Profiles`، `Profile`، `Update`، `Get`، `UpdateAvatar`، `LegacyCookieDecoder`، `RestoreLegacyCookie` | منافذ المستودعات للمعمارية النظيفة وتنسيق الملف الشخصي واستعادة جلسات وملفات ارتباط Laravel القديمة. |
| **`internal/domain/account.go`** و**`profile.go`** و**`media.go`** | `315` | `Validation`، `User`، `ValidateIdentity`، `ValidatePassword`، `PersonalInfo`، `ValidNationalCode`، `Media`، `PublicProfile`، `ValidateImage`، `ValidateDocument` | قواعد المجال الخالصة (التحقق من الرقم الوطني الإيراني، سياسة كلمات المرور، فحص نوع MIME وحجم الصور والمستندات). |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`، `LoadJWT`، `SignAccess`، `VerifyAccess`، `MarshalJSON`، `UnmarshalJSON` | توقيع وتحقق صارم لـ `RS256 JWT` محصّن ضد هجمات `alg:none` وخلط المفاتيح `HS256`. |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | استرجاع المفتاح العام لتوقيع إيثريوم `personal_sign` (`EIP-191`) عبر `btcec/v2` (`secp256k1`) مع رفض صارم لقابلية التلاعب (**BIP-62 Low-S**). |
| **`internal/infrastructure/security/laravel_cookie.go`** و**`php_session.go`** | `276` | `DecodeCookie`، `ParseLaravelFileSession`، `LaravelPasswordMAC`، `SessionGuardHash`، `ParsePHPSession` | فك تشفير ملفات ارتباط Laravel بـ AES-256-CBC وتحليل جلسات ملفات PHP المتسلسلة أثناء الترحيل. |
| **`internal/infrastructure/mysql/*`** (`store.go`، `migrate.go`، `oauth.go`، `web3.go`، `operations.go`، `login_limits.go`، `import*.go`) | `2,540` | `Store`، `DSN`، `Open`، `Migrate`، `ExchangeOAuthCode`، `RotateOAuthRefresh`، `UserByWallet`، `EnqueueMail`، `CheckRate`، `ReserveLoginAttempt`، `ImportLaravelWithOptions` | التخزين المرجعي في MySQL 8.4 مع حماية `SELECT ... FOR UPDATE` ضد الإعادة ودلاء تحديد المعدل وصندوق البريد المتين ومستورد Laravel. |
| **`internal/infrastructure/cache/*`** و**`sqlite/*`** و**`mail/smtp.go`** | `983` | `cache.Store`، `users.{ByID,ByEmail,SessionUser}`، `sqlite.{Store,Open,SavePersonalInfo}`، `mail.SMTP.{Send,SendMultipart}` | الذاكرة المؤقتة الاختيارية Redis 7 ومخزن اختبارات SQLite النقي بلغة Go (`modernc.org/sqlite`) ومكيّف البريد SMTP/الملفات. |

**أهم تبعيات Go (`go.mod`):** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`، `github.com/go-sql-driver/mysql v1.10.1`، `github.com/joho/godotenv v1.5.1`، `github.com/redis/go-redis/v9 v9.23.0`، `golang.org/x/crypto v0.59.0`، `modernc.org/sqlite v1.62.0`، وتبعية الاختبار `github.com/alicebob/miniredis/v2 v2.40.0`.

---

## ٤. مصفوفة التحقق من العقود وOAuth 2.1 وJWKS و`shared-sdk` و`auth_bridge.proto`

يوثّق التدقيق الجنائي العابر للمستودعات (`AUDIT-v2026.12.19-R3`) مقابل `WORLD-OF-METARANG/sso-web` و`WORLD-OF-METARANG/shared-sdk` و`WORLD-OF-METARANG/shared-contracts` و`WORLD-OF-METARANG/core-microservices` حالة التطابق الفعلية وحزم المعالجة النشطة:

| سطح العقد والتحقق | الحالة الفعلية على `origin/main` (`cf378af1fedb`) | `Task-UID` للمتابعة |
| :--- | :--- | :---: |
| **تطابق وكيل وJSON مع `sso-web`** | متطابق بدقة مع `sso-web/src/proxy.ts` (`/api/*`، `/oauth/*`، `/web3/*`، `/sanctum/csrf-cookie`، `/storage/*`، `/email/verify/*`) وعقود `User`/`PersonalInfo`. المعالج غير المسجّل `publicUser` (`httpapi/server.go:294`) شيفرة ميتة. | **متطابق** (`DEBT-SSO-01`) |
| **تطابق العقد مع `shared-sdk` (`./sso`)** | **انحراف كاسر:** يطلب `shared-sdk/src/sso/timeTunnelClient.ts` النطاقات `['openid','profile','citizen:read']` على `/oauth/authorize`، بينما يرفض `application/oauth.go:171` أي نطاق غير فارغ على `/oauth/authorize` ويرفض `openid`/`citizen:read` في كل مكان؛ كما تُسقط `passportTokens()` (`httpapi/oauth.go:333`) الحقول `scope` و`citizen_id` و`sub` التي يتوقعها `timeTunnelClient.ts:143-152`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **خدمة `CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **منفّذ بنسبة `0%`:** لا يوجد مستمع gRPC ولا ملفات protobuf مولّدة ولا استدعاءات `VerifyAccessToken` / `IntrospectCitizenSession` المطابقة لـ `shared-contracts/proto/canonical/v1/auth_bridge.proto`. | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **تطابق عقد OpenAPI 3.0.3 / 3.1** | الملف `internal/transport/httpapi/openapi_operations.json` (`54` عملية، OpenAPI 3.0.3) مطابق بالبايت لـ `shared-contracts/openapi/sso-core/openapi_operations.json`، لكنه يُغفل `7` مسارات مسجّلة (`/logout`، `/email/verification-notification`، ٥ مسارات `/oauth/device*`) ويدّعي خطأً تعطيل `password grant` (`L708`) ويختلف في جسم `POST /api/oauth/authorize`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **امتثال OAuth 2.1 وPKCE** | **غير ممتثل (`SEC-SSO-03`):** يقبل طريقة PKCE القابلة للخفض `plain` (`application/oauth.go:160,203-205`)، ويجعل PKCE اختيارياً للعملاء السريين (`L161`)، ويُبقي التدفق المهجور `grant_type=password` نشطاً (`httpapi/oauth.go:246,264-314`)، ويسمح لـ `POST /api/oauth/authorize` بتجاوز التحقق من موافقة `auth_token` المرتبط بالجلسة. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **توقيع RS256 JWT وJWKS وتدوير المفاتيح** | **جزئي (`SEC-SSO-04`):** يفرض تحقق `RS256` الصارم لـ `alg`/`typ` (`jwt.go:115`)، لكنه يُغفل ادعاءات `kid` و`iss` و`citizen_id`، ويحمل مفتاح RSA ثابتاً واحداً فقط (بلا حلقة تدوير)، ولا يقدّم `/.well-known/jwks.json` أو `/.well-known/openid-configuration`، وتفشل `OAuth.Revoke()` مع رموز JWT المنتهية دون إبطال عائلة التفويض/التحديث. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **منع حقن SQL والاستعلامات المعيارية** | **معياري بنسبة `100%`:** جميع استعلامات `mysql/*` و`sqlite/*` تستخدم معاملات مربوطة (`?`) والمعرّفات الديناميكية تمر عبر `QuoteIdentifier` (`^[A-Za-z0-9_]+$`). يفتقر DSN لخيار TLS ويثبّت `MaxOpenConns(10)`. | `MR-SSO-04` / `MR-SSO-05` |
| **نسخ SQL الاحتياطية المودعة (`SEC-SSO-01`)** | **حرج:** ثلاث نسخ كاملة `--all-databases` من MySQL (`~15.3 MB`: `mysql_backup_2026-11-06_10-21-27.sql` و`ssogo-backup.sql` و`ssogo-backup.sql.gz`) متعقبة على `origin/main` وتكشف `8,207` تجزئات bcrypt و`8,202` بريد إلكتروني وبيانات KYC `personal_infos` وأسرار `oauth_clients` ورموزاً نشطة؛ تتطلب تطهيراً فورياً لتاريخ Git وتدويراً شاملاً للأسرار. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### ٤.١ سجل المعالجة الجنائية للأمان والأداء فائق النطاق

| معرّف التدقيق | الخطورة | الموقع الدقيق | هدف المعالجة المختصر | `Task-UID` المخطط |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`، `ssogo-backup.sql`، `ssogo-backup.sql.gz` | تطهير جميع نسخ SQL الثلاث من `main` وتاريخ Git وتدوير كافة أسرار قواعد البيانات وOAuth والجلسات و`APP_KEY` ومفاتيح RSA. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`، `contracts.go:187-199`، `web_contracts.go:357-365` | فرض تحديد المعدل حسب IP/الحساب على جميع مسارات `isLegacyWeb` وإزالة كشف البريد الإلكتروني `422` في `POST /password/email`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`، `httpapi/oauth.go:152-182,246,264-314` | رفض PKCE `plain`، فرض `S256` لجميع العملاء، تعطيل `grant_type=password`، وربط `POST /api/oauth/authorize` برمز الموافقة `auth_token`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`، `httpapi/server.go:55-110`، `application/oauth.go:359-369` | إضافة `kid`/`iss`/`citizen_id`، حلقة تدوير مفاتيح، نقطتي `/.well-known/jwks.json` و`/.well-known/openid-configuration`، وإبطال التفويض للرموز المنتهية. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` + ١٩ تعليقاً قديماً في ملفات Go | إضافة `security-gate` إلى `ai-spec-gate.needs`، تضييق صلاحيات سير العمل لأقل امتياز، وإزالة ١٩ تعليق كتم فحص التحليل الساكن. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`، `profile.go:191-195`، `cache/cache.go:37,161`، `cmd/worker` | اشتراط بريد موثّق في `POST /api/web3/verify`، تقييد رفع الصورة بـ `http.MaxBytesReader` + `RemoveAll()`، إزالة `password_hash` من Redis، احترام `s.secure` في ملفات الارتباط، وفرض SMTP TLS في `cmd/worker`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`، `httpapi/server.go`، `mysql/{store,cleanup}.go` | القضاء على ٧–٩ استعلامات MySQL (٢–٣ معاملات `FOR UPDATE`) لكل طلب GET مصادق عبر نقل حدود المعدل والجلسات إلى Redis، إزالة تكرار فحص الجلسة ٣ مرات، جعل `MaxOpenConns` قابلاً للتهيئة، وتنظيف صفوف `rate_limits`/`mail_outbox` القديمة. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`، `cache/*`، `go.mod`، `cmd/api/main.go:123` | إضافة اختبارات الوحدة والعقود لـ `cmd/*` و`cache/*` و`shared-sdk` وOpenAPI 3.1؛ احترام `APP_LOCALE` بدلاً من `'fa'` الثابتة؛ إزالة المعالج الميت `publicUser`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### ٤.٢ مقتطفات استخدام API وأدوات CLI

```bash
# ١. فحص حيوية العملية وجاهزية التبعيات (MySQL/Redis) ومواصفة OpenAPI 3.0.3 الحية
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# ٢. إنشاء عميل PKCE عام عبر cmd/manage
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# ٣. استبدال رمز التفويض مع متحقق PKCE S256
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# ٤. الاستعلام عن حساب المواطن المصادق وإبطال الرمز
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## ٥. أوامر التثبيت والترحيل والبناء والاختبار الدقيقة

**المتطلبات الأساسية:** لغة Go الإصدار **`1.26.12`** (المحدّد في `go.mod`)، وMySQL **`8.0.13+`** أو **`8.4`** (قاعدة بيانات مخصّصة)، وRedis **`7`** اختياري، ومرحّل SMTP عند ضبط `MAIL_MAILER=smtp`.

```bash
# ١. تهيئة البيئة المحلية (يُمنع استخدام بيانات اعتماد الإنتاج)
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# ٢. تهيئة أو ترقية مخطط MySQL (ينشئ قاعدة بيانات utf8mb4_general_ci والجداول)
go run ./cmd/migrate

# ٣. تشغيل خادم HTTP API (:8080) وتشغيل العامل الخلفي للبريد والتنظيف عند استخدام SMTP
go run ./cmd/api
go run ./cmd/worker

# ٤. اختياري: تشغيل تجريبي لاستيراد لقطة Laravel Passport (مصدر للقراءة فقط)
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# ٥. اختياري: توليد بيانات محلية اصطناعية للتطوير (محظورة في staging/production)
go run ./cmd/seed-local

# ٦. بناء جميع الثنائيات الإنتاجية والتشغيلية
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# ٧. تشغيل الفحص الساكن واختبارات Go الآلية (على خادم MySQL معزول ومؤقت)
go vet ./...
go test ./...
go test -race ./...
```

### حزم نشر Docker Compose

- **المكدس الخلفي الكامل المُدار (`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`):**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **إضافة فتح المنفذ لـ Dokploy (`compose.dokploy.yaml`):**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **نشر الخلفية فقط مع MySQL وRedis خارجيين (`docker-compose.yml`):**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## ٦. مصفوفة تهيئة البيئة ووقت التشغيل

يمثّل الملف `.env.example` المواصفة المرجعية لمتغيرات التشغيل المدعومة. تتقدم متغيرات بيئة العملية وCI دائماً على `.env`؛ كما يحمّل `ENV_FILE` ملف dotenv صريحاً ويفشل فوراً إذا تعذّر العثور عليه.

| المتغير | القيمة الافتراضية (`.env.example`) | الوظيفة والضوابط التشغيلية |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | نمط التشغيل (`development`، `staging`، `production`). ترفض بيئات staging/production البيانات التجريبية وتفرض HTTPS افتراضياً. |
| **`ENV_FILE`** | *(غير مضبوط)* | مسار ملف dotenv صريح (مثل `deploy/production.env`)؛ يتوقف التشغيل عند تعذّر قراءته. |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | عنوان الربط لـ `cmd/api` (`0.0.0.0:8080` داخل الحاويات). |
| **`PUBLIC_URL`** | `http://localhost:3000` | أصل الواجهة الأمامية للمتصفح (`sso-web`) المعتمد لملفات الارتباط وCSRF/Origin وروابط العودة. |
| **`ALLOW_INSECURE_HTTP`** | `false` | يجب أن يبقى `false` في الإنتاج؛ يسمح صراحةً بـ `PUBLIC_URL` غير مشفّر فقط عند `true`. |
| **`TRUSTED_PROXY_CIDRS`** | *(فارغ)* | نطاقات CIDR للوكلاء الموثوقين المصرّح لهم بتمرير عنوان IP للعميل. |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | مضيف ومنفذ TCP لخادم MySQL 8.4 المرجعي. |
| **`MYSQL_DATABASE`** | `paradise` | اسم قاعدة البيانات المخصصة (`^[a-zA-Z0-9_]+$`). يُمنع توجيه الاختبارات نحو قاعدة الإنتاج. |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *(فارغ)* | بيانات اعتماد MySQL بأقل امتيازات تُحقن عبر مخزن أسرار النشر. |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *(فارغ)* / `0` | ذاكرة Redis 7 الاختيارية؛ عند تعذر الوصول يسجّل `cmd/api` تحذيراً ويعمل بوضع MySQL فقط. |
| **`REDIS_USER_TTL_MINUTES`** | `10` | مدة بقاء التخزين المؤقت لكل مستخدم بالدقائق. |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | مسار مفتاح RSA الخاص لتوقيع `RS256 JWT` (يُعاد استخدام مفتاح Laravel المهيّأ للحفاظ على هوية المفتاح العام). |
| **`APP_KEY`** | *(فارغ — ينشئ `var/app.key` تلقائياً بالتطوير)* | مفتاح التوقيع المتوافق مع Laravel (شاملاً بادئة `base64:`) للروابط الموقّعة وفك تشفير الجلسات القديمة. |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *(افتراضي سنة تقويمية من Passport)* | مدد Go إيجابية اختيارية لتخصيص عمر رموز الوصول والتحديث والرموز الشخصية. |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | عمر جلسة المتصفح القياسية وملف ارتباط تذكّرني. |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | حد المعدل الأساسي في الدقيقة لـ API (لمسارات Web3 ميزانية `10` وللتحقق `6` في الدقيقة). |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | الاسم المضمّن في رسالة توقيع Web3 واللغة الافتراضية والمنطقة الزمنية. |
| **`Metarang_API`** | *(فارغ)* | مضيف متارنغ العلوي للتحقق من تسجيل المحفظة عبر `POST /api/wallets/registered` (عند تركه فارغاً تُجيب المحافظ المجهولة بـ `502`). |
| **`METARANG_LOCAL_FIXTURES`** | *(فارغ)* | مسار التجهيزات المحلية المنشأة عبر `cmd/seed-local`؛ مرفوض في staging/production. |
| **`LARAVEL_MYSQL_DSN`** | *(فارغ)* | سلسلة اتصال للقراءة فقط لمصدر Laravel تُستخدم حصراً مع `cmd/import`. |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *(فارغ)* | أسماء ملفات الارتباط القديمة وتُفعّل فقط بعد استيراد جلسات Laravel ومطابقة `APP_KEY`. |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | يختار التسليم المحلي للملفات `file` أو `smtp` عبر طابور `cmd/worker` المتين (`sync` للتطوير فقط). |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | مضيف ومنفذ وتشفير SMTP (`tls` لـ STARTTLS أو `ssl` لـ TLS الضمني أو `none` محلياً). |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *(فارغ)* / *(فارغ)* / `accounts@example.com` / `IRPSC` | بيانات مصادقة SMTP وهوية المرسل الصادر. |

---

## ٧. حوكمة البوابات الأربع الصارمة دون تجاوز (`ci-actions@v2`)

يخضع كل طلب سحب (`Pull Request`) يستهدف `main` أو `staging` لسير العمل `.github/workflows/metarang-core.yml` الذي يستدعي **`WORLD-OF-METARANG/ci-actions@v2`** عبر **٤ بوابات صارمة دون استثناء (`Zero-Override`)**:

1. **`governance` (`reusable-pr-governance.yml@v2`):** تفرض الالتزامات التقليدية (`Conventional Commits`) وتوقيع `git commit -s` (DCO) ومعرّف مواطن صالحاً (`HM-\d{4,10}`) وربط `Task-UID` في `WORLD-OF-METARANG/task-hub` وتأكيد إقرارات DCO وترخيص `AGPL-3.0`.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) و`domain-pr-gates`:** تنفّذ البناء الحتمي لـ Go (`go build`) والفحص الساكن (`go vet ./...`) واختبارات السباق (`go test -race ./...`) وبوابات النطاق التخصصية.
3. **`security-gate` (`reusable-security-gate.yml@v2`):** تشغّل فحص الأسرار `Gitleaks` والتحليل الساكن `Semgrep SAST` وفحص ثغرات الاعتماديات `Trivy` وتثبيت SHA من ٤٠ محرفاً لإجراءات GitHub الخارجية ونهايات الأسطر `LF` وتحظر تماماً توجيهات كتم الماسحات الأمنية المضمّنة في الشيفرة.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** تشغّل `gemini-spec-hard-gate` للتحقق من مطابقة مخرجات طلب السحب لمواصفات المهمة المرتبطة في `task-hub`.

> **ملاحظة تدقيق تحصين CI (`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`):** وثّق مسح `AUDIT-v2026.12.19-R3` ثلاثة بنود معالجة P0 في CI لمستودع `sso-core`: (١) تحديث `ai-spec-gate.needs` في السطر ٣٧ من `.github/workflows/metarang-core.yml` من `[governance]` إلى `[governance, security-gate]` لضمان الاصطفاف المتسلسل للذكاء الاصطناعي وتجنّب أخطاء `429`؛ (٢) تقليص صلاحيات `write` العليا إلى أقل امتياز على مستوى كل مهمة؛ و(٣) إزالة ١٩ تعليقاً قديماً لكتم أدوات التحليل الساكن في ملفات Go.

---

## ٨. سير عمل Issue-First في `task-hub` ونسب نقاط XP وروابط الخزائن الحوكمية الخمس

تُحظر الالتزامات المباشرة على الفرع `main`. تتبع جميع المساهمات الهندسية والأمنية والتوثيقية بروتوكول Issue-First في **عالم متارنغ** لتسجيل رصيد موثّق في **سجل نقاط الخبرة العادل (`XP Equity Ledger`)**:

1. **البدء من `Task-UID` معتمد:** اختر أو اربط قضية نشطة في [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) تحتوي على كتلة `METARANG-HUB-META` صالحة — مثل القضية الأم للموجة الثالثة [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) (`MR-README-03-WAVE3`) المرتبطة بالقضية الفرعية [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53)، أو خارطة طريق المعالجة (`MR-SSO-01` حتى `MR-SSO-05`).
2. **التحقق من نطاق التأثير عبر المستودعات:** قبل تعديل أي عقد OAuth أو ادعاء JWT أو ملف ارتباط جلسة أو ترحيل مخطط، راجع `GEMINI.md` ولقطة `code-graph/snapshots/repos/sso-core.symbols.json` والأثر على النظراء `sso-web` و`shared-sdk` و`shared-contracts` و`core-microservices` و`ci-actions`.
3. **توقيع الالتزامات وتكافؤ اللغات السبع والتسليم ثنائي اللغة:** وقّع كل التزام بـ `git commit -s` (بنهايات أسطر `LF` صارمة)، ووثّق المخرجات باللغتين الإنجليزية والفارسية في `docs/tasks/<TASK-UID>/README.md`، وحافظ على التزامن الكامل بين `README.md` وملفات `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md`، وأدرج `Task-UID` و`Citizen-ID` و`Closes WORLD-OF-METARANG/sso-core#<issue>` في نص طلب السحب.
4. **التنسيق في مجموعة عمل Bale المرتبطة:** يُرسل الموجّه الآلي لأحداث GitHub (`WORLD-OF-METARANG/github-bale-router`) الإشعارات إلى `repo:sso-core` (`team_chat_id: 5893559597`).
5. **روابط الخزائن الحوكمية الرسمية الخمس:**
   - **الخزينة ١ — `audit-engine` (الملف الجنائي والتحليل الآلي):** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **الخزينة ٢ — `code-graph` (لقطة رموز AST):** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **الخزينة ٣ — `repo-topology` (طوبولوجيا ٤٠ مستودعاً وسياق الوكيل):** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **الخزينة ٤ — `executive-specs` (ميثاق المعمارية التنفيذية):** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **الخزينة ٥ — `metarang-media` (ملف اكتشاف GEO):** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## مخطط الحوكمة الحي وطوبولوجيا المستودعات وجدول البيانات المركزي

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **الدور المعماري والطبقة:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **مسار التسليم GOV-STAGE-11:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **مستودعات مستوى التحكم الحوكمي:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [الدستور الحي `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **المزودون الأعلى (Upstream):** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **المستهلكون الأدنى (أقران `LOCKSTEP`):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **الخوارزميات الأساسية المسجلة (`GOV-ALGO-10`):** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [السجل المركزي](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **جدول Google المركزي ذو 10 علامات تبويب (روابط مباشرة للتعليق):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->

</div>
