<!-- METARANG-7LANG-HEADER-START -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / sso-core" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/sso-core" />
  <meta itemprop="programmingLanguage" content="Go 1.26.12, OAuth 2.1, RS256 JWT, MySQL 8.4, Redis 7" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="tr-TR" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Resmi Diller (7/7):** [English](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/docs/i18n/README.ja.md)
> **Mimari Rol (`backend-distributed` · `REPO-020`):** 40 depoluk **Metarang Açık Kaynak Metaverse** ekosisteminde vatandaş kimlik doğrulaması, `RS256 JWT` üretimi, OAuth yetkilendirme kodu ve PKCE akışları, Ethereum Web3 cüzdan bağlama (`personal_sign`, `BIP-62 Low-S`), MySQL 8.4 yetkili oturumları ve Laravel Passport geçiş uyumluluğunu yöneten Go (`1.26.12`) tabanlı anayasal Zaman Tüneli Tek Oturum Açma (`Time-Tunnel SSO`) ve Kimlik Sağlayıcı Çekirdeği (`accounts.irpsc.com`).
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `sso-core` (`Time-Tunnel SSO ve Kimlik Sağlayıcı Çekirdeği`)

40 depoluk **Metarang Açık Kaynak Metaverse** ekosistemi (`GNU AGPL-3.0-only`) için Go ile geliştirilmiş anayasal kimlik sağlayıcı ve Tek Oturum Açma (`SSO`) arka ucu. Tamamen ayrıştırılmış bir arka uç servisi (`net/http` + MySQL 8.4 + isteğe bağlı Redis 7 + SQLite test motoru) olarak `accounts.irpsc.com` alan adına hizmet verir ve `100M+` eşzamanlı vatandaş hiper-ölçek hedefiyle tüm portalları, API'leri ve metaverse çalışma zamanlarını doğrular.

> **Güvenlik Bildirimi ve Açık Depo Uyarısı:** Kimlik bilgilerini, üretim yapılandırma dosyalarını, özel RSA imzalama anahtarlarını veya veritabanı yedeklerini asla Issue, Pull Request veya herkese açık dallara eklemeyin. Şüpheli güvenlik açıklarını yalnızca [`SECURITY.md`](../../SECURITY.md) yönergelerine uygun biçimde gizli olarak bildirin.

---

## 1. Mimari Rol ve 4 Boyutlu Yönetişim Taksonomisi (4D Taxonomy)

`WORLD-OF-METARANG/sso-core` (`REPO-020`, eski Go modül yolu `github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`), **Metarang Açık Kaynak Metaverse** ekosisteminin **Katman-0 Anayasal Kimlik Otoritesi (`Tier-0-Constitutional`)** konumundadır. Vatandaş parolaları, tarayıcı oturum çerezleri (`paradise_session`), imzalı e-posta doğrulaması, Web3 cüzdan doğrulaması (`secp256k1` `personal_sign`), OAuth yetkilendirme kodları, `FOR UPDATE` tekrar-saldırısı aile iptaliyle yenileme belirteci (refresh token) rotasyonu, `RS256` erişim belirteçleri, profil/KYC medya yönetimi ve kontrollü Laravel Passport veri aktarımı bu deponun sorumluluğundadır. Aşağıdaki tüm metrikler `cf378af1fedb8160ec6d28642aad169631602e00` (`AUDIT-v2026.12.19-R3`) temel işlemine karşı doğrudan doğrulanmıştır.

| Yönetişim Boyutu | Doğrulanmış Temel Değer (Ground-Truth) | Resmi Referans |
| :--- | :--- | :--- |
| **Depo Kimliği ve Go Modülü** | `REPO-020` · `WORLD-OF-METARANG/sso-core` (`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`, `go1.26.12`) | `go.mod`, `audit-engine/catalog/index-40-repos.json` |
| **Boyut 1 — Bilim Dalı** | `backend-distributed` (Dağıtık Arka Uç ve Kimlik Mimarisi) | `audit-engine/catalog/index-40-repos.json` |
| **Boyut 2 — Yürütme Düzlemi** | `Backend-Go-Laravel` (`go-http-oauth21-sso-core`) | `audit-engine/catalog/index-40-repos.json` |
| **Boyut 3 — Kritiklik Katmanı** | `Tier-0-Constitutional` (Kök Vatandaş Kimlik Otoritesi) | `audit-engine/catalog/index-40-repos.json` |
| **Boyut 4 — Denetim Sürümü ve Hazırlık** | `AUDIT-v2026.12.19-R3` · **`83%`** Denetim Hazırlık Puanı | `audit-engine` Adli Denetim Kasası |
| **Temel Commit SHA (`origin/main`)** | `cf378af1fedb8160ec6d28642aad169631602e00` | `git rev-parse origin/main` |
| **Kod Tabanı Boyutu** | **`218`** takip edilen dosya (`0` `.pyc` ikilisi) · **`125`** test-dışı modülde **`21,521`** test-dışı kod satırı (toplam **`27,231`** kod satırı) | `origin/main` doğrudan AST ve git taraması |
| **Dışa Aktarılan Genel Semboller** | **`311`** dizinlenmiş AST / iş akışı sembolü | `code-graph/snapshots/repos/sso-core.symbols.json` |
| **Otomatik Test Paketi** | **`51`** Go test dosyası (`126` üst düzey `Test*` fonksiyonu, `10` `t.Run` alt testi, `5,710` test satırı); Go `1.26` araç zinciri gerektirir; 7 `cmd/*` ikilisinden 5'inde ve 10 `internal/infrastructure/cache` dosyasından 9'unda test yoktur | Doğrudan test paketi adli denetimi |
| **Lisans ve Kod Sahipliği** | `AGPL-3.0-only` · Küresel CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **Atomik Kilit Eşleri (`Atomic-Lock Peers`)** | `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices`, `ci-actions` | Depolar arası bağımlılık ağı |
| **Ana Alan Adları ve Bale Grubu** | `accounts.irpsc.com`, `world.metarang.com` · Bale Çalışma Grubu `repo:sso-core` (`team_chat_id: 5893559597`) | `github-bale-router/kv-seed.json` |

