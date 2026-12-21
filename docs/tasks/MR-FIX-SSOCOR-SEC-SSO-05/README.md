# Task Handoff — `MR-FIX-SSOCOR-SEC-SSO-05`

## English Summary
- Hardened `.github/workflows/metarang-core.yml`: enforced least-privilege top-level `permissions: {}` with minimal per-job permissions, sequential AI queueing `ai-spec-gate.needs: [governance, security-gate]`, and wired `reusable-arbitration-gate.yml@v2`.
- Added Go regression test `internal/workflow_security_test.go` verifying LF endings, least-privilege permissions, sequential AI queue, arbitration gate, and double-brace secret syntax.
- Verified `go test ./...`, `go vet ./...`, and builds (`./cmd/api`, `./cmd/worker`, `./cmd/migrate`, `./cmd/manage`), plus verified `v1.1.4` tag ancestry on `main` so post-merge `semantic-release` advances cleanly to `v1.1.5`.

## خلاصه فارسی
- مقاوم‌سازی `.github/workflows/metarang-core.yml` با اعمال مجوز کمینه در سطح هر job (`permissions: {}`)، صف ترتیبی `ai-spec-gate.needs: [governance, security-gate]` و افزودن `reusable-arbitration-gate.yml@v2`.
- افزودن تست رگرسیون Go در `internal/workflow_security_test.go`.
