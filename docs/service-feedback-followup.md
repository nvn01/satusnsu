# Service feedback follow-up

All roles use the same portal and login at `data.satusnsu.site`. The module is **Services → Tindak lanjut masukan** (`/services/feedback-followup`).

## Ownership and access

The user selected Tim Layanan to record all follow-up. The `service_followup_mrb` role manages MRB feedback, including closure with evidence. Directors retain their existing directorate read scope; the deputy can narrow MRB/TK. Main-portal laboratory roles read only their current laboratory memberships and cannot update feedback. This does not change CMC permissions or grant broader analytical access to service staff.

The initial, explicitly temporary account is `00400`, **PIC Tim Layanan MRB (sementara)**. Its schema/data migration contains no password. The existing `provision-portal-user` command accepts this exact account/name/role only while its password is unset, with JSON on stdin. Credentials stay outside source and images. Replace the temporary ownership with named, authorized service accounts when the user identifies them; keep the historical actor records.

## Source and meaning

The existing survey pipeline reads the last applied SPARTA import of `tb_umpanbalik`. Nonblank `attr_kritiksaran` must have a unique native ID and an unambiguous registration/order linkage to a known laboratory. The P1–P19/P1–P10/P1–P9 score pipelines are unchanged. Contact, demographic and customer-name columns are not added to this module.

A logical feedback key uses the existing directorate/laboratory/order/year/normalized-text identity. Repeated rows of the same logical feedback retain their separate native source IDs. Follow-up tables contain metadata and references, not copied survey comments. Native source links preserve the saved case when a current source row is re-imported or corrected. Original import-row references remain restricted from deletion. Only feedback present in the latest linked source cohort is shown; a missing source is not inferred to be resolved.

The source has no historical handling columns. **Belum ada catatan tindak lanjut** therefore means no known portal record, not unanswered. Survey year filters the source cohort, independently of event dates. No SLA, sentiment, cause, response age or requirement for action is inferred.

Recorded states:

- **Perlu ditelaah**: a review note is required.
- **Sudah ditanggapi**: the response is required; this is not action completion.
- **Tindakan berjalan**: an action is required.
- **Tindakan selesai**: action and an evidence reference are required.
- **Tidak memerlukan tindakan**: a reason is required, including for manually reviewed appreciation.

Every save appends an immutable snapshot with the authenticated actor, an active authorized service PIC, server recording time, optional actual event date and supporting text. Corrections/reopening append another event. A blank actual date stays unknown. Actor/PIC names shown in UI/export follow the current account display names; IDs remain stable in the event records.

## API and exports

- `GET /api/feedback-followup`: authorized cohort, recorded status counts, laboratory coverage and paginated register.
- `GET /api/feedback-followup/{key}`: original comment, latest snapshot, source IDs and complete event history.
- `POST /api/feedback-followup/{key}/events`: service-only append, strict JSON, application Origin and `X-SatuSNSU-Request: feedback-followup` required.
- `GET /api/feedback-followup/export`: full filtered XLSX register, event history, source IDs and definitions, independent of register pagination.

Inputs use server-validated statuses/PICs, optimistic revisions and idempotent request IDs. The write transaction rechecks and locks the live session/grant; client fields cannot select the actor or recording time. XLSX source/user text is explicitly written as strings, not executable formulas. Evidence references render as text; only HTTPS references without embedded credentials become clickable.

No messages are sent to customers. WhatsApp/email intake and attachments are deferred. Production QA reads real data; mutating journeys use an isolated database copy on Oracle.

## Release and recovery

Follow `oracle-release.md`: isolated migration/authorization/history/export tests first, Oracle native checks and immutable images, private database backup, the two additive Prisma migrations, then the checked API and portal images. Initialize the temporary credential through the reviewed runtime command. Verify source counts, zero synthetic production events, existing grants/CMC/source invariants and live roles/exports.

Application rollback uses the previous API/portal images. Retain the additive tables and recorded evidence; never delete history to roll back an application. Any later schema/data correction is a new immutable migration.
