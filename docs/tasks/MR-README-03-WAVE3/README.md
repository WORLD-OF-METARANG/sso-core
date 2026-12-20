# MR-README-03-WAVE3 — Full-Depth 7-Language `README.md` & Schema.org Sync (`sso-core`)

## English Architecture & Handoff Summary

- **Task-UID:** `MR-README-03-WAVE3`
- **Citizen-ID:** `HM-2000001` (`@hosseinqadiri`)
- **Parent Hub Issue:** [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106)
- **Linked Sub-Issue:** [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53)
- **Target Repository:** `WORLD-OF-METARANG/sso-core` (`REPO-020` · `backend-distributed` · `Backend-Go-Laravel` · `Tier-0-Constitutional`)
- **Audit Baseline:** `AUDIT-v2026.12.19-R3` · Baseline Commit `cf378af1fedb8160ec6d28642aad169631602e00` (`origin/main`) · Readiness `83%`

### Deliverables

1. **Root English `README.md` (`en-US`, LTR):** Rewritten into a full-depth, code-grounded 8-section constitutional enterprise README synthesized directly from [`audit-engine/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md) and `technical-analysis.json`, including:
   - Exact `<!-- METARANG-7LANG-HEADER-START --> ... <!-- METARANG-7LANG-HEADER-END -->` block with Schema.org `SoftwareSourceCode` microdata (`version="AUDIT-v2026.12.19-R3"`, `inLanguage="en-US"`), 3 live `audit-engine` SVG badges (`org-audit-version.svg`, `org-stability.svg`, `org-operational-flows.svg`), and 7-language switcher links.
   - Section 1: Architectural Role & 4D Governance Taxonomy Table (`REPO-020`, `218` files, `21,521` non-test LOC, `311` symbols, `51` test files / `126` tests, `AGPL-3.0-only`).
   - Section 2: Cross-Repository Topology `mermaid` Flowchart + Time-Tunnel SSO / OAuth `mermaid` Sequence Diagram.
   - Section 3: Complete Codebase Anatomy covering all 7 `cmd/*` binaries and core `internal/*` modules & exported symbols.
   - Section 4: Contracts / OAuth 2.1 / JWKS / `shared-sdk` / `auth_bridge.proto` Verification Matrix, transparent remediation register (`SEC-SSO-01`..`SEC-SSO-06`, `PERF-SSO-01`, `TEST-SSO-01`, `DEBT-SSO-01`), and API/CLI usage snippets.
   - Section 5: Exact Go `1.26.12` install, migrate, build, test, and Docker Compose commands.
   - Section 6: Complete `.env.example` runtime configuration matrix.
   - Section 7: Zero-Override 4-Gate `ci-actions@v2` governance overview with `SEC-SSO-05` audit transparency.
   - Section 8: `task-hub` Issue-First workflow (`task-hub#106`, `sso-core#53`), XP attribution, Bale group `5893559597`, and all 5 Governance Vault links (`audit-engine`, `code-graph`, `repo-topology`, `executive-specs`, `metarang-media`).
2. **Full-Depth 6-Language Translations (`docs/i18n/`):** Complete 8-section translations with zero summarization and zero omitted tables, Mermaid diagrams, or CLI blocks:
   - `docs/i18n/README.fa.md` (`dir="rtl" lang="fa-IR"`, closing `</div>` at EOF)
   - `docs/i18n/README.ar.md` (`dir="rtl" lang="ar-SA"`, closing `</div>` at EOF)
   - `docs/i18n/README.ru.md` (`dir="ltr" lang="ru-RU"`)
   - `docs/i18n/README.zh.md` (`dir="ltr" lang="zh-CN"`)
   - `docs/i18n/README.tr.md` (`dir="ltr" lang="tr-TR"`)
   - `docs/i18n/README.ja.md` (`dir="ltr" lang="ja-JP"`)
3. **Zero-Override Hygiene Verification:** Strict LF (`\n`) line endings across all 8 files, zero inline security-scanner suppression directive keywords, zero real credentials/hashes, and zero modifications to Go production code or CI workflows during this documentation wave.

### Local Verification Commands

```bash
# Verify LF-only line endings and word counts across all 7 README files
file README.md docs/i18n/README.*.md docs/tasks/MR-README-03-WAVE3/README.md
wc -w README.md docs/i18n/README.*.md

# Verify RTL wrapper symmetry on Persian and Arabic files
head -n 8 docs/i18n/README.fa.md docs/i18n/README.ar.md
tail -n 3 docs/i18n/README.fa.md docs/i18n/README.ar.md

# Repository Go verification (requires Go 1.26.12 toolchain)
go vet ./...
go test ./...
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage
```

---

<div dir="rtl" lang="fa-IR">

## خلاصه معماری و تحویل تسک (نسخه فارسی)

- **شناسه تسک (`Task-UID`):** `MR-README-03-WAVE3`
- **شناسه شهروندی (`Citizen-ID`):** `HM-2000001` (`@hosseinqadiri`)
- **ایشوی والد در `task-hub`:** [`WORLD-OF-METARANG/task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106)
- **زیر‌ایشوی مخزن:** [`WORLD-OF-METARANG/sso-core#53`](https://github.com/WORLD-OF-METARANG/sso-core/issues/53)
- **مخزن هدف:** `WORLD-OF-METARANG/sso-core` (`REPO-020` · `backend-distributed` · `Backend-Go-Laravel` · `Tier-0-Constitutional`)
- **مبنای بازرسی:** `AUDIT-v2026.12.19-R3` · کامیت پایه `cf378af1fedb8160ec6d28642aad169631602e00` (`origin/main`) · امتیاز آمادگی `83%`

### تحویل‌دادنی‌ها

1. **بازنویسی کامل `README.md` انگلیسی (`en-US`):** تدوین مستند ۸ بخشی کامل، کدبنیان و هم‌تراز با پرونده کالبدشکافی فنی `audit-engine/catalog/backend-distributed/sso-core/FORENSIC_DOSSIER.md` و `technical-analysis.json` شامل هدر استاندارد میکرودیتای `Schema.org SoftwareSourceCode`، سه نشان زنده `audit-engine`، سوییچر ۷ زبان رسمی، جدول حاکمیتی چهاربعدی، دو نمودار `mermaid` (فلوچارت توپولوژی و دیاگرام توالی **احراز هویت یکپارچه تونل زمان (SSO)**)، کالبدشکافی کامل ۷ باینری `cmd/*` و ماژول‌های `internal/*`، ماتریس راستی‌آزمایی قراردادها و شفاف‌سازی یافته‌های `SEC-SSO-01` تا `SEC-SSO-06` و `PERF-SSO-01`، دستورات کامل Go `1.26.12` و Docker Compose، ماتریس کامل متغیرهای `.env.example`، دروازه‌های چهارگانه `ci-actions@v2` و پیوند هر ۵ خزانه حاکمیتی.
2. **ترجمه کامل و هم‌عمق ۶ زبان رسمی (`docs/i18n/`):** ترجمه کامل تمام ۸ بخش بدون هیچ‌گونه خلاصه‌سازی یا حذف جدول، نمودار `mermaid` و دستور CLI در فایل‌های `README.fa.md` (`RTL`)، `README.ar.md` (`RTL`)، `README.ru.md` (`LTR`)، `README.zh.md` (`LTR`)، `README.tr.md` (`LTR`) و `README.ja.md` (`LTR`) با رعایت واژه‌نامه رسمی **متاورس رنگ (متارنگ)** و ثبت اعتبار در **دفترکل منصفانه امتیاز XP و رزومه بین‌المللی**.
3. **انطباق سخت‌گیرانه با اصول بدون استثنا (`Zero-Override`):** پایان خط صرفاً `LF`، عاری از هرگونه کلیدواژه خاموش‌سازی اسکنرهای ایستا، عاری از اسرار واقعی و بدون دست‌کاری کد منبع Go یا ورک‌فلوهای CI در موج مستندسازی.

</div>
