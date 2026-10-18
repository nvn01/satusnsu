# Satu SNSU application repository

## Repository boundary

- Keep this repository production-oriented and clean.
- Put research, exploratory notes, source analysis, screenshots, and internship narrative in `C:\Project\job`.
- Use `docs/` here only for final system documentation intended to ship with the application.
- Do not create an `infrastructure/` folder. Compose files and deployment configuration live at the repository root.

## Selected stack

- Frontend: Next.js and TypeScript.
- Backend: Go REST APIs.
- Database: PostgreSQL.
- Schema and migrations: Prisma schema and Prisma Migrate in `database/`.
- Runtime database access from Go: pgx; Prisma Client is not used by Go services.
- Deployment: local verification/build, private Docker Hub images, and Docker Compose on Oracle. GitHub stores source; Actions are a manual fallback.

## Application boundaries

- Each application owns its Next.js app directly in `apps/<application>/`, without a nested `frontend/` folder. The root `backend/` is one Go API with application-scoped routes and access checks.
- Do not introduce shared UI, asset, or frontend packages across laboratory applications.
- The main portal and laboratory applications may share PostgreSQL infrastructure but must enforce laboratory access in their APIs.
- Technical measurement models remain deferred until representative laboratory workbooks are supplied.

## Delivery environments

- Current release, changed by the user on 18 October 2026: run checks and build images on this Windows machine, push to Docker Hub, promote the exact manifest to an immutable production version, then pull/deploy on Oracle. Do not depend on GitHub Actions minutes. Use `python scripts/release_local.py release --application main-portal --version X.Y.Z` (or `backend` / `lab-massa`); see `docs/local-release.md`. Local tests and production builds are now authorized. Do not run an unnecessary local app/API preview or deploy to Debian.
- `scripts/release_local.py plan` is read-only. Build/check uses a clean, archived Git commit and writes receipts/logs outside the repository. Oracle is ARM64: the default build platform is `linux/arm64`; optional extra platforms must include it. Registry credentials are reused from Docker's configured credential store.
- `.github/workflows/staging.yml` no longer runs on push. It and `promote-production.yml` remain manual fallbacks; do not dispatch them during the local release path.
- Keep lint/typecheck/tests and Go test/vet before image publication. Preserve component-scoped deployment, health/auth checks, image/source/digest receipts and previous config/images for rollback. The local deploy wrapper automatically restores the previous component/config if its deployment checks fail; it never runs database migrations.
- Initial production: `ubserver3`, OCI ARM64 at Tailscale `100.100.20.2`, through the existing Cloudflare Tunnel. Browser API requests use the application domain, not Oracle's public IP.
- Later: use the approved BSN/PUSDATIN production server and its CI/CD policy when defined.
- Never rebuild a separate production image. Keep the deployed image pinned and preserve the previous image for rollback.

## Change rules

- Every database change is an immutable Prisma migration.
- Keep schema and data migrations separate.
- Do not deploy, push, publish images, or alter Cloudflare/Docker Hub/GitHub resources without the user's explicit authorization.
