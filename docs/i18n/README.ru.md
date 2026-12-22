<!-- METARANG-7LANG-HEADER-START -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ru-RU" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Официальные языки (7/7):** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **Архитектурная роль (`backend-distributed` · `REPO-020`):** Конституционное ядро единого входа Time-Tunnel Single Sign-On (`SSO`) и поставщика идентификации (`accounts.irpsc.com`) на Go (`1.26.12`), обеспечивающее аутентификацию граждан, выпуск `RS256 JWT`, потоки OAuth с кодом авторизации и PKCE, привязку Web3-кошельков Ethereum (`personal_sign`, `BIP-62 Low-S`), авторитетные сессии MySQL 8.4 и совместимость миграции с Laravel Passport в 40-репозиторной экосистеме **Метавселенная Метаранг**.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `sso-core` (`Ядро Time-Tunnel SSO и Identity Provider`)

Конституционный Go-бэкенд единого входа (`SSO`) и управления идентификацией для 40-репозиторной открытой экосистемы **Метавселенная Метаранг** (`GNU AGPL-3.0-only`), спроектированный как независимый сервис (`net/http` + MySQL 8.4 + опциональный Redis 7 + тестовый движок SQLite), обслуживающий `accounts.irpsc.com` и аутентифицирующий порталы, API и метавселенские среды исполнения в гипермасштабе (целевой масштаб `100M+` одновременных граждан).

> **Уведомление о безопасности и публичном репозитории:** Никогда не публикуйте учетные данные, производственные конфигурации, закрытые ключи подписи RSA или дампы баз данных в задачах, Pull Request или публичных ветках. Сообщайте о предполагаемых уязвимостях конфиденциально согласно [`SECURITY.md`](../../SECURITY.md).

---

## 1. Архитектурная роль и 4D-таксономия управления

`WORLD-OF-METARANG/sso-core` (`REPO-020`, исторический Go-модуль `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`) является **конституционным центром идентификации уровня Tier-0 (`Tier-0-Constitutional`)** экосистемы **Метавселенная Метаранг**. Сервис управляет учетными данными граждан, браузерными сессионными cookie (`paradise_session`), подписанным подтверждением электронной почты, Web3-аутентификацией кошельков (`secp256k1` `personal_sign`), кодами авторизации OAuth, ротацией refresh-токенов с отзывом семейства грантов при повторе через `FOR UPDATE`, токенами доступа `RS256`, медиафайлами профиля/KYC и контролируемой миграцией из Laravel Passport. Все метрики ниже проверены напрямую на базовом коммите `cf378af1fedb8160ec6d28642aad169631602e00` (`AUDIT-v2026.12.19-R3`).

