# Satu SNSU

Satu SNSU is an internal data and reporting platform. Directors and laboratory
PICs use one application and login at `data.satusnsu.site`. CMC and future Sistu
modules belong to that application. The separate Lab Massa app is retired;
its old domain redirects to the portal. Laboratory data and history are retained.

## Structure

```text
apps/main-portal/               Active Next.js UI for all portal roles
backend/                       One Go HTTP API and PostgreSQL connection pool
database/                      Prisma physical schema and immutable migrations
scripts/                       Oracle deployment and backup verification
```

The frontend rewrites public `/api/*` requests to `/main-portal/api/*` on the
internal Go API. The browser never connects to Oracle's public IP. Operational
PIC access requires a main-portal grant and current laboratory membership.
Directorate read scope is separate; PICs cannot expand it through URL filters.

## Portal routing

Each authenticated task context has one explicit home within `apps/main-portal`:

| Context | Home |
| --- | --- |
| MRB, TK, Deputy | `/dashboard/mrb`, `/dashboard/tk`, `/dashboard/deputy` |
| Laboratory PIC | `/labs/{laboratory-code}` |
| Service follow-up | `/service-desk` |
| Cooperation operator | `/cooperation` |
| Data administration | `/admin-data` |
| AKIP operator | `/akip` |
| Proficiency testing | `/up` |

Laboratory paths use the exact granted code in lowercase, such as
`/labs/snsu-massa/recalibration`. API requests continue to use the laboratory UUID.
Paths identify tasks and supported records; queries retain list filters, pages,
selected versions and view state. AKIP and Admin import-job details use validated
query IDs on their existing section routes. Executive AKIP pages remain aggregate
views; operational details require the appropriate task context.

`src/lib/portal-routes.ts` is the shared route contract. The authentication proxy
resolves old links after checking the session. `src/app/PortalRouting.tsx` adapts
feature links and navigation hooks to canonical destinations, while existing
feature components receive decoded task paths and API scope. New feature links
should use that adapter, and new destinations should extend the route contract
and its round-trip/access tests. Server entry points may continue to use native
Next.js redirects and `notFound`.

An explicit inaccessible lab or task context displays an access message before
operational components mount. Eligible context switches require a user action
and preserve the linked destination. Same-origin login return links retain the
requested task. Go APIs remain responsible for record and membership checks.

The route unit suite covers all nine profiles, aliases and scope precedence.
The compiled browser suite exercises login/context boundaries, record links,
filters, reload and Back in GitHub Actions. Read-only visual review uses the
exact Actions artifact without rebuilding locally.

See the [portal UI guide](docs/portal-ui.md) for personal layouts, shared controls,
lab forms and verification of hidden widget requests.

## Reading portal data

- Give a primary workspace a direct Next.js page. Import secondary tools
  through `src/app/PortalFeatures.tsx`. Use `src/app/RecordTools.tsx` for
  on-demand record tools. Keep chart renderers independent
  of record tables, date pickers and exports. Use `PageSkeleton` for deferred
  features. A register and its record paths share one workspace so opening
  a detail does not reload the general feature router. Portal links keep
  prefetching off by default because each navigation checks the session.
- For a direct, unfiltered entry, the proxy forwards only a validated path
  hint. The request layout checks the session with Go and applies the same
  route contract before reading any workspace data. Aliases, filters and
  client navigations keep the proxy checks. Preserve `RouteAccessBoundary`
  and Go authorization for every endpoint, including summaries.
- Add small default reads to `src/lib/portal-entry.ts` and consume their exact
  URL with `usePortalResource` or the matching workspace hook. The server
  sends the authorized shell after 150 ms if a summary is still pending.
  A single summary can finish in the streamed page for up to 2.5 seconds.
  Groups share 750 ms so a secondary request cannot hold other panels
  longer. The server stops reading each decoded response over 96 KiB.
  Session and workspace reads use `no-store`. Only hydration reuses them.
  Filters, navigation, refresh and failed reads go through the browser API.
  Only a confirmed 401 redirects to sign-in. On a failed session check keep
  the workspace hidden and allow a retry. A changed account, role or lab
  membership requires a fresh document. Verify session expiry, focus and
  the first interaction under network throttling.
- Use `src/lib/reporting-defaults.ts` for the published reporting year. The
  server and browser must use the same query builders for initial reads.
  Keep the AKIP planning year and historical source dates independent.
- Keep the SPARTA publication ID with the document so subsequent requests
  can detect a source change. A response set with conflicting versions
  is discarded. The executive overview groups requests by year, directorate
  and service. MRB groups native certificate counts by field and year.
  Detail and export handlers continue to retrieve their forming rows.
- Request only the data a screen uses. The Sistu register accepts
  `catalog=access`, `assets` or `documents`. Omitting it loads both registers.
  Register screens add `includeRelatedFields=1` for the other register's field
  labels without downloading its records. For an unfiltered register only,
  `firstPage=1` returns the first 20 active or draft rows, the full non-archived
  count and both scoped field lists. Later pages and filtered searches use
  `registerPage=N`. One SQL statement returns the page and total on a normal
  browse. On a filtered read the Go API applies the export matching rules
  to all scoped candidates, prioritizes exact asset codes and serials, and
  returns up to 20 matches. Only catalog responses without `registerTotal`
  need browser filtering and slicing. Folders and editors keep their own
  projections. See `src/lib/sistu-register.ts` for URL construction and
  `src/lib/use-sistu-workspace.ts` for request lifetimes and pagination.
- The Massa schedule preview can return
  `itemsDeferred` for larger sets. On expansion replace the counts and items
  together from the full response. Asset links load a separate
  `catalog=document-options` projection for the document picker.
  Use `useSubscopeChoices` for selectors, which need only the authorized labs
  and options from `/api/sistu/summary?projection=options`. The full summary
  and export share the aggregate queries in `backend/internal/subscope`.
- Keep record IDs and authorized laboratory IDs in the same SQL predicate.
  Apply grants before display filters. In particular, invoice attribution
  considers the full authorized set so a filter cannot change the value
  assigned to one laboratory.
- Keep canonical SPARTA reads under the publication lease. Resolve the active
  publication once per statement and keep evidence joins optional for
  unmatched requests. Use the matched route pattern for latency telemetry.
  Never record a raw request URL or a record ID as a route.
- For a read-path change, compare both directions with `EXCEPT ALL` in the
  same read-only snapshot. Include missing dates, repeated identities,
  out-of-scope records and empty selections. Review SQL execution time and
  compiled browser timings separately. Use Actions with `verify_only=true`
  to exercise the disposable database and portal before release.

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

Follow the [GitHub Actions and Oracle runbook](docs/github-oracle-release.md).
GitHub Actions verifies the selected components and builds source-tagged Docker Hub
images. Promote the verified SHA without rebuilding. Oracle pulls those images
over Tailnet and runs the production checks. Use a separate immutable migration
and verify the backup before any database change.

The live manifest is `compose.ui-preview.yml`. The project name and filename
are retained to preserve the existing database and network bindings. The
other Compose variants and local or Oracle build scripts are historical.
There is no staging step.

Production image tags:

```text
novn01/satusnsu:database-<version>
novn01/satusnsu:backend-<version>
novn01/satusnsu:main-portal-web-<version>
```

The production Compose project is `satusnsu-preview` and uses its existing
PostgreSQL volume and Cloudflare Tunnel aliases. The database port is bound
only to Oracle's Tailscale interface for authorized database clients.
