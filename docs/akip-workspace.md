# AKIP workspace

AKIP lives in the main portal with five sidebar pages: Ringkasan AKIP (`/akip/overview`), Indikator & Review (`/akip/indicators`), Rencana & Realisasi (`/akip/ro`), Data Dukung (`/akip/evidence`), and Impor Excel (`/akip/imports`). `akip_operator` edits/imports drafts; `akip_reviewer` also reviews and publishes. Director/deputy grants read published aggregates only within their existing MRB/TK/SNSU scope and have no import page. Historical administrator, Admin Data, service-team and cooperation grants do not imply AKIP access.

The explicitly reviewed generic team identity is username `00600`, display name `PIC Tim AKIP SNSU (sementara)`, with `akip_reviewer` only. The provisioner receives the chosen password on stdin, hashes it with Argon2id, and transactionally creates this identity/grant. It refuses mismatched or already provisioned accounts. Credentials are not migration data. Provision only after the role migration and frontend are ready.

## Working through the pages

Ringkasan starts with the publication state and the next review action, then separates identified PK/IKU codes from their reporting-period observations. An indicator is counted once per organization/year/code, even when September and October each have a record. Uncoded records are reported separately rather than invented or merged into a definition. The review queue and publication totals cover all record kinds and are labelled separately from indicator counts. These are data-coverage counts, not performance scores. Each organization shows its indicator count, readable source periods, period-record count and current unpublished versions; a newer draft does not erase an earlier pinned publication.

The indicator register lives on its own page, with name/code search, version-status filtering and six rows per page. Target, workbook source value, published realization and current-version status retain distinct columns. Opening an indicator exposes its full title, source, review and history without a duplicate icon action. On phones the same table is arranged as labelled rows with no horizontal indicator-title scrolling. Search runs across the full authorized indicator list before pagination. Excel export includes all indicators in the selected organization/year/period; table search and status do not narrow the export. Lists show the visible result range, and pagination controls appear only when more than one page is needed.

Organization, year and month are carried between sidebar destinations and retained in the URL. Changing year clears the selected month. Semua bulan includes every period in the selected year; selecting a month also includes annual records. Import history is year-wide within the user's grants, while each upload specifies its own organization and optional period.

Impor Excel opens with upload history. Unggah Excel opens a focused dialog; a successful upload replaces the history with its preview. Kembali ke riwayat unggahan returns to the list. Count-labelled filter buttons expose the actual NEW, CHANGED, SAME, CONFLICT, INVALID, SKIPPED and APPLIED populations; choosing a result clears selection and returns to its first page. Conflict filtering does not authorize applying conflict rows. Record details separate Data & sumber, Review and Riwayat, keeping source evidence, review actions and immutable history available without stacking them on the main page. Long indicator titles live in the detail body below a compact indicator-code header.

## Source, import and review

The monitoring workbook adapter classifies its 48 sheets, including the PK directorate/deputy definitions, RO, risk and supporting records. A compact `AKIP` exchange sheet supports stable-template imports. Unknown/encrypted/macro templates are rejected; formula caches remain source evidence.

Upload creates an immutable source file and preview in the shared `batch_impor` / `baris_impor` ledger. One physical row may yield multiple candidates, each retaining its actual scope, period and source coordinates. Review shows NEW, CHANGED, SAME, CONFLICT, INVALID and SKIPPED candidates. Applying selected valid rows creates drafts atomically and rechecks revisions; missing spreadsheet rows do not delete records. Identical files/actions are idempotent. Re-importing unchanged source cannot erase later reviewer corrections.

Source `reportedValue`/`reportedTextValue` is separate from verified `value`/`textValue`. Confirmation of definition, calculation basis, source reference and cutoff precedes publication. A reviewer may hold editing rights; no unconfirmed two-person policy is invented. Review/publication actors and immutable history remain explicit. A published version stays pinned while a later draft is prepared. Categorical SPIP levels do not receive a percentage, missing/zero values stay distinct, and undefined denominators remain undefined.

Monthly certificate rows reconcile certificate/order/registration/approval/field identities, never blind-create SPARTA requests. A match is not a claim that all source fields agree. Manual Chemistry/Biology reported values remain separate. CMC submissions, recognized CMC, asset schedules, billing and realized cash retain distinct meanings. RO values aggregate only within matching period, stage and unit.

`GET /api/akip/access`, `/summary`, `/records`, `/imports`, and `/export` expose the workflow. Version review/publication and import apply require same-origin/custom-header checks and transaction-level grant revalidation. Original workbook downloads require operational AKIP grants; director summaries/exports exclude draft notes and source bytes. Version details pin the original download URL and SHA256.

Limits: 16 MiB uploaded workbook, 128 MiB expanded ZIP content, 64 sheets, 100,000 source rows, 500,000 populated cells, 20,000 candidates and 500 candidates per apply. Long file work has a 90-second deadline and one concurrent import slot; ordinary API deadlines remain unchanged. The Next.js proxy permits an 18 MiB multipart envelope, while handlers retain smaller individual limits.

## Related reporting changes

Order-derived subscopes belong to Services → Laboratories for directors/deputy. Sistu recap contains lab-management/source evidence aggregates; the PIC's operational subscope view is preserved. Customer office rankings exclude internal entities while composition retains external, internal and unclassified populations. Revision-event year and original certificate-approval year remain separate.

Customer–CMC coverage is at `/customers/cmc-coverage`. Only current PICs review individual requests; directors/deputy receive aggregates. Verified coverage requires the actual parameter, range, unit, conditions, uncertainty and published-date evidence. Unreviewed does not mean a gap. Changed service or CMC source fingerprints invalidate prior assessments to STALE. See [Sistu workspaces](sistu-workspaces.md).
