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
- Deployment: server-native verification/build and Docker Compose on Oracle, with private Docker Hub backups. GitHub stores source; Actions are a manual fallback.

## Application boundaries

- User correction on 19 October 2026: **one application and login at `data.satusnsu.site`** for directors, laboratory PICs, CMC and future Sistu. Implement operational modules in `apps/main-portal`; do not create separate laboratory frontends or logins.
- `lab-massa` is retired. Its app and API mount are removed; old domain bookmarks only redirect to the main portal. Other historical frontend prototypes are not the architecture for future modules.
- The root `backend/` is one Go API. Main-portal laboratory grants and current memberships enforce PIC read/write scope. User correction on 20 October 2026: within Sistu, director/deputy profiles see scoped aggregate insights only; operational records, individual personnel evidence, document downloads and editing belong to current laboratory managers. Other director analytics keep their existing scope. A laboratory is a data/access entity, not a separate application.
- Technical measurement models remain deferred until representative laboratory workbooks are supplied.

## Delivery environments

- Current release, changed again by the user on 18 October 2026: send a clean Git archive from Windows, then run checks and native ARM64 builds **on Oracle** and deploy the same local image with `--pull never`. Registry backup is attempted afterward and is retryable; registry availability does not gate deployment. Oracle-owned fixed tags use `<component>-oracle-X.Y.Z`, keeping them distinct from historical CI versions. Use `python scripts/release_oracle.py release --application main-portal --version X.Y.Z` (or `backend`); see `docs/oracle-release.md`. This supersedes the laptop-build path. Do not build application images or run npm/Go checks on the laptop for a release, start an unnecessary local preview, or deploy to Debian.
- `scripts/release_oracle.py plan` is read-only. The laptop needs only Python/Git/SSH/SCP; no Docker Desktop, Node or Go. A checksum-verified source archive, isolated check containers and a dedicated resource-limited builder run on Oracle. The systemd job survives laptop disconnection. Registry credentials stay in Oracle's existing Docker credential store.
- `.github/workflows/staging.yml` no longer runs on push. It and `promote-production.yml` remain manual fallbacks; do not dispatch them during the Oracle release path. `release_local.py` is a historical explicit fallback only.
- Keep lint/typecheck/tests and Go test/vet before image publication. Build sequentially at 0.7 CPU / 3 GiB, with 8 GiB disk and 3500 MiB available RAM required. Preserve component-scoped deployment, health/auth checks, image/source/digest receipts and previous config/images for rollback. The worker restores the previous component/config if deployment checks fail; it never runs database migrations or prunes production images/volumes.
- Initial production: `ubserver3`, OCI ARM64 at Tailscale `100.100.20.2`, through the existing Cloudflare Tunnel. Browser API requests use the application domain, not Oracle's public IP.
- Later: use the approved BSN/PUSDATIN production server and its CI/CD policy when defined.
- Never rebuild a separate production image. Keep the deployed image pinned and preserve the previous image for rollback.

## Change rules

- Every database change is an immutable Prisma migration.
- Keep schema and data migrations separate.
- Do not deploy, push, publish images, or alter Cloudflare/Docker Hub/GitHub resources without the user's explicit authorization.