---

## 2. Depolar Arası Mimari ve Yürütme Topolojisi

`sso-core`, Next.js 16 tabanlı Farsça RTL kullanıcı arayüzünden (`WORLD-OF-METARANG/sso-web`) tamamen ayrıştırılmıştır; derlemek, test etmek veya dağıtmak için Node.js gerektirmez. `sso-web`, tarayıcı kimlik doğrulama trafiğini aynı kaynak (same-origin) proxy yolları (`/api/*`, `/oauth/*`, `/web3/*`, `/sanctum/csrf-cookie`, `/storage/*`, `/email/verify/*`) üzerinden iletirken, alt servisler (`core-microservices`, `shop-3d-api`, `faqhub-api`, `world-3d-server`) ve `shared-sdk` çalışma zamanı OAuth ile `RS256 JWT` kimlik beyanlarına dayanır. Redis 7 önbelleklemesi etkinleştirildiğinde bile kimlik bilgileri, oturumlar ve iptaller için tek yetkili kaynak MySQL 8.4 olmaya devam eder.

### 2.1 Depolar Arası Topoloji ve Etki Alanı Akış Diyagramı

```mermaid
flowchart LR
    subgraph Clients["SSO İstemcileri ve Tüketici Servisler"]
        SSOWEB["sso-web (Next.js 16)\nSame-Origin Proxy"]
        SDK["shared-sdk (./sso)\nTimeTunnelSsoClient"]
        APPS["core-microservices · shop-3d-api\nfaqhub-api · world-3d-server"]
    end

    subgraph SSOCore["sso-core (Go 1.26.12 · REPO-020)"]
        API["cmd/api (:8080)\nhttpapi · OAuth · Web3 · Profile"]
        WRK["cmd/worker\n5sn E-posta Kuyruğu + Gece Yarısı Temizliği"]
        CLI["cmd/migrate · cmd/manage\ncmd/import · cmd/seed-local · cmd/testdb"]
        JWT["security.JWT (RS256)\nTek Statik RSA Anahtarı (JWKS Yol Haritası)"]
    end

    subgraph Data["Kalıcı Veri ve Harici Doğrulama"]
        MYSQL["MySQL 8.4\nYetkili Kullanıcılar · OAuth · Oturumlar · RateLimits"]
        REDIS["Redis 7 (İsteğe Bağlı)\nOkuma Önbelleği (Kullanıcı/Profil)"]
        META["Metarang API\nPOST /api/wallets/registered"]
        SMTP["SMTP / Dosya E-posta Kuyruğu"]
    end

    SSOWEB -->|"Çerez + CSRF + OAuth"| API
    SDK -. "Kapsam Sapması (openid/citizen:read)" .-> API
    APPS -->|"RS256 Bearer ve OAuth"| API
    API --> JWT
    API --> MYSQL
    API --> REDIS
    API --> META
    WRK --> MYSQL
    WRK --> SMTP
    CLI --> MYSQL
```

### 2.2 Zaman Tüneli SSO Kimlik Doğrulama ve OAuth Yetkilendirme Sıralaması

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as Vatandaş Tarayıcısı / Cüzdanı
    participant Web as sso-web (Next.js Proxy)
    participant API as sso-core (cmd/api :8080)
    participant DB as MySQL 8.4 (FOR UPDATE)
    participant Cache as Redis 7

    Citizen->>Web: POST /login veya Web3 personal_sign (/api/web3/verify)
    Web->>API: Çerez + Origin/CSRF Başlıklarını İlet
    API->>DB: bcrypt / secp256k1 BIP-62 Low-S Doğrula ve Oturum Oluştur
    API-->>Web: Set-Cookie paradise_session (HttpOnly, Secure, Lax)
    Citizen->>API: GET /oauth/authorize (client_id, redirect_uri, PKCE)
    API->>DB: Birebir redirect_uri doğrula ve SHA-256 yetki kodunu sakla (5dk TTL)
    API-->>Citizen: 302 Yönlendirme (?code=...&state=...)
    Citizen->>API: POST /oauth/token (code, code_verifier, istemci doğrulaması)
    API->>DB: SELECT ... FOR UPDATE (tekrar kullanımı tüm yetki ailesini iptal eder)
    API->>Cache: Kullanıcı önbellek kaydını geçersiz kıl/yenile
    API-->>Citizen: { token_type: Bearer, expires_in, access_token (RS256), refresh_token }
