# Sistu laboratory workspaces

Sistu shares the main portal, account and laboratory memberships. It is not a separate application. The modules are Overview, Personnel, Equipment, Environment, Capabilities & Methods, and Documents. Capabilities & Methods contains Methods, Assurance results, CMC submissions, and KAN scope. The existing CMC route remains compatible; the same CMC records/editor/history are embedded in the laboratory workspace. Service feedback remains separate.

## Audience and access

Current lab staff/head grants plus a valid membership allow management of that lab's operational records and evidence. No personnel record creates an account or confers technical authorization. Director/deputy grants access only the aggregate `/api/sistu/summary` projection and workspace labels within the established directorate scope. They cannot use Sistu record, document, file or export endpoints; this is enforced by API authorization as well as navigation. Service-team access remains separate.

## Personnel

Draft historical profiles are not a current employee headcount. Operational roles, fields and source years stay unknown until supported. Evaluations, training, gap analysis, post-development outcomes and authorization evidence are appended as source records, with date precision, period, reported result, evaluator and document links. No automatic employee scoring or technical approval is performed. Private CV fields are not projected into profile lists or director summaries. Archiving preserves profiles and immutable history.

## Environment

Series retain room, parameter, unit, sensor/channel, source document, period, time precision and applicable limits. Observation values are immutable, including blanks and derived/source-workbook cache values. Missing values break the chart line. Exact time uses timezone-bearing ISO 8601; ordinal series cannot contain invented dates. Charts use straight sample connections and show source bounds only on the matching series. Counts outside limits are sample counts, never time exposure, days or a universal laboratory compliance rate.

The normalized CSV importer accepts `waktu,nilai,label,sel_sumber` (comma or semicolon separator), up to 20,000 observations per series. Preview validates metadata, time/unit/value rules and duplicate content without writing records. Save revalidates transactionally and rejects identical observations even when labels or source cells change. Raw workbook/report evidence is managed in Documents. Source-specific initial mappings are immutable data migrations, separate from schema migrations. Original ALMEMO logs and PDF-only reports remain evidence until their time/channel mappings are reliable.

Record edits use revision checks and idempotent request IDs. Evidence versions, calibration records, personnel evaluations, environment observations and audit history are append-only. Corrections retain original evidence and create a new record/version; obsolete series may be archived. Browser forms require same-origin JSON requests and the Sistu request header. Cross-lab evidence/sensor references are rejected in the API and database.

## Capabilities, methods and linked evidence

`rekaman_kapabilitas` is a version/evidence envelope, with an immutable lab, kind and code. KAN envelopes extend exactly one existing `lingkup_layanan` identity; CMC packages extend exactly one existing `kemampuan_cmc` identity. They do not create a second CMC submission. `versi_kapabilitas` appends method metadata, assurance results or KAN source stages. The envelope revision includes evidence changes, while version sequence counts metadata snapshots only. Last recorded is not the same as the applicable technical edition.

Methods distinguish a supplied primary instruction from a code only mentioned in another source. Assurance retains the reported result, criterion, object and date/year precision; no missing Pass/Fail cell becomes a pass. Annual object summaries are not individual test counts. KAN proposal, assessor recommendation, panel recommendation and decision remain distinct source stages. Recording a stage does not silently update official accreditation dates/state. Uncertainty is source text with its unit, never a financial RO budget or a value to sum across claims.

`bukti_kapabilitas` uses typed foreign keys to a document version, capability version, asset, calibration, competence record or environment series. Every link pins its owner version (CMC uses its existing submission package), target ID and server-derived source snapshot. Same-lab and owner/target constraints are enforced in PostgreSQL as well as the API. A new metadata version starts with its own evidence set. Supporting instructions are seeded only within the same source-edition folder; they require technical review. Cancelling a mistaken link appends a reason in `pembatalan_bukti_kapabilitas` and the audit history; it never deletes the link or evidence.

CMC evidence has its own envelope revision. It does not alter international status, identifiers or `riwayat_status_cmc`. The laboratory PIC uses the existing CMC editor for status changes, including continuation of a prior submission. No automatic matching of a KAN claim to an international CMC is inferred from a similar title.

Operational endpoints are under `/api/sistu/capabilities`, `/api/sistu/evidence/options`, and `/api/sistu/cmc/{id}/evidence`. Writes require same-origin JSON plus `X-SatuSNSU-Request: sistu`, a current lab membership, envelope revision and idempotent request UUID. Options are searched before a 100-result limit. Exports contain all metadata versions of matching identities and the exact evidence/source/retraction rows. Director summaries project counts by method field/source type, reported assurance outcome, KAN stage and existing CMC status; they contain no individual records, evidence URLs or source notes.

Initial M3 data are draft candidates from the reviewed Drive archive. The 2026 KAN form has proposed ranges and some assessor/panel text, but no confirmed decision validity. Those recommendation cells are retained with source references in notes; mapping them to a revised claim requires PIC review before a new stage is recorded. Unmapped scans, technical binaries and encrypted historical workbooks remain source evidence rather than invented measurements. Technical calculations continue in the workbooks.
