# Sistu laboratory workspace — foundation

The existing main portal and session serve laboratory PICs and director readers. This first package implements `/sistu/overview`, `/sistu/equipment` and `/sistu/documents`. CMC remains at its compatible `/scientific/cmc` route with its existing identity, history, grants and exports. Personnel, environment, technical methods, insitu/provider operations and quality actions follow as separate packages.

## Records and evidence

- `LabAsset`, `AssetCalibration` and `Attachment` are reused. An asset's physical condition can be unknown. DRAFT/RECORDED/ARCHIVED describe the **record**, separately from fitness or accreditation.
- One physical device can have several calibration functions and certificates. The current calendar reads the most recently recorded entry **for each function**. A historical correction is another record; it does not overwrite evidence. The overview counts function schedules, not unique devices, in its year plot.
- Full dates, year-only dates and original schedule wording are retained separately. No annual interval, date of 1 January, compliance score or overdue classification is inferred.
- Documents have metadata, append-only evidence versions, optional source links and optional uploaded content. The catalogue and equipment links refer to the same document. Byte-identical uploads and identical source/version references are detected within the authorized lab.
- Uploaded evidence is limited to 8 MiB and downloaded as an attachment with `nosniff`. The application does not execute workbooks, macros, CAD or technical calculations. Document content is stored with the existing PostgreSQL backup, behind the same authorization as the document. Initial source documents use Drive links and their frozen SHA256 values.

The frontend proxy envelope allows 12 MiB to accommodate base64 plus metadata for an 8 MiB file; the Go handler independently enforces the decoded 8 MiB limit and bounded JSON. The option follows the [Next.js proxy body-size contract](https://nextjs.org/docs/app/api-reference/config/next-config-js/proxyClientMaxBodySize).
- Event history is append-only, with actor, request identity, request hash and optimistic revision. Retrying a successful request returns its original result. Outdated or conflicting writes are rejected.

## Access and endpoints

The API is mounted under the existing `/main-portal/api/sistu` domain rewrite. Current application grants and current laboratory memberships determine access. Lab staff/heads can edit their authorized labs. MRB/TK directors and the deputy retain their established read scopes. The temporary service-follow-up role has no Sistu access. Origin/custom-header/JSON checks and transaction-time session/grant/membership locks protect writes. No account or grant is broadened.

GET catalogue, asset/document lists, details, files and XLSX exports are read-only. POST creates assets/documents, appends calibration/version records or links documents. PUT updates asset/document metadata with the expected revision. Archiving retains all evidence. The frontend does not expose deletion of published history.

## Initial source package

The R.051 document `1ddkDxyhMSFJSbvKKbUJaxUk96_VhPeLW` is frozen at SHA256 `97440b74ff97469bda926311c4e6b3b8ef3d655a6b170062effcbd0616215fc3`. Its 18 source rows map to **16 physical draft assets, 14 calibration records and one source document linked to all 16 assets**. The owner explicitly confirmed on 20 October 2026 that the TROTEC DL200D/24312210802035 and Extech/A.075088 entries each describe one multifunction device with independent certificates/schedules. No source file is modified, and no validity decision is inferred.

Original table rows, source hash, wording and row-level lineage remain in the imported records/history. An unrecognized month spelling such as “4 Mareti 2027” retains its literal wording and only its unambiguous year. INACTIVE wording is retained as source information without assigning a failure cause. Other inventories are not silently merged into this initial source package.

## Verification and release

Schema and source data use separate immutable Prisma migrations. Verify both on an unexposed restored production copy before production migration. `SISTU_TEST_DATABASE_URL` tests refuse databases not named `p02_test*`. They cover role/lab isolation, unknown dates, retries, duplicate identities, concurrent writes, multifunction calendars, evidence downloads, retained versions, immutable history, archival and real XLSX contents. Production browser QA remains read-only.

Follow `oracle-release.md`: Oracle checks/native builds, private backup, reviewed additive migrations, then the exact checked API and frontend images. Preserve the original accounts/grants, source imports, CMC and service follow-up history. Rolling back the application retains the additive schema and evidence; data removal requires a separately reviewed forward migration.
