# Portal UI

This guide covers the Next.js portal in `apps/main-portal/src`. Use the existing
[route and entry-read contract](../README.md#portal-routing) when adding a screen.

## Director workspaces

**Atur tampilan** opens widget and sidebar settings for MRB and TK. **Atur widget**
on a reporting page scopes changes to that page. Drag a handle within its list
or use the arrows, then choose **Simpan**. Use the eye to restore hidden items.
**Atur ulang** resets the selected tab and takes effect when saved. **Batal** and
Escape discard the draft. Authorized direct links and search still work after
hiding a menu item.

| Change | Implementation | Check |
| --- | --- | --- |
| Home widget | Add a stable ID and label to `lib/dashboard-layout.ts` and render it in the relevant home group. | Compare the server's `entryReads` and the client after hiding the last consumer of each source. |
| Analysis group | Give the group an explicit ID in `lib/analysis-pages.ts`. Keep the same ID when translating a title. | Check all labs, single lab and year changes. An item outside the current scope retains its saved position. |
| Specialist chart | Put a direct child with a stable `chart` and `title` inside `app/WidgetGrid.tsx`. | Keep essential filters, source notes, totals needed by other charts and record links available. |
| Lab destination | Update `lib/sistu-navigation.ts`, the corresponding icon and the existing route contract. | Verify local task matches, the active lab path, direct navigation and a denied lab. |

Always start with the authorized catalogue. Intersect saved IDs with it before
rendering or loading a widget. Construct routes and API queries from known entries.
Use `home`, `menu`, or `view.<section>.<slug>` for a panel and append the group
ID for child preferences. Panel segments use lowercase letters, digits and hyphens.
Keep widget IDs unique within a group. Share reads when two widgets use one
source. Check dependencies before skipping a read, including the 2026 budget
estimate and the annual year selector. On MRB recalibration the schedule filters
apply to the register and costs. **Tahun riwayat** applies only to historical
charts.

### Persistence

The Go API returns the layout with `GET /api/auth/me` for supported profiles.
`POST /api/auth/dashboard` accepts a revision, panels, username and role. The
authenticated user ID and profile determine the row in `preferensi_dashboard`.
Username and role guard against submitting a stale tab. Revision zero creates
the first row. Subsequent writes match and increment the current revision.
A 409 requires reloading the current layout. A failed preference read leaves
the default view available without allowing an unversioned overwrite.

The [migration](../database/migrations/202612220001_dashboard_preferences/migration.sql)
adds one table with a composite key and a foreign key to `pengguna`. Existing
users need no backfill. A reset keeps the row and advances its revision. Apply
the migration before enabling writes. A prior portal and API can ignore this
table during a rollback.

## Shared UI and Sistu

Use `app/ui/Button` for standard actions. Its variants own spacing inside the
control, accessibility states and focus styling. The feature owns surrounding
layout in its CSS module. Use `app/ui/Dialog` for modal focus, Escape, scroll
locking and returning to the opener. Keep draft handling in the editor.

For a [Sistu form](sistu-workspaces.md), use `SistuModal`, mark the scrollable
body and keep save actions outside it. Use `SistuFormSection` or a focusable
heading or summary with `data-form-section`. Provide a concise `guideTitle`
when the full heading is long. Pair native `required` with the visible
`RequiredField` label using the same condition. The guide counts missing
enabled fields. Server validation still applies to dependencies and evidence.
Moving between sections must leave the draft unchanged.

Derive lab features from `lib/sistu-lab.ts`. Retain existing field labels and
reuse loaded choices only for the matching lab and directorate. Go enforces
membership and pilot permissions. Keep original values, date precision and
the distinction between blank, zero, estimate and actual cost.

## Verification

Run the existing GitHub Actions verification workflow. Cover request selection
and stable IDs in `portal-entry.test.mjs` and `director-period.test.mjs`,
and task discovery in `sistu-navigation.test.mjs`. Exercise drag, arrows,
cancel, reset, reload, direct links, role isolation and actual requests in
`portal-routing.browser.mjs`. Check focus, conditional fields and the fixed
footer at 390 × 500 in `sistu-detail-polish.browser.mjs`. Use the disposable
real-stack suite for persisted revisions, rejected writes and staff workflows.
