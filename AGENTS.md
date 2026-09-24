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
- Deployment: Docker Compose, GitHub Actions, and private Docker Hub images.

## Application boundaries

- Every application owns an independent `frontend/` and `backend/` folder.
- Do not introduce shared UI, asset, or frontend packages across laboratory applications.
- The main portal and laboratory applications may share PostgreSQL infrastructure but must enforce laboratory access in their APIs.
- Technical measurement models remain deferred until representative laboratory workbooks are supplied.

## Delivery environments

- Staging: Debian VM at Tailscale `100.100.20.3`.
- Initial production: `ubserver3`, OCI ARM64 at Tailscale `100.100.20.2`, through the existing Cloudflare Tunnel.
- Later: move production to the approved server and make `ubserver3` staging.
- Promote the exact multi-architecture image manifest tested in staging; never rebuild production separately.

## Change rules

- Every database change is an immutable Prisma migration.
- Keep schema and data migrations separate.
- Do not deploy, push, publish images, or alter Cloudflare/Docker Hub/GitHub resources without the user's explicit authorization.