| Измерение управления | Подтвержденное значение (Ground-Truth) | Канонический источник |
| :--- | :--- | :--- |
| **ID репозитория и Go-модуль** | `REPO-020` · `WORLD-OF-METARANG/sso-core` (`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`, `go1.26.12`) | `go.mod`, `audit-engine/catalog/index-40-repos.json` |
| **Измерение 1 — Научная ветвь** | `backend-distributed` (Распределенный бэкенд и архитектура идентификации) | `audit-engine/catalog/index-40-repos.json` |
| **Измерение 2 — Плоскость исполнения** | `Backend-Go-Laravel` (`go-http-oauth21-sso-core`) | `audit-engine/catalog/index-40-repos.json` |
| **Измерение 3 — Уровень критичности** | `Tier-0-Constitutional` (Корневой центр идентификации граждан) | `audit-engine/catalog/index-40-repos.json` |
| **Измерение 4 — Версия аудита и готовность** | `AUDIT-v2026.12.19-R3` · Оценка готовности **`83%`** | Хранилище аудита `audit-engine` |
| **Базовый коммит SHA (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **Масштаб кодовой базы** | **`218`** отслеживаемых файлов (`0` бинарников `.pyc`) · **`21,521`** нетестовых строк кода (`27,231` всего строк кода) в **`125`** нетестовых модулях | Прямое AST- и git-сканирование `origin/main` |
| **Экспортированные публичные символы** | **`311`** проиндексированных символов AST / workflow | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **Набор автоматических тестов** | **`51`** тестовый файл Go (`126` функций `Test*` верхнего уровня, `10` подтестов `t.Run`, `5,710` строк тестов); требуется инструментарий Go `1.26`; 0 тестов для 5 из 7 бинарников `cmd/*` и 9 из 10 файлов `internal/infrastructure/cache` | Прямой форензик-аудит тестового набора |
| **Лицензия и владелец кода** | `AGPL-3.0-only` · Глобальный CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **Атомарно-связанные узлы (`Atomic-Lock Peers`)** | `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices`, `ci-actions` | Граф межрепозиторных зависимостей |
| **Основные домены и рабочая группа Bale** | `accounts.irpsc.com`, `world.metarang.com` · Группа Bale `repo:sso-core` (`team_chat_id: 5893559597`) | `github-bale-router/kv-seed.json` |

---

## 2. Межрепозиторная архитектура и топология исполнения

Репозиторий `sso-core` полностью отделен от своего персидского RTL-фронтенда на Next.js 16 (`WORLD-OF-METARANG/sso-web`) и не требует Node.js для сборки, тестирования или развертывания. `sso-web` проксирует браузерные запросы аутентификации по маршрутам того же источника (`/api/*`, `/oauth/*`, `/web3/*`, `/sanctum/csrf-cookie`, `/storage/*`, `/email/verify/*`), тогда как сервисы-потребители (`core-microservices`, `shop-3d-api`, `faqhub-api`, `world-3d-server`) и клиентская библиотека `shared-sdk` опираются на OAuth и токены `RS256 JWT`. База MySQL 8.4 остается единственным авторитетным источником истины для паролей, сессий и отзывов даже при включенном кэшировании Redis 7.

### 2.1 Блок-схема межрепозиторной топологии и радиуса воздействия

```mermaid
flowchart LR
    subgraph Clients["Клиенты SSO и потребители"]
        SSOWEB["sso-web (Next.js 16)\nSame-Origin прокси"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\nОчередь почты 5с + полуночная очистка"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\nЕдиный статический RSA-ключ (план JWKS)"]
    end

    subgraph Data["Хранилище и внешние сервисы"]
        MYSQL["MySQL 8.4\nПользователи · OAuth · Сессии · RateLimits"]
        REDIS["Redis 7 (опционально)\nRead-through кэш пользователей/профилей"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / файловая очередь почты"]
    end

    SSOWEB -->|"Cookie + CSRF + OAuth"| API
    SDK -. "Расхождение scope (openid/citizen:read)" .-> API
    APPS -->|"RS256 Bearer и OAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### 2.2 Диаграмма последовательности Time-Tunnel SSO и OAuth

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as Браузер / кошелек гражданина
    participant Web as sso-web (Next.js прокси)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login или Web3 personal_sign (/api/web3/verify)
    Web->>API: Передача Cookie + заголовков Origin/CSRF
    API->>DB: Проверка bcrypt / secp256k1 BIP-62 Low-S и создание сессии
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: Точная проверка redirect_uri и сохранение кода SHA-256 (TTL 5 мин)
    API-->>Citizen: 302 Redirect (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, аутентификация клиента)
    API->>DB: SELECT ... FOR UPDATE (повтор отзывает все семейство гранта)
    API->>Cache: Инвалидация/обновление записи пользователя в кэше
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## 3. Анатомия кодовой базы, ключевые модули и экспортированные символы

Кодовая база организована в соответствии с чистой слоистой архитектурой Go (`cmd/` -> `internal/transport/httpapi/` -> `internal/application/` -> `internal/domain/` -> `internal/infrastructure/`), включает **`125`** нетестовых модулей и **`311`** экспортированных символов со 100% параметризованными SQL-запросами (`?`) и белым списком динамических идентификаторов (`QuoteIdentifier`).

### 3.1 Исполняемые бинарники (`cmd/*`)

| Путь бинарника | LOC | Эксплуатационная ответственность |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | Основной HTTP API-сервер (`:8080`), связывающий MySQL, опциональный Redis, подписант RSA JWT, верификатор Web3, почтовую очередь, Swagger UI 5.34.0 и корректное завершение (`45s` в Compose). |
| **`cmd/worker/main.go`** | `133` | Отказоустойчивый фоновый воркер, опрашивающий таблицу `mail_outbox` каждые 5 секунд для отправки SMTP с повторами, а также выполняющий полуночную очистку истекших токенов и сессий. |
| **`cmd/migrate/main.go`** | `~60` | Версионированный инициализатор схемы MySQL (`utf8mb4_general_ci`) и мигратор, вызывающий `mysql.Migrate`. |
| **`cmd/manage/main.go`** | `~140` | Административный CLI для создания OAuth-клиентов (`client:create --name --redirect-uri [--public]`) и контролируемой очистки истекших записей (`cleanup [--apply]`). |
| **`cmd/import/main.go`** | `~110` | Контролируемый импортер снимков Laravel Passport, локальных медиафайлов и файловых сессий (`--apply`, `--media-root`, `--sessions-root`, `--session-lifetime`, `--source-timezone`), по умолчанию в режиме dry-run. |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | Генератор синтетических данных для локальной разработки (`METARANG_LOCAL_FIXTURES`); строго запрещен в staging/production. |
| **`cmd/testdb/main.go`** | `~45` | Менеджер эфемерных баз данных Playwright E2E, строго ограниченный шаблоном `^paradise_e2e_[0-9]+_[0-9]+$` (поддерживает `--drop`). |

### 3.2 Ключевые внутренние пакеты и экспортированные символы

| Путь модуля | LOC | Основные экспортированные символы | Архитектурная ответственность и меры безопасности |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`, `New` | HTTP-маршрутизатор, извлечение IP клиента по `TRUSTED_PROXY_CIDRS`, проверки CORS/Origin, middleware сессий, `/healthz`, `/readyz` и хуки ограничения частоты. |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`, `WriteHeader`, `Write` | Обработчики веб-форм и браузерных контрактов Sanctum, совместимых с Laravel (`/login`, `/register`, `/password/*`, `/sanctum/csrf-cookie`). |
| **`internal/transport/httpapi/oauth.go`** и **`oauth_consent.go`** | `499` | *(HTTP-обработчики)* | `/oauth/authorize`, `/api/oauth/authorize`, `/oauth/token`, `/oauth/revoke`, проверка согласия и форматирование ответов Laravel Passport. |
| **`internal/transport/httpapi/profile.go`**, **`contracts.go`** и **`web3.go`** | `565` | *(HTTP-обработчики)* | Учетная запись гражданина (`/api/account`), профиль/KYC, загрузка аватаров и документов, подтверждение email и эндпоинты Web3-вызовов/подписей. |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | Отдает встроенный Swagger UI `5.34.0` (`/` и `/swagger/`) и `openapi_operations.json` (`/openapi.json`, OpenAPI 3.0.3, только чтение). |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`, `SkipsAuthorization`, `SupportsGrant`, `Authorization`, `OAuthCode`, `OAuthTokens`, `TokenPair`, `GrantIdentity`, `AccessSigner`, `OAuthRepository`, `OAuth`, `OAuthError` | Выпуск кодов авторизации OAuth (5-минутный TTL с SHA-256), проверка PKCE, политика согласия, ротация refresh-токенов и отзыв. |
| **`internal/application/auth.go`** | `292` | `Auth`, `Digest`, `Register`, `Login`, `LoginRemember`, `AuthenticatePassword`, `StartSession`, `StartSessionFor`, `Authenticate`, `Logout`, `SendVerification`, `ForgotPassword` | Регистрация, вход по паролю, remember-me, жизненный цикл сессий, верификация почты и сброс пароля. |
| **`internal/application/web3.go`** | `346` | `Web3`, `VerifyOutcome`, `LoginNonce`, `LaravelLoginNonce`, `LinkNonce`, `LaravelLinkNonce`, `Link`, `Verify` | Одноразовые nonce-вызовы, вход и привязка Ethereum-кошельков, проверка регистрации кошелька в Метаранг (`POST /api/wallets/registered`). |
| **`internal/application/ports.go`**, **`profile.go`** и **`legacy_sessions.go`** | `301` | `Accounts`, `Sessions`, `Actions`, `Passwords`, `Mailer`, `PasswordSafety`, `Wallets`, `Challenges`, `Profiles`, `Profile`, `Update`, `Get`, `UpdateAvatar`, `LegacyCookieDecoder`, `RestoreLegacyCookie` | Порты чистой архитектуры, оркестрация профилей и восстановление унаследованных cookie/remember-сессий Laravel. |
| **`internal/domain/account.go`**, **`profile.go`** и **`media.go`** | `315` | `Validation`, `User`, `ValidateIdentity`, `ValidatePassword`, `PersonalInfo`, `ValidNationalCode`, `Media`, `PublicProfile`, `ValidateImage`, `ValidateDocument` | Чистые доменные правила валидации (контрольная сумма иранского национального кода, политика паролей, проверки MIME и размера файлов). |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`, `LoadJWT`, `SignAccess`, `VerifyAccess`, `MarshalJSON`, `UnmarshalJSON` | Строгая подпись и проверка `RS256 JWT`, устойчивая к атакам `alg:none` и подмене ключей `HS256`. |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | Восстановление подписи Ethereum `personal_sign` (`EIP-191`) через `btcec/v2` (`secp256k1`) со строгим отклонением пластичности **BIP-62 Low-S**. |
| **`internal/infrastructure/security/laravel_cookie.go`** и **`php_session.go`** | `276` | `DecodeCookie`, `ParseLaravelFileSession`, `LaravelPasswordMAC`, `SessionGuardHash`, `ParsePHPSession` | Дешифрование cookie Laravel AES-256-CBC и разбор сериализованных файловых сессий PHP при миграции. |
| **`internal/infrastructure/mysql/*`** (`store.go`, `migrate.go`, `oauth.go`, `web3.go`, `operations.go`, `login_limits.go`, `import*.go`) | `2,540` | `Store`, `DSN`, `Open`, `Migrate`, `ExchangeOAuthCode`, `RotateOAuthRefresh`, `UserByWallet`, `EnqueueMail`, `CheckRate`, `ReserveLoginAttempt`, `ImportLaravelWithOptions` | Авторитетное хранилище MySQL 8.4 с защитой от повтора `SELECT ... FOR UPDATE`, корзинами rate-limit, очередью почты и импортером Laravel. |
| **`internal/infrastructure/cache/*`**, **`sqlite/*`** и **`mail/smtp.go`** | `983` | `cache.Store`, `users.{ByID,ByEmail,SessionUser}`, `sqlite.{Store,Open,SavePersonalInfo}`, `mail.SMTP.{Send,SendMultipart}` | Опциональный read-through кэш Redis 7, тестовое хранилище на чистом Go SQLite (`modernc.org/sqlite`) и адаптер доставки почты SMTP/файл. |

**Ключевые зависимости Go (`go.mod`):** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`, `github.com/go-sql-driver/mysql v1.10.1`, `github.com/joho/godotenv v1.5.1`, `github.com/redis/go-redis/v9 v9.23.0`, `golang.org/x/crypto v0.59.0`, `modernc.org/sqlite v1.62.0` и тестовая зависимость `github.com/alicebob/miniredis/v2 v2.40.0`.

---

## 4. Матрица верификации контрактов, OAuth 2.1, JWKS, `shared-sdk` и `auth_bridge.proto`

Межрепозиторная форензик-проверка (`AUDIT-v2026.12.19-R3`) относительно `WORLD-OF-METARANG/sso-web`, `WORLD-OF-METARANG/shared-sdk`, `WORLD-OF-METARANG/shared-contracts` и `WORLD-OF-METARANG/core-microservices` фиксирует текущее состояние паритета и активные пакеты исправлений:

| Поверхность контракта и верификации | Фактическое состояние на `origin/main` (`cf378af1fedb`) | Отслеживаемый `Task-UID` |
| :--- | :--- | :---: |
| **Паритет прокси и JSON с `sso-web`** | Тесно согласован с `sso-web/src/proxy.ts` (`/api/*`, `/oauth/*`, `/web3/*`, `/sanctum/csrf-cookie`, `/storage/*`, `/email/verify/*`) и JSON-контрактами `User`/`PersonalInfo`. Незарегистрированный обработчик `publicUser` (`httpapi/server.go:294`) является мертвым кодом. | **Согласован** (`DEBT-SSO-01`) |
| **Паритет контракта с `shared-sdk` (`./sso`)** | **КРИТИЧЕСКОЕ РАСХОЖДЕНИЕ:** `shared-sdk/src/sso/timeTunnelClient.ts` запрашивает scope `['openid','profile','citizen:read']` на `/oauth/authorize`, тогда как `application/oauth.go:171` отклоняет любой непустой scope на `/oauth/authorize` и отвергает `openid`/`citizen:read` везде; `passportTokens()` (`httpapi/oauth.go:333`) опускает поля `scope`, `citizen_id` и `sub`, ожидаемые в `timeTunnelClient.ts:143-152`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **РЕАЛИЗОВАНО НА `0%`:** Отсутствуют gRPC-сервер, protobuf-заглушки и RPC-методы `VerifyAccessToken` / `IntrospectCitizenSession`, соответствующие `shared-contracts/proto/canonical/v1/auth_bridge.proto`. | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **Паритет OpenAPI 3.0.3 / 3.1** | Файл `internal/transport/httpapi/openapi_operations.json` (`54` операции, OpenAPI 3.0.3) побайтно совпадает с `shared-contracts/openapi/sso-core/openapi_operations.json`, но пропускает `7` зарегистрированных маршрутов (`/logout`, `/email/verification-notification`, 5 маршрутов `/oauth/device*`), ошибочно утверждает об отключении `password grant` (`L708`) и расходится по телу `POST /api/oauth/authorize`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **Соответствие OAuth 2.1 и PKCE** | **Не соответствует (`SEC-SSO-03`):** Принимает уязвимый метод PKCE `plain` (`application/oauth.go:160,203-205`), делает PKCE необязательным для конфиденциальных клиентов (`L161`), оставляет активным устаревший `grant_type=password` (`httpapi/oauth.go:246,264-314`) и позволяет `POST /api/oauth/authorize` обходить проверку `auth_token` сессии. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **RS256 JWT, JWKS и ротация ключей** | **Частично (`SEC-SSO-04`):** Строго проверяет `alg`/`typ` для `RS256` (`jwt.go:115`), но не включает `kid`, `iss` и `citizen_id`, загружает лишь один статический RSA-ключ (без кольца ротации), не публикует `/.well-known/jwks.json` и `/.well-known/openid-configuration`, а `OAuth.Revoke()` завершается ошибкой на истекших JWT без отзыва родительского гранта/refresh-токена. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **Защита от SQLi и параметризация** | **100% параметризовано:** Привязанные параметры `?` во всех запросах `mysql/*` и `sqlite/*`; динамические идентификаторы проходят `QuoteIdentifier` (`^[A-Za-z0-9_]+$`). В DSN MySQL отсутствует переключатель TLS и жестко задан `MaxOpenConns(10)`. | `MR-SSO-04` / `MR-SSO-05` |
| **Закоммиченные SQL-дампы (`SEC-SSO-01`)** | **КРИТИЧНО:** Три полных дампа MySQL `--all-databases` (`~15.3 MB`: `mysql_backup_2026-11-06_10-21-27.sql`, `ssogo-backup.sql`, `ssogo-backup.sql.gz`) отслеживаются на `origin/main`, раскрывая `8,207` bcrypt-хешей, `8,202` email, KYC `personal_infos`, секреты `oauth_clients` и активные токены. Требуется очистка истории git и полная ротация секретов. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### 4.1 Реестр активного форензик-исправления безопасности и гипермасштабирования

| ID аудита | Критичность | Расположение | Краткая цель исправления | Плановый `Task-UID` |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`, `ssogo-backup.sql`, `ssogo-backup.sql.gz` | Удалить все три SQL-дампа из `main` и истории git; ротировать все скомпрометированные секреты БД, OAuth, сессий, `APP_KEY` и RSA. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`, `contracts.go:187-199`, `web_contracts.go:357-365` | Применить ограничение частоты по IP/аккаунту ко всем маршрутам `isLegacyWeb` и устранить оракул перебора email (`422`) в `POST /password/email`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`, `httpapi/oauth.go:152-182,246,264-314` | Запретить PKCE `plain`, сделать `S256` обязательным для всех клиентов, отключить `grant_type=password` и привязать `POST /api/oauth/authorize` к `auth_token`. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`, `httpapi/server.go:55-110`, `application/oauth.go:359-369` | Добавить `kid`/`iss`/`citizen_id`, кольцо ротации ключей, `/.well-known/jwks.json`, `/.well-known/openid-configuration` и отзыв гранта для истекших JWT. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` + 19 устаревших комментариев в Go | Добавить `security-gate` в `ai-spec-gate.needs`, сузить права workflow до минимально необходимых и удалить 19 комментариев подавления статического анализа. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`, `profile.go:191-195`, `cache/cache.go:37,161`, `cmd/worker` | Требовать подтвержденный email в `POST /api/web3/verify`, ограничить загрузку аватара через `http.MaxBytesReader` + `RemoveAll()`, исключить `password_hash` из Redis, учитывать `s.secure` в cookie и требовать SMTP TLS в `cmd/worker`. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`, `httpapi/server.go`, `mysql/{store,cleanup}.go` | Устранить 7–9 SQL-запросов (2–3 `FOR UPDATE`) на каждый аутентифицированный GET переносом rate-limit и сессий в Redis, дедупликацией 3-кратной проверки сессии, настройкой `MaxOpenConns` и очисткой устаревших строк `rate_limits`/`mail_outbox`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`, `cache/*`, `go.mod`, `cmd/api/main.go:123` | Добавить модульные и контрактные тесты для `cmd/*`, `cache/*`, `shared-sdk` и OpenAPI 3.1; учитывать `APP_LOCALE` вместо жесткого `'fa'`; удалить мертвый обработчик `publicUser`. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### 4.2 Примеры использования API и CLI

```bash
# 1. Проверка жизнеспособности, готовности зависимостей (MySQL/Redis) и спецификации OpenAPI 3.0.3
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# 2. Создание публичного PKCE OAuth-клиента через cmd/manage
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# 3. Обмен кода авторизации с проверкой PKCE S256
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# 4. Запрос профиля аутентифицированного гражданина и отзыв токена
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## 5. Точные команды установки, миграции, сборки и тестирования

**Требования:** Go **`1.26.12`** (указан в `go.mod`), MySQL **`8.0.13+`** или **`8.4`** (выделенная база данных), опциональный Redis **`7`** и SMTP-сервер при `MAIL_MAILER=smtp`.

```bash
# 1. Настройка локального окружения (никогда не используйте производственные секреты)
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# 2. Инициализация и обновление схемы MySQL (создает базу utf8mb4_general_ci и таблицы)
go run ./cmd/migrate

# 3. Запуск HTTP API-сервера (:8080) и асинхронного воркера почты/очистки при SMTP
go run ./cmd/api
go run ./cmd/worker

# 4. Опционально: пробный прогон контролируемого импорта снимка Laravel Passport (источник read-only)
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# 5. Опционально: генерация локальных синтетических фикстур (строго заблокировано в staging/production)
go run ./cmd/seed-local

# 6. Сборка всех производственных и операционных бинарников
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# 7. Статический анализ и запуск тестов Go (только на изолированном тестовом MySQL)
go vet ./...
go test ./...
go test -race ./...
```

### Стеки развертывания Docker Compose

- **Полный управляемый бэкенд-стек (`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`):**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **Переопределение публикации порта для Dokploy (`compose.dokploy.yaml`):**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **Только бэкенд с внешними MySQL/Redis (`docker-compose.yml`):**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## 6. Матрица конфигурации окружения и среды выполнения

Файл `.env.example` является авторитетной спецификацией всех поддерживаемых переменных. Переменные окружения процесса и CI всегда имеют приоритет над `.env`; `ENV_FILE` загружает явный файл конфигурации и немедленно завершает запуск ошибкой при его отсутствии.

| Переменная | Значение по умолчанию (`.env.example`) | Назначение и эксплуатационные ограничения |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | Режим работы (`development`, `staging`, `production`). В staging/production фикстуры отклоняются и по умолчанию требуется HTTPS. |
| **`ENV_FILE`** | *(не задано)* | Опциональный явный путь к dotenv-файлу (например, `deploy/production.env`); при недоступности запуск прерывается. |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | Адрес прослушивания `cmd/api` (`0.0.0.0:8080` в контейнерах). |
| **`PUBLIC_URL`** | `http://localhost:3000` | Браузерный origin фронтенда (`sso-web`), проверяемый для cookie, CSRF/Origin и OAuth-коллбэков. |
| **`ALLOW_INSECURE_HTTP`** | `false` | В production должен оставаться `false`; явно разрешает HTTP `PUBLIC_URL` только при `true`. |
| **`TRUSTED_PROXY_CIDRS`** | *(пусто)* | Список CIDR доверенных прокси, которым разрешено передавать клиентский IP. |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | Хост и TCP-порт авторитетного сервера MySQL 8.4. |
| **`MYSQL_DATABASE`** | `paradise` | Имя выделенной схемы (`^[a-zA-Z0-9_]+$`). Никогда не направляйте тесты в рабочую БД. |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *(пусто)* | Учетные данные MySQL с минимальными привилегиями из хранилища секретов. |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *(пусто)* / `0` | Опциональный кэш Redis 7; при недоступности `cmd/api` пишет предупреждение и работает только с MySQL. |
| **`REDIS_USER_TTL_MINUTES`** | `10` | Время жизни read-through кэша пользователя в минутах. |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | Путь к закрытому ключу RSA для подписи `RS256 JWT` (повторно используйте ключ Laravel для сохранения публичной идентичности). |
| **`APP_KEY`** | *(пусто — в dev создается `var/app.key`)* | Ключ подписи, совместимый с Laravel (включая `base64:`), для подписанных URL и декодирования старых cookie/сессий. |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *(1 год по умолчанию Passport)* | Опциональные положительные Go-длительности жизни токенов доступа, обновления и персональных токенов. |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | Время жизни стандартной браузерной сессии и cookie remember-me. |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | Базовый лимит запросов API в минуту (для Web3 выделен отдельный бюджет `10`/мин, для верификации — `6`/мин). |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | Название приложения в сообщении подписи Web3, локаль по умолчанию (`fa`) и часовой пояс. |
| **`Metarang_API`** | *(пусто)* | Вышестоящий хост Метаранг для проверки регистрации неизвестных Web3-кошельков через `POST /api/wallets/registered` (без него неизвестные кошельки возвращают `502`). |
| **`METARANG_LOCAL_FIXTURES`** | *(пусто)* | Путь к локальным фикстурам, создаваемым `cmd/seed-local`; запрещен в staging/production. |
| **`LARAVEL_MYSQL_DSN`** | *(пусто)* | Read-only DSN исходной базы Laravel, используемый только `cmd/import`. |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *(пусто)* | Имена унаследованных cookie, включаемые только после импорта файловых сессий Laravel и совпадения `APP_KEY`. |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | Выбор локальной файловой доставки `file` или `smtp` через надежную очередь `cmd/worker` (`sync` только для разработки). |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | Хост, порт и шифрование SMTP (`tls` STARTTLS, `ssl` неявный TLS или `none` локально). |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *(пусто)* / *(пусто)* / `accounts@example.com` / `IRPSC` | Учетные данные SMTP-аутентификации и реквизиты отправителя. |

---

## 7. Четырехступенчатое управление без исключений `ci-actions@v2` (Zero-Override)

Каждый Pull Request в ветки `main` или `staging` контролируется файлом `.github/workflows/metarang-core.yml`, вызывающим **`WORLD-OF-METARANG/ci-actions@v2`** через **4 обязательных строгих шлюза (`Zero-Override`)**:

1. **`governance` (`reusable-pr-governance.yml@v2`):** Проверяет Conventional Commits, подпись `git commit -s` (DCO), валидный `Citizen-ID` (`HM-\d{4,10}`), привязку к `Task-UID` в `WORLD-OF-METARANG/task-hub` и отметки DCO/AGPL-3.0.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) и `domain-pr-gates`:** Выполняет детерминированную компиляцию Go (`go build`), статический анализ (`go vet ./...`), тесты с детектором гонок (`go test -race ./...`) и доменные проверки PR.
3. **`security-gate` (`reusable-security-gate.yml@v2`):** Запускает поиск секретов `Gitleaks`, статический анализ `Semgrep SAST`, проверку уязвимостей зависимостей `Trivy`, контроль 40-символьной фиксации SHA сторонних GitHub Actions, проверку окончаний строк `LF` и полный запрет встроенных директив подавления сканеров безопасности.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** Выполняет `gemini-spec-hard-gate` для проверки соответствия результатов Pull Request спецификации связанной задачи в `task-hub`.

> **Примечание аудита по усилению CI (`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`):** Форензик-проверка `AUDIT-v2026.12.19-R3` зафиксировала три P0-пункта в CI `sso-core`: (1) обновить `ai-spec-gate.needs` в `.github/workflows/metarang-core.yml` (строка 37) с `[governance]` на `[governance, security-gate]` для последовательной очереди ИИ без ошибок `429`; (2) ограничить верхнеуровневые права `write` принципом наименьших привилегий на уровне отдельных задач; (3) удалить 19 устаревших комментариев подавления статического анализа в исходных файлах Go.

---

## 8. Процесс Issue-First в `task-hub`, начисление XP и 5 хранилищ управления

Прямые коммиты в `main` запрещены. Все инженерные, защитные и документационные вклады следуют протоколу Issue-First экосистемы **Метавселенная Метаранг** для верифицируемого начисления в **реестре справедливости XP (`XP Equity Ledger`)**:

1. **Начинайте с утвержденного `Task-UID`:** Выберите или свяжите активную задачу в [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) с валидным блоком `METARANG-HUB-META` — например, родительскую задачу Wave 3 [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) (`MR-README-03-WAVE3`) и подзадачу [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53), либо дорожную карту исправлений P0/P1 (`MR-SSO-01`–`MR-SSO-05`).
2. **Оцените межрепозиторный радиус воздействия:** Перед изменением любого OAuth-контракта, поля JWT, сессионной cookie или миграции схемы проверьте `GEMINI.md`, снимок `code-graph/snapshots/repos/sso-core.symbols.json` и влияние на узлы `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices` и `ci-actions`.
3. **Подпись DCO, паритет 7 языков и двуязычная передача:** Подписывайте каждый коммит `git commit -s` (только окончания `LF`), документируйте результаты на английском и персидском в `docs/tasks/<TASK-UID>/README.md`, поддерживайте синхронность `README.md` с `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` и указывайте `Task-UID`, `Citizen-ID` и `Closes WORLD-OF-METARANG/sso-core#<issue>` в описании PR.
4. **Координация в рабочей группе Bale:** Автоматический маршрутизатор событий GitHub (`WORLD-OF-METARANG/github-bale-router`) уведомляет группу `repo:sso-core` (`team_chat_id: 5893559597`).
5. **Перекрестные ссылки на все 5 официальных хранилищ управления:**
   - **Хранилище 1 — `audit-engine` (Форензик-досье и машинный анализ):** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **Хранилище 2 — `code-graph` (Снимок символов AST):** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **Хранилище 3 — `repo-topology` (Топология 40 репозиториев и контекст агента):** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **Хранилище 4 — `executive-specs` (Архитектурная хартия):** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **Хранилище 5 — `metarang-media` (Досье GEO-индексации):** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## Живой граф управления, межрепозиторной топологии и Master Sheet

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **Каноническая роль и слой:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **Маршрут доставки GOV-STAGE-11:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **Репозитории плоскости управления:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Живая Конституция `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Поставщики вверх по потоку (Upstream):** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **Потребители вниз по потоку (`LOCKSTEP`):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Каталогизированные алгоритмы ядра (`GOV-ALGO-10`):** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [Центральный реестр](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Единая таблица Master Google Sheet (10 вкладок, публичные ссылки):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
