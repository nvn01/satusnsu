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
- Deployment: GitHub Actions verifies/builds and pushes Docker Hub images; Oracle production pulls and runs those images over Tailnet. No staging environment.

## Application boundaries

- User correction on 19 October 2026: **one application and login at `data.satusnsu.site`** for directors, laboratory PICs, CMC and future Sistu. Implement operational modules in `apps/main-portal`; do not create separate laboratory frontends or logins.
- `lab-massa` is retired. Its app and API mount are removed; old domain bookmarks only redirect to the main portal. Other historical frontend prototypes are not the architecture for future modules.
- The root `backend/` is one Go API. Main-portal laboratory grants and current memberships enforce PIC read/write scope. User correction on 20 October 2026: within Sistu, director/deputy profiles see scoped aggregate insights only; operational records, individual personnel evidence, document downloads and editing belong to current laboratory managers. Other director analytics keep their existing scope. A laboratory is a data/access entity, not a separate application.
- Technical measurement models remain deferred until representative laboratory workbooks are supplied.

## Delivery environments

- Current release policy, explicitly corrected by the user on 2 November 2026: **push GitHub → Actions verify/build/push Docker Hub → pull/deploy directly to Oracle production through Tailnet → verify the live application**. Do not create or deploy staging, including an isolated Oracle staging stack. Do not restore staging as a release gate.
- `.github/workflows/build-images.yml` runs on pushes to main or explicit dispatch. Images use source-SHA tags. `promote-production.yml` requires a successful build of that exact SHA, adds immutable semantic-version tags without rebuilding, then deploys directly to Oracle. No moving staging tag is involved.
- Run lint/typecheck/tests, Go test/vet and migration checks in GitHub Actions. Do not build or run npm/Go release checks on the laptop or Oracle. Historical `release_oracle.py`/`release_local.py` paths require a new explicit override to use.
- Preserve component-scoped deployment, database backup before additive migrations, live health/auth checks, source/image/digest receipts, and previous config/images for rollback. Never prune production volumes or active/rollback images as part of deployment. Application interaction verification runs on production; do not add synthetic business data to production.
- Initial production: `ubserver3`, OCI ARM64 at Tailscale `100.100.20.2`, through the existing Cloudflare Tunnel. Browser API requests use the application domain, not Oracle's public IP.
- Later: use the approved BSN/PUSDATIN production server and its CI/CD policy when defined.
- Never rebuild a separate production image. Keep the deployed image pinned and preserve the previous image for rollback.

## Change rules

- User correction on 17 November 2026: SPARTA exports feed one canonical service model. Do not separate V1/V2 into product datasets or duplicate a matched request. Keep source schemas, immutable snapshots and identity evidence internally for reconciliation/rollback. Preserve unmatched historical requests; create canonical identities for verified new orders, including orders without an order number. The current implementation scope is Lab Massa.
- Every database change is an immutable Prisma migration.
- Keep schema and data migrations separate.
- Do not deploy, push, publish images, or alter Cloudflare/Docker Hub/GitHub resources without the user's explicit authorization.
