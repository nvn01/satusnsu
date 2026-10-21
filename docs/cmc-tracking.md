# CMC identity and status tracking

The director's CMC page is `/scientific/cmc`. MRB sees the shared widget cards with annual workbook counts and a compact submission-status recap. Each card has the same **Lihat data** footer as other analytical pages. The published-ID catalog, annual stock and submissions open in the common detail page with table filters, diagram, pagination, export and the shared **Rincian** drawer. The drawer retains complete source/history evidence. Laboratory CMC/Sistu editing is unchanged. A submission record, a CMC version and a status observation are different grains; status history is never added to submission counts.

## MRB overview and published catalog

The applied workbook contains 76 MRB CMCs in 2025 and 75 in 2026 across four known laboratory rows. Radiasi Pengion is explicitly zero; Biologi is absent and remains unavailable. The whole-SNSU total is not the MRB denominator. Year selection filters the workbook observations and the original submission year; it never reconstructs a historic KCDB catalog from publication dates.

A public KCDB API snapshot captured on 21 October 2026 adds all 75 published MRB IDs (40 M, 27 AUV, 8 L) to `batch_impor`/`baris_impor`, with raw payload, normalization, observation time and SHA256. It does not create local submissions or status events. Chemistry/Biology (QM) is not assigned to the MRB Biologi lab. The complete API response contained 184 SNSU entries; TK changes are outside this MRB import and do not overwrite workbook stock.

The catalog links to local submission history only by exact full ID and laboratory. A similar title or a shared base ID with a different version is not a match. The three published submissions overlap with catalog IDs; catalog and submission totals must not be added together. Submission kind `REVISION` is distinct from status `REVISION_REQUESTED`.

`GET /api/cmc/insights` returns the complete scoped register plus `stock`, `inventory` and `inventoryAsOf`; it uses the same authorization as the existing API. The existing paginated `GET /api/cmc` remains compatible with the operational workspace. Published inventory is the latest captured public snapshot regardless of the submission-year filter. The five-sheet Excel export includes annual stock, current published IDs, submissions, history and incomplete source slots, with real used-range dimensions and preserved blank values.

All MRB analytical submenu pages share one compact title and an upper-right year selector, default2026, with **Semua tahun** and actual source years. The overview has one set of widgets for the selected period. Undated stock retains its source label; a year selection does not invent historical inventory. Laboratory/form/snapshot context is retained when changing period or opening/backing out of detail. Root dashboard and operational editors keep their existing flow.

The common table adapters `view=cmc&metric=inventory` and `view=cmc&metric=submissions` reuse CMC authorization and its complete scoped projection. Current public IDs are independent of reporting-year selection; submission rows use original submission year. No new business rows or histories are written. Generic CSV/Excel exports preserve source fields hidden from the compact screen, full exact-version identifiers, immutable event JSON and source checksums. The existing five-sheet `/api/cmc/export` remains available for operational/full-register export.

## Identity and evidence

`kemampuan_cmc` is one stable record per known official CMC identifier/version. The full identifier is unique, including its version suffix. Before the official identifier is available, a laboratory's local submission reference is required and unique within that laboratory. A later official identifier can be attached to the same UUID. An existing official identifier cannot be silently replaced or merged by title. Related official versions are shown separately.

Continue a review or revision on the existing record. Changing calendar years does not create another submission or change its original submission year. A different official version may be recorded separately, with submission kind `REVISION`. Year-only source dates remain year-only. Incomplete source placeholders are excluded from submission counts.

`riwayat_status_cmc` stores append-only observations: status, exact event date when known, source observation date, recording time, verification time/method, evidence reference/checksum and authenticated recording actor. Imported evidence has no invented human actor. A historical observation can be appended without replacing the last recorded status. Corrections use another event; UPDATE/DELETE of history is rejected by a database trigger.

The initial migration uses eight titled rows from the already imported CMC Submission worksheet. Three exact identifiers have public KCDB verification and earlier APMP report observations. Source rows and workbook stock figures are unchanged. Source-reported status is distinguished from public verification; absence from public search does not establish an unpublished/rejected state. No review SLA or elapsed-time classification is inferred.

## PIC access and API

The user selected **a PIC per laboratory**, all using **one portal at `data.satusnsu.site`**. CMC and future Sistu share this application and login. Directors/deputy retain read access within their established directorate scope. Writes require an active main-portal operational grant (`lab_staff` or `lab_head`) and a current membership of the affected laboratory. PIC accounts use the `lab` portal profile; they cannot read directorate analytics by changing URL parameters.

The authorized access migration moves the existing Massa PIC username `00200` to main-portal, changes its display name to **Ian Rizky Ramadhan**, disables its old generic director-viewer grant, and retains the existing username/password state and lab membership. The separate Lab Massa application and its sessions/grants are disabled, its code/API mount/runtime removed, and old domain bookmarks redirect to the portal. No laboratory or business history is deleted. Other PIC onboarding should use main-portal grants and current memberships, never a new laboratory application.

The same `/scientific/cmc` register gives directors read access and PICs a create/update form according to API authority. Search existing records before creating one. Updates append evidence to the stable identity; conflicts offer the existing record or a refresh. No production test entries are created during QA.

Authenticated endpoints in the main portal:

- `GET /api/cmc`: submission-year/lab/status/search filters, page size50, evidence coverage.
- `GET /api/cmc/{id}`: record, source evidence, timeline and related authorized versions.
- `GET /api/cmc/export`: all filtered records, history and incomplete-source sheets.
- `POST /api/cmc`: new identity/version with evidence and a UUID request key.
- `POST /api/cmc/{id}/events`: append evidence; requires expected record revision and a UUID request key. Optional ID attachment is audited.

Mutation requests use JSON, `X-SatuSNSU-Request: cmc` and an Origin matching the trusted application URL in the database. Actor identity comes from the authenticated session. Retrying the same request/body is idempotent; conflicting identities or concurrent stale revisions return409. No deletion/merge endpoint exists. PIC entries are reported observations; they do not acquire automatic official-verification status.

## Operations and checks

Schema and source data use separate immutable Prisma migrations. Validate them on an unexposed production copy and keep a fresh private database backup before production migration. The Oracle component worker does not migrate databases. Rolling back the application leaves the additive schema/history intact; removal of retained evidence would require a separately reviewed forward migration.

Mutation journeys in `backend/internal/cmc/integration_test.go` only run with `CMC_TEST_DATABASE_URL` and refuse a database name outside `p03_test*`. They cover access, unknown dates, duplicate identities/retries, concurrent updates, version separation, ID attachment, append-only history and actual XLSX cells. Production browser QA is read-only.

Official identifier guidance: [BIPM CMC identifiers](https://www.bipm.org/en/cipm-mra/kcdb-help), [CIPM MRA-G-13](https://www.bipm.org/documents/20126/43742162/CIPM-MRA-G-13.pdf). Captured source responses and task-specific reconciliation remain in the separate Job evidence workspace.
