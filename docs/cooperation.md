# Cooperation and international representation

The main portal provides one cooperation workspace, with three registers: agreements, representation memberships and activities. Existing director URLs remain `/cooperation/national-cooperation`, `/cooperation/international-cooperation` and `/cooperation/international-representation`. Directors and the deputy receive aggregate projections; `/cooperation/manage` and the root workspace for cooperation operators provide records, editing, history, source downloads and Excel exports.

## Access

`cooperation_snsu` manages MRB, TK and institution-wide SNSU records. `cooperation_mrb` and `cooperation_tk` are narrower roles, with no automatic access to shared/private SNSU sources. The user-authorized initial account is **00500 — PIC Tim Kerja Sama SNSU (sementara)**. Password initialization uses `provision-portal-user` on stdin for the exact migrated identity while its password is unset. Credentials are outside the repository and images.

MRB/TK directors receive their directorate's aggregates and explicitly labelled shared SNSU context. The deputy can narrow the aggregate scope. None receives the operational record/file/export endpoints. Lab and service roles have no cooperation access. Cooperation grants do not grant CMC, service follow-up, directorate reporting or Sistu operational access. The server checks role/session validity again inside write transactions.

## Identity and evidence

Each agreement has one stable identity, even with two numbers from the parties. Representation separates a source person identity from memberships: several committees do not become several people. A new membership reuses an existing person; duplicate normalized membership identities are rejected. Activities can reference an agreement or representation in the same scope.

Writes append immutable versions with actor, time, reason, source key, optimistic revision and retry identity. Conflicting edits return 409. Archiving adds a version and can be reversed through another version; there is no permanent delete endpoint. Scope, kind and source key are immutable. Uploads preserve bytes, deduplicate by SHA256 within a scope, and are limited to 8 MiB: PDF, PNG, JPEG, macro-free XLSX or DOCX. Each evidence link has a page/cell reference. Version, file and proof updates/deletes are blocked in PostgreSQL.

Schema, roles and the authorized account are separate immutable migrations. Initial private source files are imported through the authenticated operator API, not included in migrations or container layers.

## Reading the insights

- `MENTION` means a partner is mentioned; it is not a documented institutional agreement. `SIGNED` follows the cited signed source, without asserting current legal validity. A term-derived end date is explicitly labelled as calculated.
- Representation `UNKNOWN` does not mean inactive. `ACTIVE` requires a confirmation date and evidence. A year from a filename is source metadata, not an appointment date. Head of Delegation and working/focus groups are separated from technical committees.
- `COMPLETED` activities require a PIC, result, completion date and evidence. Agreement clauses, blank workplans or an uploaded file alone do not establish completed activities. Unlinked activities cannot be allocated to a national/international agreement chart; international representation-linked activities belong to the international context.
- Drafts remain labelled. Source years and unknown values are retained; upload timestamps do not fill source dates. The default roster view spans source years and exposes a source-year filter.
- Director projections exclude individual people, PICs, raw source text, record identifiers, evidence references and private file locations. Institutional partner names may appear in aggregate context.

The initial sources are an eight-page Pusarpedal agreement and the 20-sheet APMP workbook. Only its `SNSU-BSN` summary supplies SNSU memberships; other sheets are reference directories. The legacy Cooperation rows and service-linked SPARTA PKS remain source records rather than being indiscriminately counted as institutional agreements.

## API and verification

`GET /api/cooperation/summary` is the aggregate endpoint. Private endpoints are `GET/POST /api/cooperation/records`, `GET /records/{id}`, `POST /records/{id}/versions`, `GET /export`, `GET/POST /files`, and `GET /files/{id}`, all under `/api/cooperation`. Writes require the configured application Origin, JSON and `X-SatuSNSU-Request: cooperation`.

Exports use the same current-identity filters as the register, with separate Rekaman, Riwayat, Bukti and Definisi sheets. All historical versions and source hashes of selected identities remain available; source strings cannot become Excel formulas.

`COOPERATION_TEST_DATABASE_URL` enables isolated mutation/access/concurrency/export journeys only on a database prefixed `p02_test`. Existing business source data must remain unchanged. All application checks and ARM64 builds run on Oracle through the server-native release workflow. Database migration has a separate verified backup/invariant procedure; image deployment never runs migrations implicitly.