```

---

## 3. Kod Tabanı Anatomisi, Temel Modüller ve Dışa Aktarılan Semboller

Kod tabanı katmanlı Go temiz mimarisini (`cmd/` -> `internal/transport/httpapi/` -> `internal/application/` -> `internal/domain/` -> `internal/infrastructure/`) izler; **`125`** test-dışı modül, **`311`** dışa aktarılan sembol, %100 parametreli SQL sorguları (`?`) ve izin listeli dinamik tanımlayıcılar (`QuoteIdentifier`) içerir.

### 3.1 Yürütülebilir İkililer (`cmd/*`)

| İkili Yolu | LOC | Operasyonel Sorumluluk |
| :--- | :---: | :--- |
| **`cmd/api/main.go`** | `203` | Ana HTTP API sunucusu (`:8080`); MySQL, isteğe bağlı Redis, RSA JWT imzalayıcı, Web3 doğrulayıcı, e-posta kuyruğu, gömülü Swagger UI 5.34.0 ve zarif kapanma (`45s` Compose süresi) bileşenlerini bağlar. |
| **`cmd/worker/main.go`** | `133` | Her 5 saniyede bir MySQL `mail_outbox` tablosunu tarayarak yeniden denemeli SMTP gönderimi yapan ve gece yarısı süresi dolan belirteç/oturumları temizleyen kalıcı arka plan işçisi. |
| **`cmd/migrate/main.go`** | `~60` | `mysql.Migrate` çağırarak sürüm kontrollü MySQL şeması (`utf8mb4_general_ci`) başlatan ve yükselten araç. |
| **`cmd/manage/main.go`** | `~140` | OAuth istemci oluşturma (`client:create --name --redirect-uri [--public]`) ve kontrollü süre sonu temizliği (`cleanup [--apply]`) için yönetici CLI aracı. |
| **`cmd/import/main.go`** | `~110` | Kontrollü Laravel Passport anlık görüntü, yerel medya ve dosya oturumu aktarıcısı (`--apply`, `--media-root`, `--sessions-root`, `--session-lifetime`, `--source-timezone`); varsayılan olarak dry-run çalışır. |
| **`cmd/seed-local/main.go`** + `check.go` | `270` | Yerel geliştirme için sentetik veri üreteci (`METARANG_LOCAL_FIXTURES`); staging ve production ortamlarında kesinlikle reddedilir. |
| **`cmd/testdb/main.go`** | `~45` | Yalnızca `^paradise_e2e_[0-9]+_[0-9]+$` veritabanı adlarını kabul eden izole geçici Playwright E2E veritabanı yöneticisi (`--drop` destekler). |

### 3.2 Çekirdek İç Paketler ve Dışa Aktarılan Semboller

| Modül Yolu | LOC | Başlıca Dışa Aktarılan Semboller | Mimari Sorumluluk ve Güvenlik Kontrolleri |
| :--- | :---: | :--- | :--- |
| **`internal/transport/httpapi/server.go`** | `540` | `Server`, `New` | HTTP yönlendirici, `TRUSTED_PROXY_CIDRS` CIDR yürüyüşlü istemci IP çözümleyici, CORS/Origin kontrolleri, oturum ara yazılımı, `/healthz`, `/readyz` ve hız sınırlama kancaları. |
| **`internal/transport/httpapi/web_contracts.go`** | `585` | `Header`, `WriteHeader`, `Write` | Laravel uyumlu web formu ve Sanctum tarayıcı sözleşme işleyicileri (`/login`, `/register`, `/password/*`, `/sanctum/csrf-cookie`). |
| **`internal/transport/httpapi/oauth.go`** ve **`oauth_consent.go`** | `499` | *(HTTP işleyicileri)* | `/oauth/authorize`, `/api/oauth/authorize`, `/oauth/token`, `/oauth/revoke`, onay doğrulaması ve Laravel Passport belirteç yanıt biçimlendirmesi. |
| **`internal/transport/httpapi/profile.go`**, **`contracts.go`** ve **`web3.go`** | `565` | *(HTTP işleyicileri)* | Vatandaş hesabı (`/api/account`), KYC profili/kişisel bilgiler, avatar/belge yükleme, e-posta doğrulaması ve Web3 nonce/imza uç noktaları. |
| **`internal/transport/httpapi/swagger.go`** | `116` | `HandleFunc` | Gömülü salt-okunur Swagger UI `5.34.0` (`/` ve `/swagger/`) ile `openapi_operations.json` (`/openapi.json`, OpenAPI 3.0.3) belgesini sunar. |
| **`internal/application/oauth.go`** | `384` | `OAuthClient`, `SkipsAuthorization`, `SupportsGrant`, `Authorization`, `OAuthCode`, `OAuthTokens`, `TokenPair`, `GrantIdentity`, `AccessSigner`, `OAuthRepository`, `OAuth`, `OAuthError` | OAuth yetkilendirme kodu üretimi (5 dakika SHA-256 TTL), PKCE doğrulaması, onay politikası, yenileme belirteci rotasyonu ve iptal mantığı. |
| **`internal/application/auth.go`** | `292` | `Auth`, `Digest`, `Register`, `Login`, `LoginRemember`, `AuthenticatePassword`, `StartSession`, `StartSessionFor`, `Authenticate`, `Logout`, `SendVerification`, `ForgotPassword` | Kayıt, parola girişi, beni hatırla (remember-me), oturum yaşam döngüsü, e-posta doğrulama ve parola sıfırlama iş akışları. |
| **`internal/application/web3.go`** | `346` | `Web3`, `VerifyOutcome`, `LoginNonce`, `LaravelLoginNonce`, `LinkNonce`, `LaravelLinkNonce`, `Link`, `Verify` | Tek kullanımlık sınama nonce'ları, Ethereum cüzdan girişi/bağlama ve Metarang cüzdan kayıt sorgusu (`POST /api/wallets/registered`). |
| **`internal/application/ports.go`**, **`profile.go`** ve **`legacy_sessions.go`** | `301` | `Accounts`, `Sessions`, `Actions`, `Passwords`, `Mailer`, `PasswordSafety`, `Wallets`, `Challenges`, `Profiles`, `Profile`, `Update`, `Get`, `UpdateAvatar`, `LegacyCookieDecoder`, `RestoreLegacyCookie` | Temiz mimari depo portları, profil orkestrasyonu ve eski Laravel çerez/remember-token oturum kurtarma. |
| **`internal/domain/account.go`**, **`profile.go`** ve **`media.go`** | `315` | `Validation`, `User`, `ValidateIdentity`, `ValidatePassword`, `PersonalInfo`, `ValidNationalCode`, `Media`, `PublicProfile`, `ValidateImage`, `ValidateDocument` | Saf alan doğrulama kuralları (İran ulusal kimlik numarası sağlama toplamı, parola politikası, görsel/belge MIME ve boyut kontrolleri). |
| **`internal/infrastructure/security/jwt.go`** | `158` | `JWT`, `LoadJWT`, `SignAccess`, `VerifyAccess`, `MarshalJSON`, `UnmarshalJSON` | `alg:none` ve `HS256` anahtar karıştırma saldırılarına karşı bağışık katı `RS256 JWT` imzalama ve doğrulama. |
| **`internal/infrastructure/security/web3.go`** | `103` | `VerifyWalletSignature` | `btcec/v2` (`secp256k1`) ile Ethereum `personal_sign` (`EIP-191`) imza kurtarma ve katı **BIP-62 Low-S** esneklik reddi. |
| **`internal/infrastructure/security/laravel_cookie.go`** ve **`php_session.go`** | `276` | `DecodeCookie`, `ParseLaravelFileSession`, `LaravelPasswordMAC`, `SessionGuardHash`, `ParsePHPSession` | Geçiş sürecinde AES-256-CBC Laravel çerez çözme ve serileştirilmiş PHP dosya oturumu ayrıştırma. |
| **`internal/infrastructure/mysql/*`** (`store.go`, `migrate.go`, `oauth.go`, `web3.go`, `operations.go`, `login_limits.go`, `import*.go`) | `2,540` | `Store`, `DSN`, `Open`, `Migrate`, `ExchangeOAuthCode`, `RotateOAuthRefresh`, `UserByWallet`, `EnqueueMail`, `CheckRate`, `ReserveLoginAttempt`, `ImportLaravelWithOptions` | `SELECT ... FOR UPDATE` tekrar korumalı yetkili MySQL 8.4 kalıcılık katmanı, hız sınırlama kovaları, kalıcı e-posta kutusu ve Laravel aktarıcısı. |
| **`internal/infrastructure/cache/*`**, **`sqlite/*`** ve **`mail/smtp.go`** | `983` | `cache.Store`, `users.{ByID,ByEmail,SessionUser}`, `sqlite.{Store,Open,SavePersonalInfo}`, `mail.SMTP.{Send,SendMultipart}` | İsteğe bağlı Redis 7 okuma önbelleği, saf Go SQLite (`modernc.org/sqlite`) test deposu ve SMTP/dosya e-posta adaptörü. |

**Temel Go Bağımlılıkları (`go.mod`):** `github.com/btcsuite/btcd/btcec/v2 v2.5.1`, `github.com/go-sql-driver/mysql v1.10.1`, `github.com/joho/godotenv v1.5.1`, `github.com/redis/go-redis/v9 v9.23.0`, `golang.org/x/crypto v0.59.0`, `modernc.org/sqlite v1.62.0` ve test bağımlılığı `github.com/alicebob/miniredis/v2 v2.40.0`.

---

## 4. Sözleşmeler, OAuth 2.1, JWKS, `shared-sdk` ve `auth_bridge.proto` Doğrulama Matrisi

`WORLD-OF-METARANG/sso-web`, `WORLD-OF-METARANG/shared-sdk`, `WORLD-OF-METARANG/shared-contracts` ve `WORLD-OF-METARANG/core-microservices` depolarına karşı gerçekleştirilen adli doğrulama (`AUDIT-v2026.12.19-R3`), mevcut uyumluluk durumunu ve etkin iyileştirme paketlerini şeffaf biçimde belgeler:

| Sözleşme / Doğrulama Yüzeyi | `origin/main` (`cf378af1fedb`) Üzerindeki Gerçek Durum | Takip `Task-UID` |
| :--- | :--- | :---: |
| **`sso-web` Proxy ve JSON Uyumu** | `sso-web/src/proxy.ts` (`/api/*`, `/oauth/*`, `/web3/*`, `/sanctum/csrf-cookie`, `/storage/*`, `/email/verify/*`) ve `User`/`PersonalInfo` JSON sözleşmeleriyle sıkı uyumlu; kayıtlı olmayan `publicUser` işleyicisi (`httpapi/server.go:294`) ölü koddur. | **Uyumlu** (`DEBT-SSO-01`) |
| **`shared-sdk` (`./sso`) Sözleşme Uyumu** | **KIRICI SAPMA:** `shared-sdk/src/sso/timeTunnelClient.ts`, `/oauth/authorize` üzerinde `['openid','profile','citizen:read']` kapsamlarını isterken `application/oauth.go:171` `/oauth/authorize` üzerinde boş olmayan her kapsamı ve tüm uçlarda `openid`/`citizen:read` değerlerini reddeder; `passportTokens()` (`httpapi/oauth.go:333`) `timeTunnelClient.ts:143-152` tarafından beklenen `scope`, `citizen_id` ve `sub` alanlarını döndürmez. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`CanonicalAuthBridgeService` (`auth_bridge.proto`)** | **`0%` UYGULANDI:** `shared-contracts/proto/canonical/v1/auth_bridge.proto` ile eşleşen gRPC dinleyicisi, protobuf taslakları veya `VerifyAccessToken` / `IntrospectCitizenSession` RPC'leri henüz yoktur. | `MR-SSO-03-CANONICAL-AUTH-BRIDGE-GRPC` |
| **OpenAPI 3.0.3 / 3.1 Sözleşme Uyumu** | `internal/transport/httpapi/openapi_operations.json` (`54` işlem, OpenAPI 3.0.3) dosyası `shared-contracts/openapi/sso-core/openapi_operations.json` ile bayt-düzeyinde özdeştir ancak `7` kayıtlı rotayı (`/logout`, `/email/verification-notification`, 5 `/oauth/device*` rotası) atlar, `L708`'de parola akışının kapalı olduğunu hatalı bildirir ve `POST /api/oauth/authorize` gövdesinde ayrışır. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **OAuth 2.1 ve PKCE Duruşu** | **Uyumsuz (`SEC-SSO-03`):** Zayıflatılabilir `plain` PKCE yöntemini kabul eder (`application/oauth.go:160,203-205`), gizli istemciler için PKCE'yi isteğe bağlı bırakır (`L161`), kullanımdan kalkmış `grant_type=password` akışını açık tutar (`httpapi/oauth.go:246,264-314`) ve `POST /api/oauth/authorize` ucunun oturuma bağlı `auth_token` onay kontrolünü atlamasına izin verir. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **RS256 JWT, JWKS ve Anahtar Rotasyonu** | **Kısmi (`SEC-SSO-04`):** Katı `RS256` `alg`/`typ` kontrolü uygular (`jwt.go:115`), ancak `kid`, `iss` ve `citizen_id` alanlarını içermez, yalnızca tek statik RSA anahtarı yükler (anahtar halkası rotasyonu yoktur), `/.well-known/jwks.json` veya `/.well-known/openid-configuration` sunmaz ve `OAuth.Revoke()` süresi dolmuş JWT'lerde başarısız olarak üst yetki/yenileme ailesini iptal etmez. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **SQL Enjeksiyonu ve Parametrelendirme** | **`100%` Parametreli:** Tüm `mysql/*` ve `sqlite/*` sorgularında `?` bağlama parametreleri; dinamik adlarda `QuoteIdentifier` (`^[A-Za-z0-9_]+$`). MySQL DSN'inde TLS anahtarı yoktur ve `MaxOpenConns(10)` sabit kodlanmıştır. | `MR-SSO-04` / `MR-SSO-05` |
| **Depoya Eklenmiş SQL Yedekleri (`SEC-SSO-01`)** | **KRİTİK:** Üç tam MySQL `--all-databases` yedeği (`~15.3 MB`: `mysql_backup_2026-11-06_10-21-27.sql`, `ssogo-backup.sql`, `ssogo-backup.sql.gz`) `origin/main` üzerinde izlenmektedir ve `8,207` bcrypt özetini, `8,202` e-postayı, KYC `personal_infos` kayıtlarını, `oauth_clients` sırlarını ve etkin belirteçleri ifşa eder. Acil git geçmişi temizliği ve tam sır rotasyonu gerektirir. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |

### 4.1 Etkin Adli Güvenlik ve Hiper-Ölçek İyileştirme Kaydı

| Denetim ID | Önem | Konum | Kısa İyileştirme Hedefi | Planlanan `Task-UID` |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-SSO-01`** | **CRITICAL** | `mysql_backup_2026-11-06_10-21-27.sql`, `ssogo-backup.sql`, `ssogo-backup.sql.gz` | Üç SQL yedeğini `main` ve git geçmişinden tamamen temizle; ifşa olan tüm DB, OAuth, oturum, `APP_KEY` ve RSA sırlarını yenile. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-02`** | **HIGH** | `httpapi/server.go:457-458`, `contracts.go:187-199`, `web_contracts.go:357-365` | Tüm `isLegacyWeb` rotalarında IP/hesap hız sınırlamasını zorunlu kıl ve `POST /password/email` ucundaki `422` e-posta numaralandırma açığını kapat. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`SEC-SSO-03`** | **HIGH** | `application/oauth.go:160-161,203-205,276-279`, `httpapi/oauth.go:152-182,246,264-314` | PKCE `plain` yöntemini reddet, tüm istemciler için `S256` zorunlu kıl, `grant_type=password` akışını kapat ve `POST /api/oauth/authorize` ucunu `auth_token` onayına bağla. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-04`** | **HIGH** | `security/jwt.go:20,85-86`, `httpapi/server.go:55-110`, `application/oauth.go:359-369` | `kid`/`iss`/`citizen_id`, çoklu anahtar rotasyon halkası, `/.well-known/jwks.json`, `/.well-known/openid-configuration` ve süresi dolmuş JWT için yetki iptali ekle. | `MR-SSO-02-OAUTH21-JWKS-AND-SDK-CONTRACT` |
| **`SEC-SSO-05`** | **HIGH** | `.github/workflows/metarang-core.yml:16-20,37` + Go dosyalarında 19 eski yorum | `ai-spec-gate.needs` listesine `security-gate` ekle, iş akışı izinlerini en az yetki ilkesine daralt ve 19 satır içi statik analiz bastırma yorumunu kaldır. | `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING` |
| **`SEC-SSO-06`** | **MEDIUM** | `httpapi/web3.go:62-81`, `profile.go:191-195`, `cache/cache.go:37,161`, `cmd/worker` | `POST /api/web3/verify` ucunda doğrulanmış e-posta şart koş, avatar yüklemelerini `http.MaxBytesReader` + `RemoveAll()` ile sınırla, `password_hash` alanını Redis önbelleğinden çıkar, çerezlerde `s.secure` bayrağına uy ve `cmd/worker` içinde SMTP TLS zorunlu kıl. | `MR-SSO-04-SECURITY-HARDENING-RATE-LIMIT-WEB3` |
| **`PERF-SSO-01`** | **HIGH** | `cache/{rate,sliding_sessions,users,cache}.go`, `httpapi/server.go`, `mysql/{store,cleanup}.go` | Hız sınırlama ve kayan oturum sıcak yolunu Redis'e taşıyarak her doğrulanmış GET başına 7–9 MySQL sorgusunu (2–3 `FOR UPDATE` yazması) ve 3x oturum tekrarını gider, `MaxOpenConns` ayarını yapılandırılabilir yap ve eski `rate_limits`/`mail_outbox` satırlarını temizle. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |
| **`TEST-SSO-01`** / **`DEBT-SSO-01`** | **MEDIUM** | `cmd/*`, `cache/*`, `go.mod`, `cmd/api/main.go:123` | `cmd/*`, `cache/*`, `shared-sdk` ve OpenAPI 3.1 için birim/sözleşme testleri ekle; sabit `'fa'` yerine `APP_LOCALE` değerini uygula; ölü `publicUser` işleyicisini kaldır. | `MR-SSO-05-REDIS-HOTPATH-PERF-AND-TESTS` |

### 4.2 API ve CLI Kullanım Örnekleri

```bash
# 1. Süreç canlılığı, bağımlılık hazırlığı (MySQL/Redis) ve canlı OpenAPI 3.0.3 belgesi
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/openapi.json | jq '.info'

# 2. cmd/manage üzerinden herkese açık PKCE OAuth istemcisi oluşturma
go run ./cmd/manage client:create \
  --name "MetaRang Web Portal" \
  --redirect-uri "https://world.metarang.com/auth/callback" \
  --public

# 3. PKCE S256 doğrulayıcı ile yetkilendirme kodunu belirteçlerle takas etme
curl -X POST http://127.0.0.1:8080/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "client_id=<CLIENT_ID>" \
  -d "redirect_uri=https://world.metarang.com/auth/callback" \
  -d "code=<AUTH_CODE>" \
  -d "code_verifier=<PKCE_VERIFIER>"

# 4. Doğrulanmış vatandaş hesabını sorgulama ve belirteç iptali
curl -H "Authorization: Bearer <ACCESS_TOKEN>" http://127.0.0.1:8080/api/account
curl -X POST http://127.0.0.1:8080/oauth/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=<ACCESS_OR_REFRESH_TOKEN>"
```

---

## 5. Kesin Kurulum, Şema Göçü, Derleme ve Test Komutları

**Ön Koşullar:** Go **`1.26.12`** (`go.mod` içinde tanımlı araç zinciri), MySQL **`8.0.13+`** veya **`8.4`** (ayrılmış veritabanı), isteğe bağlı Redis **`7`** ve `MAIL_MAILER=smtp` kullanıldığında bir SMTP sunucusu.

```bash
# 1. Yerel ortamı yapılandırın (asla üretim kimlik bilgilerini kullanmayın)
cp .env.example .env
export MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=paradise_go

# 2. MySQL şemasını başlatın veya yükseltin (utf8mb4_general_ci veritabanı ve tabloları oluşturur)
go run ./cmd/migrate

# 3. HTTP API sunucusunu (:8080) ve SMTP kullanılıyorsa asenkron e-posta/temizlik işçisini başlatın
go run ./cmd/api
go run ./cmd/worker

# 4. İsteğe bağlı: salt-okunur Laravel Passport kaynağından kontrollü dry-run aktarım testi
go run ./cmd/import --media-root ../SSO-Paradise-Supply-Chain/storage/app

# 5. İsteğe bağlı: yerel geliştirme için sentetik test verisi üretin (staging/production ortamında engellenir)
go run ./cmd/seed-local

# 6. Tüm üretim ve operasyon ikililerini derleyin
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage ./cmd/import ./cmd/seed-local ./cmd/testdb

# 7. Statik analiz ve otomatik Go testlerini çalıştırın (yalnızca izole geçici MySQL ile)
go vet ./...
go test ./...
go test -race ./...
```

### Docker Compose Dağıtım Yığınları

- **Tam yönetilen arka uç yığını (`compose.yaml` — MySQL 8.4 + Redis 7 + `migrate` + `api` + `worker`):**
  ```bash
  docker compose -f compose.yaml up -d --build
  ```
- **Dokploy API port açma geçersiz kılması (`compose.dokploy.yaml`):**
  ```bash
  docker compose -f compose.yaml -f compose.dokploy.yaml up -d --build
  ```
- **Harici MySQL/Redis ile yalnızca arka uç dağıtımı (`docker-compose.yml`):**
  ```bash
  docker compose -f docker-compose.yml up -d --build
  ```

---

## 6. Ortam ve Çalışma Zamanı Yapılandırma Matrisi

`.env.example`, desteklenen tüm çalışma zamanı değişkenlerinin resmi tanımıdır. Süreç ve CI ortam değişkenleri her zaman `.env` dosyasını geçersiz kılar; `ENV_FILE` tanımlandığında açıkça o dosyayı yükler ve dosya okunamazsa başlangıcı hemen durdurur.

| Değişken | Varsayılan (`.env.example`) | Amaç ve Operasyonel Koruma Kuralları |
| :--- | :--- | :--- |
| **`APP_ENV`** | `development` | Çalışma modu (`development`, `staging`, `production`). Staging/production yerel test verilerini reddeder ve varsayılan olarak HTTPS zorunlu kılar. |
| **`ENV_FILE`** | *(ayarlanmamış)* | İsteğe bağlı açık dotenv yolu (ör. `deploy/production.env`); okunamazsa başlangıç başarısız olur. |
| **`HTTP_ADDR`** | `127.0.0.1:8080` | `cmd/api` dinleme adresi (konteynerlerde `0.0.0.0:8080`). |
| **`PUBLIC_URL`** | `http://localhost:3000` | Çerezler, CSRF/Origin kontrolleri ve OAuth geri çağrıları için doğrulanan tarayıcı ön uç kaynağı (`sso-web`). |
| **`ALLOW_INSECURE_HTTP`** | `false` | Üretimde `false` kalmalıdır; yalnızca `true` yapıldığında HTTPS olmayan `PUBLIC_URL` adresine izin verir. |
| **`TRUSTED_PROXY_CIDRS`** | *(boş)* | CIDR yürüyüşüyle istemci IP başlıklarını iletmeye yetkili güvenilir proxy CIDR listesi. |
| **`MYSQL_HOST` / `MYSQL_PORT`** | `127.0.0.1` / `3306` | Yetkili MySQL 8.4 sunucu adresi ve TCP portu. |
| **`MYSQL_DATABASE`** | `paradise` | Ayrılmış şema adı (`^[a-zA-Z0-9_]+$`). Testleri asla üretim şemalarına yönlendirmeyin. |
| **`MYSQL_USER` / `MYSQL_PASSWORD`** | `root` / *(boş)* | Dağıtım sır kasasından enjekte edilen en az yetkili MySQL kimlik bilgileri. |
| **`REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB`** | `127.0.0.1:6379` / *(boş)* / `0` | İsteğe bağlı Redis 7 önbelleği; erişilemezse `cmd/api` uyarı yazar ve yalnızca MySQL moduna geçer. |
| **`REDIS_USER_TTL_MINUTES`** | `10` | Kullanıcı başına okuma önbelleği yaşam süresi (dakika). |
| **`OAUTH_PRIVATE_KEY_PATH`** | `var/oauth-private.key` | `RS256 JWT` imzalama için RSA özel anahtar yolu (genel anahtar kimliğini korumak için mevcut Laravel anahtarı yeniden kullanılabilir). |
| **`APP_KEY`** | *(boş — geliştirmede `var/app.key` üretir)* | İmzalı URL'ler ve eski çerez/oturum çözümü için Laravel uyumlu imzalama anahtarı (`base64:` öneki dahil). |
| **`OAUTH_ACCESS_TTL` / `OAUTH_REFRESH_TTL` / `OAUTH_PERSONAL_TTL`** | *(Laravel Passport 1 yıl varsayılanı)* | Erişim, yenileme ve kişisel belirteç ömürleri için isteğe bağlı pozitif Go süreleri. |
| **`SESSION_TTL` / `REMEMBER_SESSION_TTL`** | `2h` / `9600h` | Standart tarayıcı oturumu ve beni hatırla çerezi süreleri. |
| **`RATE_LIMIT_PER_MINUTE`** | `60` | Dakika başına temel API hız limiti (Web3 için `10`/dk, doğrulama için `6`/dk ayrı bütçeler). |
| **`APP_NAME` / `APP_LOCALE` / `APP_TIMEZONE`** | `Laravel` / `fa` / `Asia/Tehran` | Web3 imza iletisindeki marka adı, varsayılan dil (`fa`) ve saat dilimi. |
| **`Metarang_API`** | *(boş)* | Bilinmeyen Web3 cüzdanlarını `POST /api/wallets/registered` üzerinden doğrulayan üst Metarang sunucusu (boşken bilinmeyen cüzdanlar `502` döner). |
| **`METARANG_LOCAL_FIXTURES`** | *(boş)* | `cmd/seed-local` tarafından oluşturulan geliştirme verisi yolu; staging/production ortamında reddedilir. |
| **`LARAVEL_MYSQL_DSN`** | *(boş)* | Yalnızca Laravel geçişinde `cmd/import` tarafından kullanılan salt-okunur kaynak DSN. |
| **`LARAVEL_SESSION_COOKIE` / `LARAVEL_REMEMBER_COOKIE`** | *(boş)* | Yalnızca Laravel dosya oturumları aktarıldıktan ve `APP_KEY` eşleştirildikten sonra etkinleştirilen eski çerez adları. |
| **`MAIL_MAILER` / `MAIL_QUEUE` / `MAIL_DIRECTORY`** | `file` / `async` / `var/mail` | Yerel `file` çıktısını veya `cmd/worker` kalıcı kuyruğu üzerinden `smtp` gönderimini seçer (`sync` yalnızca geliştirme içindir). |
| **`MAIL_HOST` / `MAIL_PORT` / `MAIL_ENCRYPTION`** | `localhost` / `587` / `tls` | SMTP sunucusu, portu ve aktarım güvenliği (`tls` STARTTLS, `ssl` örtük TLS veya yerelde `none`). |
| **`MAIL_USERNAME` / `MAIL_PASSWORD` / `MAIL_FROM_ADDRESS` / `MAIL_FROM_NAME`** | *(boş)* / *(boş)* / `accounts@example.com` / `IRPSC` | Kimlik doğrulamalı SMTP bilgileri ve giden gönderici kimliği. |

---

## 7. Sıfır İstisnalı 4 Kapılı `ci-actions@v2` Yönetişimi (`Zero-Override`)

`main` veya `staging` dallarını hedefleyen her Pull Request, **`WORLD-OF-METARANG/ci-actions@v2`** motorunu çağıran `.github/workflows/metarang-core.yml` tarafından **4 zorunlu Sıfır İstisnalı Sert Kapıdan** geçirilir:

1. **`governance` (`reusable-pr-governance.yml@v2`):** Conventional Commits standardını, `git commit -s` DCO imzasını, geçerli `Citizen-ID` (`HM-\d{4,10}`) kimliğini, bağlantılı `WORLD-OF-METARANG/task-hub` `Task-UID` kaydını ve DCO/AGPL-3.0 lisans onaylarını zorunlu kılar.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) ve `domain-pr-gates`:** Deterministik Go derlemesi (`go build`), statik inceleme (`go vet ./...`), yarış koşullu birim testleri (`go test -race ./...`) ve alan bazlı PR kapılarını çalıştırır.
3. **`security-gate` (`reusable-security-gate.yml@v2`):** `Gitleaks` sır taraması, `Semgrep SAST`, `Trivy` bağımlılık/konteyner CVE kontrolleri, üçüncü taraf GitHub Action'lar için 40 karakterlik Commit SHA sabitleme, `LF` satır sonu denetimi yürütür ve satır içi güvenlik tarayıcı bastırma yönergelerini kesinlikle yasaklar.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** PR teslimatlarının bağlantılı `task-hub` teknik şartnamesiyle uyumunu doğrulamak için `gemini-spec-hard-gate` kapısını çalıştırır.

> **Etkin CI Sertleştirme Denetim Notu (`SEC-SSO-05` / `MR-SSO-01-DUMP-PURGE-AND-CI-HARDENING`):** `AUDIT-v2026.12.19-R3` adli taraması `sso-core` CI yapısında üç P0 düzeltme maddesi kaydetmiştir: (1) sıralı yapay zekâ kuyruklamasını sağlamak ve Gemini `429` çakışmalarını önlemek amacıyla `.github/workflows/metarang-core.yml` (37. satır) içindeki `ai-spec-gate.needs` değerinin `[governance]` yerine `[governance, security-gate]` yapılması; (2) üst düzey geniş `write` izinlerinin görev bazlı en az yetkiye daraltılması; ve (3) Go kaynak dosyalarındaki 19 eski satır içi statik analiz bastırma yorumunun kaldırılması.

---

## 8. `task-hub` Issue-First İş Akışı, XP Atfı ve 5 Yönetişim Kasası

`main` dalına doğrudan commit atılması yasaktır. Tüm mühendislik, güvenlik ve dokümantasyon katkıları, **XP Eşitlik Defteri (`XP Equity Ledger`)** üzerinde doğrulanabilir kredi kazanmak için **Metarang Açık Kaynak Metaverse** Issue-First protokolünü izler:

1. **Onaylı bir `Task-UID` ile Başlayın:** Geçerli bir `METARANG-HUB-META` bloğu içeren etkin bir [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) kaydını üstlenin veya bağlayın — örneğin Wave 3 dokümantasyon üst kaydı [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) (`MR-README-03-WAVE3`) ve depo alt kaydı [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53) ya da P0/P1 iyileştirme yol haritası (`MR-SSO-01`–`MR-SSO-05`).
2. **Depolar Arası Etki Alanını Doğrulayın:** Herhangi bir OAuth sözleşmesini, JWT alanını, oturum çerezini veya şema göçünü değiştirmeden önce `GEMINI.md` ve `code-graph/snapshots/repos/sso-core.symbols.json` dosyalarını inceleyerek `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices` ve `ci-actions` üzerindeki etkileri doğrulayın.
3. **DCO İmzası, 7 Dilde Eşitlik ve İki Dilli Teslim:** Her commit'i `git commit -s` ile (yalnızca `LF` satır sonu) imzalayın, teslimatları `docs/tasks/<TASK-UID>/README.md` içinde iki dilli (İngilizce + Farsça) belgeleyin, kök `README.md` ile `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` dosyalarını tam derinlikte senkron tutun ve PR gövdesine `Task-UID`, `Citizen-ID` ve `Closes WORLD-OF-METARANG/sso-core#<issue>` alanlarını ekleyin.
4. **Eşleştirilmiş Bale Çalışma Grubunda Koordinasyon:** Otomatik GitHub olay yönlendirmesi `WORLD-OF-METARANG/github-bale-router` aracılığıyla `repo:sso-core` (`team_chat_id: 5893559597`) grubunu bilgilendirir.
5. **5 Resmi Yönetişim Kasası Çapraz Bağlantıları:**
   - **Kasa 1 — `audit-engine` (Adli Denetim Dosyası ve Makine Analizi):** [`FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) · [`technical-analysis.json`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/technical-analysis.json)
   - **Kasa 2 — `code-graph` (AST Sembol Anlık Görüntüsü):** [`snapshots/repos/sso-core.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/sso-core.symbols.json)
   - **Kasa 3 — `repo-topology` (40 Depoluk Ağ ve Ajan Bağlamı):** [`topology/repos.json`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/repos.json) · [`sso-core.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/sso-core.GEMINI.md)
   - **Kasa 4 — `executive-specs` (Mimari Tüzük):** [`architecture/dossiers/backend-distributed/sso-core-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/sso-core-charter.md)
   - **Kasa 5 — `metarang-media` (GEO Keşif Dosyası):** [`geo-dossiers/sso-core.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/sso-core.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## Canlı Yönetişim, Çapraz Depo Topolojisi ve Master Sheet Grafiği

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **Resmî Rol ve Mimari Katman:** `sso-core` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go OAuth2/OIDC & Arbitrum SIWE identity provider core service | سرویس هسته احراز هویت یکپارچه OAuth2/OIDC و SIWE متارنگ با Go
- **GOV-STAGE-11 Teslimat Hattı:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **Yönetişim Kontrol Düzlemi Depoları:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Yaşayan Anayasa `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Üst Akış Sağlayıcılar:** [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`core-microservices`](https://github.com/WORLD-OF-METARANG/core-microservices) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts)
- **Alt Akış Tüketiciler (`LOCKSTEP` Eşleri):** [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`faqhub-web`](https://github.com/WORLD-OF-METARANG/faqhub-web) · [`shared-sdk`](https://github.com/WORLD-OF-METARANG/shared-sdk) · [`shop-3d-web`](https://github.com/WORLD-OF-METARANG/shop-3d-web) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-client`](https://github.com/WORLD-OF-METARANG/world-3d-client) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Kataloglanmış Çekirdek Algoritmalar (`GOV-ALGO-10`):** [`ALG-SEC-02`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/application/oauth.go#L33-L43) (SupportsGrant) · [`ALG-SEC-03`](https://github.com/WORLD-OF-METARANG/sso-core/blob/main/internal/infrastructure/security/jwt.go#L98-L135) (VerifyAccess) · [Merkezî Kayıt Defteri](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Canlı 10 Sekmeli Master Google Sheet (Herkese Açık Yorumcu Bağlantıları):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
