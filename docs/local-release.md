# Local build and Oracle production release

**Historical fallback:** later on18 October2026 the user moved checks/builds to Oracle to avoid laptop load. Use [Oracle releases](oracle-release.md) for current deployments. Do not choose this laptop workflow by default.

The user changed the release path on 18 October 2026 to avoid reliance on GitHub Actions minutes:

```text
reviewed Git commit -> local checks -> local Docker build -> Docker Hub candidate
-> exact-manifest version promotion -> Oracle pull/deploy -> live QA
```

Push-triggered Actions builds are disabled. Both workflows remain manual fallbacks. There is no Debian staging step or production rebuild.

## Commands

Run from the application checkout in PowerShell. Commit reviewed changes first; releases reject a dirty checkout and build an archived commit, not arbitrary working files.

```powershell
python scripts/release_local.py plan --application main-portal --version 0.10.57
python scripts/release_local.py release --application main-portal --version 0.10.57
```

Use the next unused component version. Supported components are `main-portal`, `backend`, and `lab-massa`. No database migrations or full-stack release are performed by this command. Schema releases need their own reviewed migration procedure.

`plan` is read-only. `release` runs the complete path. To review between steps, use `build`, `promote`, then `deploy` with the same application/version/source/evidence directory. A successful receipt allows resuming after a connection interruption; candidates without successful local verification receipts are not silently trusted.

A newly pushed tag may briefly be absent at the registry edge. Publication verification waits up to57 seconds for absence only; wrong digests and authentication/transport failures stop immediately. A receipt records the image source separately from `releaseToolSource`, so a client-script repair can resume an older verified candidate without rebuilding it. Pass the original `--source` when resuming after another commit.

Node/npm, Go (for backend), Python3.12+, Docker Desktop/Buildx, Git, SSH and SCP must be available. Docker's existing local credential store and the Oracle host's existing registry login are reused; no token is copied into the build context. Frontend checks run `npm ci` and `npm run check` on the archived source. Docker performs the production Next.js build; backend checks run `go test ./...` and `go vet ./...` before cross-compilation in its Dockerfile.

Oracle is ARM64, so `linux/arm64` is the default. Docker Desktop's emulation handles ARM frontend build stages. `--platform linux/amd64,linux/arm64` is available when both architectures are needed. The candidate's exact manifest is promoted without rebuilding; an existing production version with a different digest is rejected.

## Evidence and recovery

Receipts and check/build/deployment logs default to `%LOCALAPPDATA%\SatuSNSU\releases\<component>-<version>-<sha-prefix>`. Use `--evidence-dir` to place them in the current task's evidence folder outside this repository. Receipts record source SHA, checks, architecture, candidate, version, digest and deployment status. Build/deployment inputs are read from the same archived commit. Images carry OCI source/version labels.

The remote wrapper locks local releases, checks the pulled digest/source label, and reuses the active `/docker/satusnsu-preview` Compose deployment. Only the selected service is recreated; database and unrelated applications are preserved. Previous env/Compose and images remain on Oracle. A failed deployment/health/digest check restores the prior env/Compose and selected component using `--pull never`; failure is still returned to the caller. No destructive rollback drill is run as part of a normal release.

After release, complete the task's authenticated API/data reconciliation, browser QA and unrelated-page regression. A successful image build/deploy does not establish correctness or design acceptance by itself.
