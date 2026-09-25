# Satu SNSU

Satu SNSU is an internal SNSU data and reporting platform. The repository contains an executive portal and five independently deployable laboratory applications. The main portal and Lab Massa show real certificate counts from a dated SPARTA export; their other dashboard panels remain clearly labeled prototypes.

## Repository and image names

- GitHub repository: [nvn01/satusnsu](https://github.com/nvn01/satusnsu)
- Private Docker Hub repository: [novn01/satusnsu](https://hub.docker.com/repository/docker/novn01/satusnsu/general)

One private Docker Hub repository contains separate image tags for every deployable component. A laboratory release such as `lab-massa` version `1.2.1` consists of the matching `web` and `api` images:

```text
novn01/satusnsu:lab-massa-web-1.2.1
novn01/satusnsu:lab-massa-api-1.2.1
```

Staging images use the existing homelab convention:

```text
novn01/satusnsu:lab-massa-web-stagging
novn01/satusnsu:lab-massa-api-stagging
```

## Applications

| Application | Production address | Staging address |
| --- | --- | --- |
| Main portal | `https://data.satusnsu.site` | `http://100.100.20.3:3100` |
| Lab Panjang | `https://labpanjang.satusnsu.site` | `http://100.100.20.3:3110` |
| Lab Massa | `https://labmassa.satusnsu.site` | `http://100.100.20.3:3120` |
| Lab Akustik dan Vibrasi | `https://labakustikvibrasi.satusnsu.site` | `http://100.100.20.3:3130` |
| Lab Suhu | `https://labsuhu.satusnsu.site` | `http://100.100.20.3:3140` |
| Lab Kimia | `https://labkimia.satusnsu.site` | `http://100.100.20.3:3150` |

Each application has its own Next.js frontend and Go REST backend. They do not share UI packages or frontend assets. All backends currently use one PostgreSQL database, with laboratory membership and application grants enforcing access boundaries.

```text
apps/
  main-portal/{frontend,backend}
  lab-panjang/{frontend,backend}
  lab-massa/{frontend,backend}
  lab-akustik-vibrasi/{frontend,backend}
  lab-suhu/{frontend,backend}
  lab-kimia/{frontend,backend}
database/
  schema.prisma
  migrations/
```

Prisma owns the PostgreSQL schema and immutable migrations. The Go services access PostgreSQL directly through `pgx`; Prisma Client is not part of the application runtime.

## Database scope

The initial schema covers:

- laboratories, users, roles, applications, memberships, and per-application access grants;
- login sessions, authentication events, and audit events;
- customers, contacts, service orders, order items, and customer instruments;
- laboratory equipment, calibration schedules, maintenance, and custody;
- calibration jobs, staff assignments, workflow history, and target changes;
- reports, certificates, revisions, billing events, surveys, and attachments;
- staged Excel/CSV imports with row-level validation results;
- approved portal records and metric publications with provenance.
- laboratory-owned service scopes, CMC capabilities, guides, and scientific papers informed by the MRB/TK reference analysis. The development SI-MASDA catalogue and its sample data remain in the research workspace, outside the application database.

Laboratory-specific measurement values and technical report structures will receive separate migrations after representative workbooks have been collected and reviewed.

The data boundary and possible future file export are documented in [`docs/data-model-boundary.md`](docs/data-model-boundary.md). The seven-sheet SPARTA import, its limits, and dashboard calculations are documented in [`docs/sparta-data-contract.md`](docs/sparta-data-contract.md). The metrology-service count is deliberately unresolved until BSN confirms whether its official unit is an order, service item, certificate, or customer instrument.

The seed migration creates the five initial laboratories, all six applications, the base roles, and the three supplied accounts. Fadhli receives Lab Massa access, Kelvin receives Lab Suhu access, and Dyah receives the main portal director role. All three can read the main portal. Both implemented applications open on a dedicated login page; the dashboard, SPARTA summary, and source-data table require a valid session. Laboratory access remains separate. Password replacement is marked in the account data but its self-service flow is still pending.

## Local verification

No container needs to run on a developer computer to verify the source.

```bash
# One frontend
cd apps/main-portal/frontend
npm ci
npm run check
npm run build

# All Go backends from the repository root
go test ./apps/main-portal/backend/... \
  ./apps/lab-panjang/backend/... \
  ./apps/lab-massa/backend/... \
  ./apps/lab-akustik-vibrasi/backend/... \
  ./apps/lab-suhu/backend/... \
  ./apps/lab-kimia/backend/...

# Prisma schema
cd database
npm ci
DATABASE_URL='postgresql://user:password@localhost:5432/satusnsu?schema=public' npm run validate
```

## Compose stacks

The full-stack Compose files describe the planned platform:

- `compose.staging.yml`: Debian staging at Tailscale `100.100.20.3`.
- `compose.production.yml`: OCI ARM64 production, bound to loopback for the existing Cloudflare Tunnel.

`compose.ui-preview.yml` is the current OCI prototype stack: one PostgreSQL instance, a migration job, two Go APIs, and the main portal and Lab Massa UIs. The web containers keep their existing aliases on the `recon-production_internal` tunnel network. PostgreSQL and APIs have no public host ports.

For the current version, copy this file to `/docker/satusnsu-preview/compose.yml` on `ubserver3` and keep the two existing published applications with an empty path:

| Subdomain | Domain | Service URL |
| --- | --- | --- |
| `data` | `satusnsu.site` | `http://satusnsu-data:3000` |
| `labmassa` | `satusnsu.site` | `http://satusnsu-labmassa:3000` |

Copy the matching example environment file on its target server and replace the database credentials there:

```bash
cp .env.staging.example .env.staging
cp .env.production.example .env.production
```

The database and APIs are not published on host ports. Only the six web containers are exposed. The PostgreSQL volume is shared by the stack and remains on its deployment host.

## CI/CD contract

The pipeline follows the existing homelab release pattern:

```text
local development
  -> GitHub Actions checks
  -> multi-platform Docker build (linux/amd64 and linux/arm64)
  -> private staging tags
  -> optional Debian staging deploy
  -> manual promotion of the exact tested image manifests
  -> optional OCI production deploy
```

Pushes to `main` detect changed applications. Every changed frontend is linted, typechecked, and built; every changed backend is tested and vetted. Database changes validate the Prisma schema and build the migration image. Production promotion retags the existing staging manifest without rebuilding it.

Automatic SSH deployment stays disabled until the matching repository variable is set to `true`.

For the first production bootstrap, promote and deploy the `database` image before the six applications. That starts PostgreSQL, applies the immutable migrations, and loads the initial access data. Application promotions can then recreate only the selected application's API and web services.

### GitHub Actions secrets

| Secret | Purpose |
| --- | --- |
| `DOCKERHUB_USERNAME` | Docker Hub login name |
| `DOCKERHUB_TOKEN` | Token with access to the private repository |
| `TS_OAUTH_CLIENT_ID` | Tailscale GitHub Actions OAuth client |
| `TS_OAUTH_SECRET` | Tailscale GitHub Actions OAuth secret |
| `STAGING_SSH_HOST` | Debian Tailscale IP, initially `100.100.20.3` |
| `STAGING_SSH_USER` | Debian deployment user |
| `STAGING_SSH_PRIVATE_KEY` | Debian deployment key |
| `PRODUCTION_SSH_HOST` | OCI Tailscale IP, initially `100.100.20.2` |
| `PRODUCTION_SSH_USER` | OCI deployment user |
| `PRODUCTION_SSH_PRIVATE_KEY` | OCI deployment key |

### GitHub Actions variables

| Variable | Initial value | Effect |
| --- | --- | --- |
| `ENABLE_STAGING_DEPLOY` | `false` | When `true`, a successful staging build deploys the complete stack to Debian. |
| `ENABLE_PRODUCTION_DEPLOY` | `false` | When `true`, manual image promotion also deploys the selected version to production. |

When an official server becomes available, change the production SSH secrets to that server and move the OCI host values into the staging secrets. The application images and Compose topology do not need to change.
