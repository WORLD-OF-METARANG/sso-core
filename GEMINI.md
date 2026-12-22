# GEMINI.md — Canonical AI Agent & Gemini CLI Context (`WORLD-OF-METARANG/sso-core`)

> **Audit Baseline:** `AUDIT-v2026.12.19-R3` · **Baseline SHA:** `cf378af1fedb8160ec6d28642aad169631602e00` (`origin/main`)  
> **4D Taxonomy:** `REPO-020` · `backend-distributed` · `Backend-Go-Laravel` · `Tier-0-Constitutional` · Readiness `83%`

## 1. Repository Role, Stack & Cross-Repo Topology
- **Repository:** `WORLD-OF-METARANG/sso-core` (`github.com/iranpsc/SSO-Paradise-Supply-Chain-Go`, `AGPL-3.0-only`)
- **Primary Stack:** Go 1.26.12 (net/http), MySQL 8.4, Redis 7 (go-redis/v9), SQLite (modernc.org/sqlite), RS256 JWT, Ethereum personal_sign (btcec/v2 secp256k1), Docker/Dokploy
- **Footprint:** `218` tracked files, `21,521` non-test code LOC, `311` exported symbols, `126` automated test cases (51 Go test files (126 top-level Test* functions, 10 t.Run subtests, 5,710 test LOC); host Go 1.24.3 cannot run go 1.26.12 module directly without Go 1.26 toolchain; zero tests for 5 of 7 cmd/* binaries and 9 of 10 internal/infrastructure/cache files).
- **Key Entrypoints:** `cmd/api/main.go`, `cmd/worker/main.go`, `cmd/migrate/main.go`, `cmd/manage/main.go`, `cmd/import/main.go`, `cmd/seed-local/main.go`, `cmd/testdb/main.go`, `internal/transport/httpapi/server.go`, `internal/application/oauth.go`, `internal/infrastructure/security/jwt.go`
- **Atomic-Lock Peers:** `sso-web`, `shared-sdk`, `shared-contracts`, `core-microservices`, `ci-actions`
- **Mapped Bale Working Group:** `repo:sso-core (team_chat_id: 5893559597, github-bale-router/kv-seed.json)`

## 2. Active Security, Architecture & CI Guardrails (Do Not Regress)
- **`SEC-SSO-01` (CRITICAL) — `mysql_backup_2026-11-06_10-21-27.sql:1026,1238,1302,1514,1551; ssogo-backup.sql:531,1610,1839,1948,2132,2236,2316,2353; ssogo-backup.sql.gz`:** Three full production/staging MySQL --all-databases dumps (~15.3 MB) are committed on public origin/main, exposing mysql.user hashes, 8,207 bcrypt password hashes, 8,202 emails, KYC personal_infos, oauth_clients secrets/hashes, active oauth tokens/sessions, and mail_outbox links. Requires immediate git history purge and full credential/token/key rotation.
- **`SEC-SSO-02` (HIGH) — `internal/transport/httpapi/server.go:457-458; internal/transport/httpapi/contracts.go:187-199; internal/transport/httpapi/web_contracts.go:357-365`:** Global IP rate limiter is completely bypassed for all isLegacyWeb routes (/register, /password/reset, /password/confirm, /change-password, /password/email, /oauth/authorize, /oauth/token/refresh); POST /password/email checks Accounts.ByEmail before rate limiting and returns explicit 422 'user not found', enabling unlimited unauthenticated email enumeration.
- **`SEC-SSO-03` (HIGH) — `internal/application/oauth.go:160-161, 203-205, 276-279; internal/transport/httpapi/oauth.go:152-182, 246, 264-314; internal/application/password_grant.go:8-38`:** OAuth 2.1 compliance & consent defects: accepts downgradeable PKCE method 'plain', allows confidential clients to omit PKCE, leaves deprecated ROPC grant_type=password active in contradiction to docs, and lets POST /api/oauth/authorize bypass session-bound auth_token consent verification.
- **`SEC-SSO-04` (HIGH) — `internal/infrastructure/security/jwt.go:20, 85-86; internal/transport/httpapi/server.go:55-110; internal/application/oauth.go:359-369`:** JWT header/claims omit kid, iss, and citizen_id, support only a single static RSA key (no key-ring rotation), and expose no /.well-known/jwks.json or /.well-known/openid-configuration endpoint. Additionally, OAuth.Revoke() calls VerifyAccess() on JWTs, failing on expired access tokens without revoking the still-active parent grant and refresh token.
- **`SEC-SSO-05` (HIGH) — `.github/workflows/metarang-core.yml:16-20, 37; 19 inline static-analysis suppression comments across internal/, cmd/, scripts/`:** CI Zero-Override & queue violations: ai-spec-gate declares needs: [governance] instead of [governance, security-gate] (causing Gemini 429 collisions), top-level workflow permissions grant broad write scopes across all jobs, and 19 inline gosec/Semgrep suppression comments exist in Go source files.
- **`SEC-SSO-06` (MEDIUM) — `internal/transport/httpapi/web3.go:62-81; internal/application/web3.go:256-273; internal/transport/httpapi/profile.go:191-195; internal/infrastructure/cache/cache.go:37,161`:** Unverified-email users can link wallets via POST /api/web3/verify (bypassing verified-email gate on /api/web3/link); PUT /api/account/avatar calls ParseMultipartForm without http.MaxBytesReader or RemoveAll() (/tmp disk-fill DoS); Redis sso:user:<id> unnecessarily caches bcrypt password_hash; all 9 SetCookie calls hardcode Secure:true ignoring s.secure; cmd/worker omits production SMTP TLS enforcement.

## 3. Mandatory Verification & Issue-First Governance Workflow
- **No Direct Main Commits:** Every change requires an approved `WORLD-OF-METARANG/task-hub` `Task-UID`, DCO sign-off (`git commit -s`), valid `Citizen-ID` (`HM-\d{4,10}`), and `Closes WORLD-OF-METARANG/sso-core#<issue>` in the 4-section bilingual PR template.
- **Mandatory Local Verification Commands:**
  ```bash
go test ./...
go vet ./...
go build ./cmd/api ./cmd/worker ./cmd/migrate ./cmd/manage
  ```
- **Zero-Override Invariants:** Enforce strict `LF` line endings, 40-char Commit SHA pinning for third-party GitHub Actions, sequential AI queueing (`ai-spec-gate.needs: [governance, security-gate]`), zero hardcoded secrets/tokens, and zero inline scanner bypass directives.
- **7-Language Parity & Task Handoff:** Keep root `README.md` synchronized with `docs/i18n/README.{fa,ar,ru,zh,tr,ja}.md` (`dir="rtl"` for `fa`/`ar`, `dir="ltr"` for others) and record every deliverable in bilingual `docs/tasks/<TASK-UID>/README.md`.

## 4. Autonomous Gemini CLI & Edge MCP Tooling
- Inspect `code-graph/snapshots/repos/sso-core.symbols.json` and query `get_repo_evidence_pack("sso-core")` on `audit-engine/mcp/polyrepo-stdio-server.mjs` or `dev_get_repo_topology_impact` on `ai-mcp-server` (`/mcp/dev`) before changing any contract, auth/RBAC boundary, or database schema.

---

<!-- METARANG-GOV-GRAPH:START -->
## Live Governance Graph & Agent Preflight (`v2.3.0`)
- **Preflight CLI:** `python3 ../task-hub/scripts/metarang_preflight.py --repos sso-core --format markdown --live-leases`
- **Edge MCP Tool:** `metarang_get_live_governance_context({ "repos": ["sso-core"] })`
- **Living Constitution:** [`governance-constitution.json`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json) (`v2.3.0` · `AE-MOD-01`, `AE-HC-02`, `GOV-STAGE-11`, `GOV-RCA-12`)
- **GOV-STAGE-11 Branch Rule:** Runtime bugfix PRs MUST target `staging` first (`TH-05`), verify Dokploy Stage + Grafana `k6` (`AUD-05`), then promote `staging -> main`.
- **Upstream Providers:** `ci-actions`, `core-microservices`, `shared-contracts` · **Downstream `LOCKSTEP` Consumers:** `ai-mcp-server`, `faqhub-web`, `shared-sdk`, `shop-3d-web`, `web-nextjs`, `world-3d-client`, `world-3d-server`
- **Cataloged `ALG-*` Guards (`CG-ALGO-01`):** `ALG-SEC-02`, `ALG-SEC-03` ([registry](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json))
- **Local Verification Commands:** `go test -race ./...`
- **Master Google Sheet (10 Live Commenter Tabs):** [Discussions_Queue](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [Repo_Registry](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [Issues_Queue](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [Dashboard_Summary](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [Repo_Readmes_Master](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [Org_Audit_Snapshots](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [Contributors_Master](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [Forensic_Bugs_Tracker](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [Historical_Tasks_Catalog](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [Core_Algorithms_Registry](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
