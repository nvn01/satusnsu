# Sistu laboratory workspaces

Sistu shares the main portal, account and laboratory memberships. It is not a separate application. The current modules are Overview, Personnel, Equipment, Environment and Documents. Existing CMC and service-feedback identities/history remain on their existing routes; capabilities/methods and deeper CMC integration are a later package.

## Audience and access

Current lab staff/head grants plus a valid membership allow management of that lab's operational records and evidence. No personnel record creates an account or confers technical authorization. Director/deputy grants access only the aggregate `/api/sistu/summary` projection and workspace labels within the established directorate scope. They cannot use Sistu record, document, file or export endpoints; this is enforced by API authorization as well as navigation. Service-team access remains separate.

## Personnel

Draft historical profiles are not a current employee headcount. Operational roles, fields and source years stay unknown until supported. Evaluations, training, gap analysis, post-development outcomes and authorization evidence are appended as source records, with date precision, period, reported result, evaluator and document links. No automatic employee scoring or technical approval is performed. Private CV fields are not projected into profile lists or director summaries. Archiving preserves profiles and immutable history.

## Environment

Series retain room, parameter, unit, sensor/channel, source document, period, time precision and applicable limits. Observation values are immutable, including blanks and derived/source-workbook cache values. Missing values break the chart line. Exact time uses timezone-bearing ISO 8601; ordinal series cannot contain invented dates. Charts use straight sample connections and show source bounds only on the matching series. Counts outside limits are sample counts, never time exposure, days or a universal laboratory compliance rate.

The normalized CSV importer accepts `waktu,nilai,label,sel_sumber` (comma or semicolon separator), up to 20,000 observations per series. Preview validates metadata, time/unit/value rules and duplicate content without writing records. Save revalidates transactionally and rejects identical observations even when labels or source cells change. Raw workbook/report evidence is managed in Documents. Source-specific initial mappings are immutable data migrations, separate from schema migrations. Original ALMEMO logs and PDF-only reports remain evidence until their time/channel mappings are reliable.

Record edits use revision checks and idempotent request IDs. Evidence versions, calibration records, personnel evaluations, environment observations and audit history are append-only. Corrections retain original evidence and create a new record/version; obsolete series may be archived. Browser forms require same-origin JSON requests and the Sistu request header. Cross-lab evidence/sensor references are rejected in the API and database.
