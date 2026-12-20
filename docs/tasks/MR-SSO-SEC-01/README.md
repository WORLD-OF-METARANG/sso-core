# MR-SSO-SEC-01 — Emergency MySQL Dump Purge, `.gitignore` Hardening & CI Anti-Leak Guard (`INC-2026-001`)

> **Task-UID:** `MR-SSO-SEC-01` · **Incident ID:** `INC-2026-001`  
> **Parent Hub Issue:** `WORLD-OF-METARANG/task-hub#108` · **Repository Issue:** `WORLD-OF-METARANG/sso-core#55`  
> **Governance Protocol:** `GOV-PROTO-2026-001` (`WORLD-OF-METARANG/executive-specs/governance/ACCOUNTABILITY_AND_SURGICAL_PURGE_PROTOCOL.md`)  
> **Purge Authorization:** `Purge-Authorized-By: Hossein Qadiri | @hosseinqadiri | Citizen-ID: HM-2000001`  
> **Forensic Archive:** `WORLD-OF-METARANG/audit-engine/incidents/2026/INC-2026-001-sso-core.md` · `WORLD-OF-METARANG/task-hub/ledger/accountability-log.json`

---

## English Technical Deliverable Summary

### Phase 1 — Immediate Removal & `.gitignore` Hardening (Delivered in This PR)
- Removed all 3 exposed MySQL `--all-databases` backup dumps (`15,303,795` bytes) from `HEAD`:
  - `mysql_backup_2026-11-06_10-21-27.sql` (`8,964,090` B · SHA-256 `de92041698c9186a45cbc2bba9756641fb292a7cc41312ffdc28baa14e1e68de`)
  - `ssogo-backup.sql` (`5,001,398` B · SHA-256 `eb5847c14c004f30e6eba9e5a47ef090024ec5ab45c131870d25a2650b90c235`)
  - `ssogo-backup.sql.gz` (`1,338,307` B · SHA-256 `3384fae5b916f79f405d7d41102669edb6870076ec7f2362d2f71ec6074691e2`)
- Hardened `.gitignore` to block `*.sql`, `*.sql.gz`, `*.sql.bz2`, `*.sql.xz`, `*.dump`, `*.bak`, and `backups/` while explicitly allowlisting all intentional schema/migration directories (`!internal/infrastructure/mysql/*.sql`, `!internal/infrastructure/mysql/migrations/*.sql`, `!internal/infrastructure/sqlite/*.sql`, `!migrations/*.sql`, `!database/migrations/*.sql`).
- Preserved all **9 legitimate DDL schema & migration `.sql` files** byte-for-byte with verified SHA-256 parity.

### Phase 2 — Mandatory Live-Server Credential & Session Rotation Plan (Ops Checklist)
Because `WORLD-OF-METARANG/sso-core` is `PUBLIC`, all secrets present in the November 2026 snapshot must be rotated on live infrastructure:
1. Rotate all `oauth_clients` `client_secret` values across `sso-core` and all 5 dependent consumers (`sso-web`, `core-microservices`, `admin-panel`, `faqhub-api`, `shop-3d-api`).
2. Rotate JWT RSA signing keys and session signing keys; retire old keys after cutover.
3. Rotate all `mysql.user` database account passwords and verify least-privilege grants.
4. Globally revoke active `oauth_access_tokens`, `oauth_refresh_tokens`, active sessions, and pending `mail_outbox` one-time links issued prior to rotation.
5. Enforce forced password reset for user accounts whose legacy `bcrypt` password hashes appeared in the November 2026 snapshot.

### Phase 3 — Surgical Git History Rewrite (`git filter-repo`)
- Immediately following merge of this hardening PR, under `Purge-Authorized-By: Hossein Qadiri | @hosseinqadiri | Citizen-ID: HM-2000001`, surgical blob excision executes via `git filter-repo --invert-paths` targeting **only** the 3 exposed dump paths while preserving the commit history graph and all 9 legitimate schema `.sql` files.
- Exact `main` branch protection rules are captured before and restored immediately after the surgical push, and pre-purge vs. post-purge HEAD SHAs are logged in `audit-engine` (`INC-2026-001-sso-core.md`) and `sso-core#55`.

### Phase 4 — Automated CI Anti-Leak Guard & Local Verification
- Added `internal/infrastructure/security_dump_guard_test.go`, executed automatically by `go test ./...`, enforcing:
  - All 9 canonical DDL schema files exist and are non-empty.
  - Zero tracked dump archives (`.sql.gz`, `.sql.bz2`, `.sql.xz`, `.dump`, `.bak`).
  - Zero `.sql` files outside approved DDL schema/migration directories, zero `.sql` files exceeding `100 KB`, zero `mysqldump` headers, and zero `INSERT INTO` credential/PII markers (`users`, `personal_infos`, `oauth_clients`, `oauth_access_tokens`, `oauth_refresh_tokens`, `sessions`, `mail_outbox`, `mysql.user`).

#### Local Verification Commands
```bash
go test ./...
go vet ./...
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage
find internal/infrastructure -name '*.sql' -type f | sort | xargs sha256sum
```

---

<div dir="rtl" lang="fa-IR">

## خلاصه فارسی تحویل تسک (`MR-SSO-SEC-01` / `INC-2026-001`)

- **فاز ۱ (حذف فوری و مقاوم‌سازی `.gitignore`):** هر ۳ فایل دامپ MySQL (`mysql_backup_2026-11-06_10-21-27.sql`، `ssogo-backup.sql` و `ssogo-backup.sql.gz`) از `HEAD` حذف شدند و `.gitignore` با قوانین مسدودسازی آرشیوهای دامپ و استثناهای صریح برای حفظ دقیق **۹ فایل معتبر اسکیما و مایگریشن** مقاوم‌سازی شد.
- **فاز ۲ (برنامه چرخش کلیدها و نشست‌ها):** چک‌لیست چرخش تمام `client_secret`ها در ۵ مخزن مصرف‌کننده، چرخش کلیدهای RSA امضای JWT و نشست، تغییر گذرواژه‌های `mysql.user`، ابطال سراسری توکن‌های فعال و فعال‌سازی بازنشانی اجباری گذرواژه برای حساب‌های آسیب‌دیده مستند شد.
- **فاز ۳ (پاک‌سازی جراحی تاریخچه با `git filter-repo`):** بلافاصله پس از ادغام این PR و با مجوز اجرایی `Purge-Authorized-By: Hossein Qadiri | @hosseinqadiri | HM-2000001`، تنها بلاب‌های ۳ فایل دامپ از تاریخچه `main` حذف شده، گراف تاریخچه کامیت‌ها و هر ۹ فایل اسکیما حفظ می‌شوند و تنظیمات حفاظت شاخه بلافاصله بازگردانی می‌گردد.
- **فاز ۴ (گیت مسدودساز خودکار در CI):** تست Go خودکار [`internal/infrastructure/security_dump_guard_test.go`](../../../internal/infrastructure/security_dump_guard_test.go) اضافه شد که در `go test ./...` اجرا شده و از ورود هرگونه دامپ یا دستور `INSERT INTO` روی جداول حساس به مخزن جلوگیری می‌کند.

</div>
