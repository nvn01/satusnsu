# CMC identity and status tracking

The director's register is `/scientific/cmc`. Existing stock-chart URLs remain available and retain their original semantics. A submission record, a CMC version and a status observation are different grains; status history is never added to submission counts.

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
