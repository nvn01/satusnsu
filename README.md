# Satu SNSU

Satu SNSU is an internal data and reporting platform. The active Oracle stack serves
`data.satusnsu.site` and `labmassa.satusnsu.site`. The other laboratory frontends
are prepared in this repository but are not yet published.

## Structure

```text
apps/<application>/            Independent Next.js UI for each application
backend/                       One Go HTTP API and PostgreSQL connection pool
database/                      Prisma physical schema and immutable migrations
scripts/                       Oracle deployment and backup verification
```

The shared API has application-scoped internal routes:

- `/main-portal/api/*` for the directorate portal;
- `/lab-massa/api/*` for Lab Massa.

Each frontend rewrites its public `/api/*` path to its own internal prefix.
The browser never connects to Oracle's public IP. Authorization remains based
on the application's grant, not solely on the route prefix.

## Data

SPARTA is a source, not a separate data domain. The canonical tables store
service requests, service activities, catalogue entries, and certificate facts.
Each imported row retains its source batch and raw payload for audit. The
physical PostgreSQL table and column names use Indonesian terms. Prisma model
properties may remain English where the application code uses them.

The imported `db_sparta_230926.sql` snapshot contributes 21,088 service requests,
63,630 activities, and 258 catalogue entries. The published certificate series
contains 12,082 workbook-validated certificates with a September 18, 2026
cutoff. The September 23 dump contains additional certificate numbers that need
reconciliation before replacing that series. There is no live SPARTA API access yet.
See [the data contract](docs/data-model-and-imports.md) and
[database relation diagram](docs/database-erd.md).

## Table views and exports

The main portal's certificate history, SPARTA certificates, source activities,
validated activities, and MRQ tables share search across displayed fields and
row details, inclusive date ranges, inline row details, and page sizes of
5, 10 (default), 25, 50, or 100. Compact summary cards and exported diagrams use
the complete filtered selection. Date labels identify the relevant source date
for each view. Table screens end at pagination; diagrams are available through
PNG and Excel downloads. Controls use Lucide SVG icons.
Separate start-date and end-date buttons each open a single-date calendar with
direct month/year navigation. Choosing a date updates the filter and closes that
calendar; the other endpoint stays unchanged. Either endpoint can be cleared for
an open-ended filter. Equal endpoints select one day, and invalid ordering is
disabled in the calendars and rejected by the API.

`GET /api/table-view` reuses the existing source selectors and application access
checks. `GET /api/table-view/export?format=csv|xlsx` exports all matching rows,
including source identifiers, independently of pagination. Excel contains typed
data, automatic column widths and plain black borders in `Data`, starting with
bold headers on row 1. Both sheets use ordinary cells without colored headers,
merged titles, automatic filters or frozen panes. `Diagram`
contains native charts driven by COUNTIF/SUMIF formulas referencing that sheet.
Typed formula results and native chart caches preserve the initial chart values
before a spreadsheet application recalculates the workbook.
Month, quarter, category, duration and target helpers recalculate from the exported
source columns. Category charts combine groups beyond the largest 12 into a
remainder; the data sheet preserves every filtered row. The separate PNG download
captures the filtered diagram for the selected source view. Geographic map
exports embed a PNG of the filtered province map in `Diagram`, alongside a native
province chart that remains connected to `Data`.

## Release

Pushes to `main` trigger GitHub Actions checks and candidate image builds.
No Debian deployment or local application/API test is part of this release path.
The `Promote Production` workflow retags the exact candidate manifests and,
when selected, deploys to the active Oracle project at
`/docker/satusnsu-preview`. The coordinated `full-stack` option is used when
database, API, and both published frontends must change together. It saves and
restore-checks a PostgreSQL backup before applying migrations.

Production image tags:

```text
novn01/satusnsu:database-<version>
novn01/satusnsu:backend-<version>
novn01/satusnsu:main-portal-web-<version>
novn01/satusnsu:lab-massa-web-<version>
```

The production Compose project is `satusnsu-preview` and uses its existing
PostgreSQL volume and Cloudflare Tunnel aliases. The database port is bound
only to Oracle's Tailscale interface for authorized database clients.
