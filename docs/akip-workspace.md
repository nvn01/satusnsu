# AKIP workspace

AKIP lives in the main portal at `/akip/overview`, `/akip/ro`, `/akip/evidence`, and `/akip/imports`. `akip_operator` edits/imports drafts; `akip_reviewer` also reviews and publishes. Director/deputy grants read published aggregates only within their existing MRB/TK/SNSU scope. Historical administrator, Admin Data, service-team and cooperation grants do not imply AKIP access.

The explicitly reviewed generic team identity is username `00600`, display name `PIC Tim AKIP SNSU (sementara)`, with `akip_reviewer` only. The provisioner receives the chosen password on stdin, hashes it with Argon2id, and transactionally creates this identity/grant. It refuses mismatched or already provisioned accounts. Credentials are not migration data. Provision only after the role migration and frontend are ready.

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
