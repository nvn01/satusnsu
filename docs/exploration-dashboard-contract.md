# Cross-laboratory exploration and Rekap2

The main dashboard presents a curated MRB summary: personnel, PNBP/IKU,
scientific capability, certificate history, current-year certificate activity
and service queues. Detailed analyses are grouped by sidebar menu; each chart
opens its own data table. The Satu SNSU brand links back to the dashboard.
All new APIs require an active main-portal grant. The lab-massa API
does not register these cross-laboratory, table or export routes (404).
A lab-massa session cannot authenticate the main
portal (401). The portal exploration handler also enforces application scope.

Detail tables open all available source years. Year selection uses the existing
table facets (`Tahun` or `Tahun Sumber`), alongside dates, chart-point selection
and other filters; no separate year dropdown or hidden URL-year restriction is
applied. Reset restores the complete opened laboratory/snapshot source. Root
chart clicks open general details without preselecting a point or year.

The PNBP overview contains the MRB annual and monthly reports. Monthly figures
sum all five MRB laboratories. The laboratory overview starts with all five MRB
labs and offers the same twelve shared indicators for each selected lab.
Massa-only MRQ analyses are available under the Massa laboratory's additional
source links, with their fixed Massa cohort. General certificate, operations,
customer and PNBP menus contain no dedicated Massa section. Dashboard shortcuts
to MRQ details resolve to Laboratorium / Massa. Billing is not presented as
reconciled cash receipts.

## Visible laboratory and quarterly insights (2026-11-01)

Services → Laboratories starts with the authorized laboratory selector, then
optional subscope and measurement choices. Canonical service summaries and
monthly request/certificate observations follow the same selection. Service and
certificate-history details/exports retain that context; fixed snapshots that
cannot honor it are omitted under a selection. These order-derived insights do
not belong to the executive Sistu management recap.

Both director and deputy certificate pages show a primary calendar-quarter
chart. MRB `/services/certificates` aliases the existing
`/services/certificate-issued` destination. Counts use unique certificates by
authorization date and keep years separate. Snapshot coverage and the last
observed authorization are separate evidence. An empty period is not a reported
zero without a known source boundary covering that period.

MRB and deputy Financial → PNBP include a quarterly reported-PNBP chart sourced
from individual `PNBP Per Lab` MRB monthly cells, with forming-cell provenance
and a coverage sheet in XLSX exports. Numeric zero remains zero; absent cells
and literal dash tokens are unavailable. Known partial sums remain labelled
partial. The current source is through6August2026; the insight neither divides
annual targets by four nor substitutes SPARTA billing. Deputy all-SNSU context
explicitly identifies this as MRB reporting; TK selection displays unavailable
without loading MRB values or widening TK director access.

## MRB mentor corrections (2026-10-08)

CRM means Certified Reference Material. Mentor confirmation states MRB,
including Biologi, has not started CRM; its menu remains unavailable. Customer
analytics belong to Pelanggan & instansi. The main dashboard province map counts
2026 calibration requests across MRB, not unique customers. Unknown addresses
remain in the forming table, never plotted as a province or included in a top-10
limit on the map. The map joins the dashboard readiness barrier.

`/api/table-view?view=deadlines&kind=target_selesai&year=0` reads linked canonical
target-change events, including requests without published certificates. It
preserves old/new dates, signed day differences, original reasons, request IDs
and source event identity. Certificates are aggregated before joining to avoid
event multiplication. Filters use event year/date and laboratory. Each row is
one event; affected requests and distinct orders per lab are separate metrics.
Missing dates/reasons remain explicit. Comparisons to the last linked published
certificate do not establish cause or the official SLA; changes after that
authorization are separately classified. Target-receipt history is a separate
kind, with no certificate lateness comparison inferred from arrival targets.

Certificate Accuracy offers a lab breakdown of dated revision activity linked
to 2026 certificates. Raw workbook revision history remains a separate MRB
cohort and is hidden when a specific lab is selected; neither is an official
accuracy percentage.

The Bu Dyah recap retains its original report sheets and adds Layanan SPARTA,
Sertifikat SPARTA, Pelanggan SPARTA, Aktivitas Layanan, Tracking Tenggat, forming
source appendices and a 28-menu Cakupan Menu inventory. These use the same table
adapters as the menu details. July customer rows remain separate from September
published facts. General request/history/deadline sections cover all source
years; SPARTA certificate and validated activity sections retain their 2026
cohort. MRQ-specific Massa charts still have their individual table exports on
the lab page and are identified as separately exported in the inventory.
Deputy report formatting and executive menu content are outside this change.

## Certificate customer recap

`GET /api/analytics/certificate-recap?snapshot=july|latest&year=2021..2026&field=...`
uses external customer code `E`. Year follows the `S.21`–`S.26` certificate-number
prefix, as the supplied workbook does. The July mode reads the original Olahan
rows from the workbook checksum, not a mixture of July names and September
corrections. Latest mode reads the published certificate facts. Unknown customer
codes are disclosed and excluded, never assumed external.

The four Rekap2 families are government/PTN service usage, annual certificate
frequency per customer, annual billed contribution per customer, and per-
certificate billed-price ranges. Government selection includes the 46 named
workbook agencies and other rows classified PP, PD or TN. Customer identity is
the case-insensitive source name within year and scope, retaining whitespace
and distinct work units. Counts across laboratories or years are not additive
unique customers. Repeat customers have at least two certificates within the
selected year and laboratory. Top-ten concentration is the sum of the ten
largest customer billed amounts divided by the cohort billed amount.

Amounts are certificate billing, **not reconciled PNBP receipts**. Customer
contribution bins require positive amounts. Per-certificate bins include zero
and disclose missing values. No scientific measurement results, satisfaction
scores or fiscal targets are inferred from these fields.

`GET /api/table-view?view=recap&year=0` accepts all 2021–2026 source years.
Customer aggregates retain one source name per year and laboratory scope; the
same name in two years is two annual rows. Certificate-level recap tables also
offer a `Tahun` facet from the certificate-number source year, including rows
without dates. Applying or clearing that facet does not change the annual grain
or snapshot, and does not synthesize dates for annual aggregates.

`GET /api/analytics/certificate-recap/export?snapshot=...` exports the complete
four-block `Rekap2` layout for all labs and 2021–2026, rather than silently
applying dashboard year/lab filters. That fixed scope is shown beside the
download action; year/field arguments are rejected. The workbook has typed
numeric cells, native formulas, a native annual chart, forming certificate
`Data`, derived annual `Pelanggan`, and source/definition notes. Source customer
names are stored as strings, never Excel formulas. The unit-work column covers
2020–2026 as the original `LEFT(certificate,3)="S.2"` formula does.

The source's 2021 cells AE9, AK9 and AK14 use `>5000001`, leaving Rp5,000,001 out
of an intended positive amount partition. The implementation uses `>5000000`
throughout. Source Kimia frequency and contribution labels are also aligned
with their formula thresholds. These differences are explicit in the exported
definitions; source workbooks are never overwritten.

The original workbook name at source row 20986 contains trailing whitespace
that the earlier workbook import trimmed. The audited source-only restoration
in `database/imports/20261003_rekap2_original_name.sql` recovers that literal
value so July UNIQUE/name frequency reproduces the original workbook. Published
certificate facts, accounts and grants are preserved. Latest mode continues to
use its published normalized names, with its own explicitly selected snapshot.

## Service exploration

The rejection/cancellation reader (`view=services&metric=request-outcomes`)
uses canonical registration identities and registration years. Massa customer
origin uses the same `sparta_pelanggan_aktif` classification as Customers:
recorded certificate relation first, then an explicit registration internal
flag, otherwise unknown. Both the population filter and the table/export
filter use that classification. Other laboratories retain their existing
order-prefix rule. Source status code 14 means cancellation by the laboratory;
literal source status remains separately inspectable.

The publication extraction profile retains `kalibrasi.catatan_tambahan` as
literal evidence. The active publication's bound registration supplies
`Catatan sumber` in details and exports. General notes are never classified
as rejection reasons or parsed into decision dates/actors. Older immutable
batches without this column remain valid and show no note; filling notes
requires a newly inspected candidate and an explicit Admin Data publication,
not an in-place edit. The richer extraction has a different profile checksum,
so a byte-identical backup does not reuse an older incomplete raw batch.

Confirmation dates are not decision dates. Missing reasons, event dates,
actors and official source cutoff remain unknown. Status/reason charts,
forming records and CSV/Excel share the same filtered registration cohort.

`GET /api/analytics/services?year=0|2017..2026&field=...` uses one registration per
durable request ID, excluding source-deleted requests. Calibration and reference
material years use registration dates. UP and training use their supplied years
when dates are unavailable; no synthetic January dates are assigned. Training
requests in the present source cover 2018, not 2026. Portfolio counts are neither
unique participants nor issued certificates. UP material names come from request
text; the 159 unverified parameter-detail parent relations are not joined.
The request name text can contain a scheme name, especially in UP. It is labeled
as source request text and is not used to claim unique owners or participants.

Queue metrics include only calibration analytical status `diproses`, within the
selected registration-year cohort. Cancelled/rejected requests are excluded.
Age uses the last observed workflow date in the source. The dump's true cutoff
is unknown; queue counts must not be presented as today's live backlog.

Measurement durations use valid start/end date pairs in calendar days, including
same-day zero. Lab medians show the observation count. They do not measure an
official SLA or complete turnaround time. Forming rows include both dates.

Reference-material product charts use only details with matched parent requests
that are not source-deleted. Unlinked details remain excluded and disclosed.
Their quantity and subtotal are preserved in the table. Subtotals include the
shown source statuses and are not presented as completed revenue or cash.

## Tables, exports and lab dimensions

`/api/table-view?view=recap|services&metric=...` and existing CSV/XLSX/PNG exports
share source selection, filters, selected row IDs and chart presentation. Annual
customer tiers are formed before table filters and include certificate-number
lists. Date filters are disabled for annual customer aggregates. Certificate
and request tables retain actual dates and nullable amounts. Ranking limits
and tier order are preserved in native Excel charts; Data retains all rows.

Migration `202610030003_correct_pr_directorate` corrects Fotometri/Radiometri to
SNSU TK using both Olahan.Direktorat and the MRB workbook's PNBP Per Lab headers.
The earlier roster established laboratory identities but did not establish
directorate membership. Existing applied migrations remain immutable.
# Unified dashboard and MRB reporting contract (4 October 2026)

The portal renders all existing SNSU, MRQ, service, and Rekap2 analyses on one
continuous dashboard. The former four analysis tabs no longer control visibility.
The MRB reporting graphs use the indicator definitions and visual families in
`REKAP CAPAIAN SNSU MRB_awal.xlsx`; rearranging the complete page into its
`DASHBOARD N` layout remains a later design step.

`GET /api/analytics/mrb-performance` reads applied source batches from cloud
PostgreSQL, selected by checksum. M/L/AV/IR certificates use native SPARTA SQL
registrations in `permohonan_layanan` linked to their original `baris_impor`.
The remaining reporting indicators use the supplementary Excel reporting batch;
being stored in PostgreSQL does not establish SPARTA as their upstream source.
Every plot and table states its origin. No workbook is opened at runtime.
Its 19 plots cover personnel, education, gender, functional positions,
CMC stock/profile, reported certificates, PNBP target/actual/monthly values,
individual IKU achievement, papers, development, recalibration, guidelines,
ILC, training, SNI involvement, maintenance status, and estimated maintenance
costs. Each plot exposes its definition and source coverage. Columns, grouped
columns, stacked columns, lines, pie, heatmap, target bullets, and cost dots
serve different questions rather than substituting one generic chart type.

The Maintenance overview uses the shared InsightWidget cards and Lihat data
footers for job counts by status, known estimates by status, estimate contributors
and annual totals. All four follow the selected reporting year; Semua tahun
shows the available annual cohorts together. Status/group bars retain scoped
detail links, and annual bars select a year. Known estimates, explicit zero and
unfilled values remain distinct in the common record/detail/export workflow.

`view=mrb&metric=<plot id>` integrates source observations into the existing
table, column-filter, selection, CSV, and XLSX workflow. Aggregate rows carry a
numeric weight; a six-row team table must never count as six people. The source
database row ID and original worksheet coordinate remain available. Missing
numbers remain null, including unreached monthly periods and 2026 IKU actuals.
Line exports preserve gaps in both sheet values and native chart caches.
SDM tables explicitly distinguish the reported people total from the number of
aggregate rows; no named employee roster can be reconstructed from those counts.
Native certificate tables contain one source row per certificate; Biologi keeps
its supplementary aggregate and source label. Date filters exclude that undated
aggregate instead of inventing an authorization date.

SPARTA 2026 chart clicks now initialize the same editable `filters` map used by
the table panel (`Bulan`, `Bidang`, customer/instrument/status/duration/target/
survey facets). The source is the complete authorized 2026 cohort. Empty months
remain selectable. Clearing filters restores the cohort; filtered/selected
exports follow the visible filters, while the full export includes the cohort.
Both old and new charts already share `/api/table-view` and its export endpoint;
this change removes hidden source predicates from the SPARTA chart UI, not routes.

`GET /api/analytics/mrb-performance/export?workbook=mrb|certificates|all`
uses the existing exploration authorization. `mrb` contains 24 populated sheets
in Bu Dyah's topic order, with 24 editable native charts and the full individual
MRB certificate appendix. Numeric summary tables use light green section bars,
peach data cells and thin black borders; narrative registers use warm neutral
fills and the same thin grid. `Rekap Rincian Sertifikat` separates each source
year's month grid from a full-width target/timeliness table with the same lab
rows. Entirely unfilled target/timeliness blocks use one source-coverage note.
Integer counts use `#,##0`, years and ordinals use `0`, and fractional values
use `#,##0.00`; optional decimal places must not leave trailing separators in
Excel. Source percentage points are exported as typed ratios with one decimal
percentage display; missing periods stay blank. Numeric precision does not
increase row height. No sheet
uses freeze or split panes, and `Baris Rekap MRB` is omitted. Titles begin at B2.
`certificates` contains the eight analysis sheets of
`2020_sd_2026_Analisis_rekap_Sertifikat_Jul31_min.xlsx` plus its database source
appendix. `all` downloads both in one ZIP. Formatting assets are scrubbed: no
embedded source records, pictures,
pivot results, external workbook links or cached numbers. There is no import or
source workbook read at request time.

MRB source-coordinate tables are populated from all available reporting rows in
PostgreSQL. Certificate M/L/AV/IR values retain the dashboard's native SQL grain;
Biologi remains supplementary reporting. `Olahan` contains all curated database
certificates, including internal, external and unknown-category records; summary
tables retain the reference's explicit E/external criteria and year ranges.
Customer tables are regenerated without the old fixed row limit. A `Sumber
Database` sheet retains all fact/source fields and provenance for follow-up.
MRB additionally includes fresh chart matrices, database row/cell evidence and
notes for unavailable inputs. Native chart/formula caches are calculated before
download. Blank inputs stay blank. Unsupported/corrupt MRB formulas yield a
blank output with a coordinate note and the original expression in source rows.

`Ringkasan` contains six editable charts: the four SDM comparisons, reported
PNBP target/achievement, and annual certificates by laboratory. These reuse the
same database chart matrices as their topic sheets. The summary PNBP axis uses
Rp billions while the underlying values retain their full rupiah precision.
The worksheet directory follows the three chart rows without overlapping them.

Known corrections: education totals use D5:G10 (40); the inappropriate average
of unlike IKU quantities is omitted; customer empty-filter counts become zero;
the >5,000,001 gap becomes >5,000,000; kimia criteria use the metkim source key.
Image-only content and the unimported LK KAN roster remain unavailable rather
than copying stale reference data. The reference label PNBP in certificate
analysis describes indicative billing, not proof of received cash.

Dashboard chart previews open general details; point selection is available
inside details. Comparison categories stay visible with unselected points grey.
Reset removes highlights immediately and retains the comparison graph until the
unfiltered response commits; pagination cannot replace that graph with a subset.

Important reconciliation limits:

- SDM team/education detail totals 40; its manual education summary totals 42.
  The detail drives the plots. The functional-position detail totals 37 and has
  different coverage. No inferred employee roster or unassigned-person count.
- CMC J5:K13 is the internal reporting source; external chart links and the empty
  2026 pivot cache are excluded. Grouped columns compare separate laboratories,
  with 2025 and 2026 as series. CMC presentation choices omit lines joining lab
  categories. Stock is distinguished from new submissions and directorate scope.
- Native SQL certificate counts match the reported M/L/AV/IR series, including
  Panjang 2021 = 252. Published `fakta_sertifikat` retains its separate curated
  coverage (Panjang 2021 = 250); its existing charts are unchanged.
  Biologi 2025 reports 39 certificates in Excel, while the SQL snapshot has 40
  UP registrations without populated certificate files. UP registrations are
  not treated as issued certificates. The reporting definition and cutoff need
  source-owner confirmation. Biologi 2023/2024 registrations total 17/25, matching
  the reporting totals, but that alone does not prove the issuance definition.
- PNBP is reported revenue, distinguished from SPARTA indicative billing. Its
  2026 actual is partial per 6 August. Imported arithmetic/internal references/SUM
  are evaluated by a bounded allowlist parser; unsupported expressions, cycles,
  external references, and division by zero yield no numeric result.
- Paper entries are not all publications; development topics are not proof of
  launched services; completed maintenance does not imply paid spending.
- Empty QMS, Peer Review, TAT, Backlog, SKM, accuracy, Financial, Grant and
  procurement sources are disclosed. Existing SPARTA flow analysis remains
  separately labeled on the same dashboard.

## MRB analysis navigation

The main portal reports MRB only. The root dashboard presents 17 selected
diagrams and four KPI cards; detailed analyses remain in the sidebar menus.
Repeated customer, instrument, geographic and billing presentations are omitted
from the root rather than repeating the same insight in multiple sections.
Sidebar menus open an overview with related diagram cards grouped by data
source. SDM and training are separate groups. Menu cards use two or three
columns with bounded plot sizes; single charts do not automatically span the
page. Dense matrices, maps and indicator bullets retain the width they need.
PNBP contains the two MRB report charts and a direct link to the existing
Massa billing detail. The old billing chart detail routes remain available.
A card or its `Lihat data` action opens
that diagram's detail route (`?chart=<id>`), with source controls and forming
rows. Point selection happens only in detail, preserves the full comparison
chart, and filters its forming table. Root dashboard chart shortcuts continue
to open general diagram detail while retaining their laboratory/directorate
cohort. They do not preselect a year or point. Dated detail sources load every
available source year (`year=0`); legacy detail `year` query parameters do not
add a hidden restriction. Year selection uses the existing table's `Tahun` or
`Tahun Sumber` facet, alongside date controls and point selection. There is no
separate year selector above the diagrams. Reset clears that year facet too.
The filter toolbar has a 22 px gap before the table on desktop and mobile.
The Satu SNSU logo links to the root dashboard and closes the mobile drawer.
Laboratory entry opens the combined MRB diagrams immediately. Its six scope
buttons select all labs or one of the five laboratories, preserving scope in
the URL and each diagram's detail. Every individual lab uses the same source
and indicator catalogue; unavailable records have an explicit empty state.
The combined view adds the inter-lab request comparison. Shared request
locations (`view=services&metric=locations`) expose province mapping and insitu
flags, using the existing MRB/lab/year authorization and selection. Province
mapping uses source addresses; unknown addresses remain unassigned, and a null
insitu flag remains unknown. Only calibration requests enter this table.
Massa-specific MRQ sub-scope classification is kept out of shared indicators.
The shared portal frame stays mounted during menu navigation
to retain sidebar scroll position and expanded groups.

The brand is fixed above the scrollable navigation list. Menu groups start
collapsed, with the current route's group open; explicit toggles and navigation
scroll stay in the mounted shell. Dropdown height/chevrons animate, and submenu
selection uses a filled row and left accent without circular markers. The thin
scrollbar is visible while hovering, focusing or scrolling the menu.

Root sections use one centered blue tab and bordered section style. Initial
dashboard rendering shows ordered skeleton sections until the four existing
source requests settle, including errors, then reveals the results together.
Client navigation shows a pending indicator; uncached route rendering has a
skeleton fallback. Table/point refreshes keep their existing in-place behavior.
Account and Excel recap menus close on outside pointer interaction, focus moving
outside, or Escape. Escape returns focus to the menu trigger. On narrow panels,
the Excel trigger sits below the heading and its popover aligns to the left,
bounded by the panel width. Desktop dashboard
PNBP uses a wider plot proportion; mobile retains the compact chart. IKU heading
ordinals are hidden in the display while original source labels and filters stay
intact.

The source catalogue is `apps/main-portal/src/lib/analysis-pages.ts`. Dedicated
pages reuse `/api/table-view` and its exports with `directorate=mrb`. This is a
reporting cohort and does not replace the authenticated application's lab grant.
Omitting the parameter now selects the authenticated director's own cohort;
only the deputy defaults to combined SNSU. The
cohort also applies to facets, full exports and source statistics. Raw workbook
events require a matched request/detail source ID or an order whose requests all
belong to MRB; ambiguous and unassigned events are excluded from MRB reporting.

`presentation` changes only the diagram shape. Choices preserve series grain
and distinguish missing values from zero. Choices are derived before additional
point/search/date/row selections, retaining laboratory/directorate source limits.
Changing shape does not change forming rows, metrics or export scope.
The shape control uses an icon list with a selected checkmark, keyboard arrows,
Home/End, Escape and outside-click dismissal. It shares a responsive row with
filter insight cards rather than reserving a separate full-width row.

The five requested PK indicators remain distinct from the six imported Renstra
indicators. Official submission/new-service/SLA/PK targets still need owner
confirmation. Budget displays reported PNBP pagu/usage, not all directorate
spending. Pending source topics have an explicit unavailable state.

Narrative papers/guidelines can use the existing `KnowledgePublication`
(`publikasi_pengetahuan`) model: type, title, lab/directorate, authors, progress,
status, dates, DOI, URL and linked document. Current diagrams retain audited
imported forming rows; no schema change or unvalidated publication import is
part of this navigation release.

Excel exports have no frozen or split panes. The MRB workbook omits the raw
`Baris Rekap MRB` cell appendix, retains individual certificate records, and
uses narrower month/laboratory columns with wrapped narrative descriptions.

## Executive profiles

The main portal authenticates each request against its active application grant
and returns `role`/`profile` with the account. `snsu_deputy` reads combined SNSU
or narrows to MRB/TK; `snsu_mrb_director` and legacy `director_viewer` default to
MRB; `snsu_tk_director`/`snsu_tk_viewer` default to TK. Query parameters can
narrow this access but cannot widen it. Invalid cohorts/labs return 400 and
cross-directorate requests return 403. The same policy applies to source JSON,
forming rows, facets, POST table state and full exports. TK does not read the
MRB supplemental workbook or Massa-only MRQ sources. Laboratory application
grants remain separate from a main-portal grant.

The deputy's menu focuses on directorate comparison, certificates and completion,
laboratories, requests and snapshot queues, UP/reference materials, customers,
indicative billing and reporting coverage. TK uses the available service/customer
menu without deputy comparison or MRB-only HR, IKU, budget, CMC or research
topics. No missing TK workbook values are copied from MRB or populated with
synthetic values. The profile catalogue is `executive-pages.ts`. Authentication
gates the shell and content before mounting profile-specific source requests.

`GET /api/analytics/executive?year=2026&directorate=` combines one snapshot of
published certificates and imported requests in a single response. Certificate
counts use authorization dates. Unique external customers use trimmed,
case-insensitive owner names and are deduplicated across directorates. Billing
is source certificate billing, not reconciled PNBP. Requests use registration
year, falling back to source year; queues mean source `diproses` for that year,
not real-time backlog. The observed certificate date and request reference date
are displayed separately. Unmapped certificates are visible only in the combined
view and remain separate from the two known directorates. All chart panels
appear together after the summary resolves; later months remain unavailable.

`GET /api/analytics/executive/export` preserves the supplied certificate report's
Olahan, Rekap1–4, Rekap7, Catatan and LK KAN layout, formulas and six native
charts. The numbered gaps are not reconstructed. Ringkasan adds two editable
charts with authorization-year/month counts, and Alur Layanan aggregates
requests. Sumber Database and Sumber Permohonan retain the scoped forming IDs
and records. LK KAN remains explicitly unavailable because its reference rows
were not imported. The twelve-sheet export applies the green/peach numeric and
warm-neutral narrative theme, thin black borders, integer/year-specific formats,
typed formula caches, blank unavailable periods and no frozen/split panes.

Migration `202610080001_executive_portal_roles` creates the two executive
application grants and assigns the existing named MRB/TK viewers appropriate
cohorts. New local accounts begin without a password hash. The backend's
`provision-portal-user` CLI accepts credentials through standard input, verifies
the expected account and role, and sets a salted Argon2id hash only when none
exists. It never prints passwords/hashes and refuses to overwrite an established
credential. Account provisioning does not add access to laboratory applications.

## Imported survey answers

`view=survey&metric=responses` reads the latest applied SPARTA
`tb_umpanbalik` import. A response is assigned to a laboratory only when its
complete `attr_noorder` value contains a registration number plus an E-/I-order
number, and that pair matches exactly one active calibration request globally.
The registration number is `nomor_registrasi` / source `attr_urut`, not the
request primary ID. Ambiguous pairs, duplicated survey IDs and unlinked surveys
are excluded before applying the authorized directorate and laboratory scope.
Each row is one response, with original P1–P19 codes available in its details
and export. Respondents are not deduplicated into unique customers.

`metric=answers&form=p9|p10|p19` has one row per response/question in the selected
recorded pattern. A populated P11–P19 identifies the 19-column pattern; otherwise
a populated P10 identifies the ten-column pattern, followed by the nine-column
pattern when P1–P9 has answers. Entirely empty records remain unclassified.
This is observed column availability, not an invented official form version or
a year-based changeover rule. Empty/unexpected values stay explicit. Filters
cover question, recorded value, order type, lab, year and pattern; dates use the
survey date. Saved `metric=answers` links retain the original P1–P9 cross-pattern
query but it is no longer an overview comparison. Counts distinguish isian,
unique orders and individual answers.

The imported question registry has ten descriptions, no form-version key,
and no value-to-answer dictionary. Its ordering differs from the current
public SPARTA SKM presentation. Consequently these analyses retain P-codes and
raw values rather than asserting satisfaction labels, named current survey
aspects or an official MRB IKM. `tb_survey_responden.kepuasan_layanan` contains
explicit satisfaction labels but no reliable lab/order/directorate relation;
its SNSU-wide answers must not be presented as MRB responses. The existing
certificate-export survey-date indicator retains its separate 2026 cohort.

MRB recap exports add Survei SPARTA and Sumber Survei using these same scoped
table adapters. Personal contact fields and free-text feedback are not selected.

`metric=comments|topics` is a separate feedback view of `attr_kritiksaran`.
It applies the same global survey-ID and registration/order uniqueness checks
before directorate, year and lab scope. Contact fields are not selected.
Each source comment remains available with survey date, order, lab and source
ID. Empty markers are excluded. Identical normalized comments on the same
directorate/lab/order/year count once in charts; comments on different orders
remain distinct. These are feedback items, not unique customers.

Topics are dashboard-authored coding of the 36 distinct 2026 MRB texts reviewed
on 10 October 2026. Exact normalized-text hashes select the reviewed labels;
new texts stay `Belum dikelompokkan` until reviewed. One comment may address
several topics, so topic bars must not be summed as a customer count. Filters
and Excel chart formulas count the same distinct feedback identities while
retaining all forming source rows. No sentiment or satisfaction score is inferred.

The satisfaction overview shows 2026 topics, survey-response counts by lab and
up to five original comment excerpts. Excerpts reserve space for specific
topics and one general example and omit repeated text only in the preview.
The linked detail keeps every source comment in newest-date order. Historical
response counts remain visible; raw answer patterns and certificate-export
survey-date completeness remain accessible under `Rincian survei` and saved
detail links. Front widgets have no data-note disclosures or period picker.

## Period and deadline presentation

Annual MRB menus show a `Rekap 2026` group directly above historical insights.
There is no period selector in overview or detail. Recap links carry `year=2026`;
historical links retain all source years. Detail filters, statistics and exports
use the linked cohort. Existing fixed-2026 cards appear once in the recap.
UP respects the requested year instead of forcing all years.
Its year chart shows recorded years only; years absent from the imported MRB
source are not presented as zero registrations.
Stock snapshots without dates and fixed certificate-export/validated-activity
cohorts retain their explicit source periods. Pending data is not filled with
estimated current-year values. `tableData.period` reports basis and recorded
date range before row filters; it does not assert complete live YTD coverage.
Chart units identify counts of tools, events, responses or certificates.
In the portal, display the source year or range as a short chart-title suffix
(for example, `Sertifikat yang dilaporkan MRB · 2021–2025`). Do not add a period,
date-basis or coverage paragraph under the title, or extra period controls.
Overview, detail and PNG titles use the same period metadata; detail data-note
disclosures remain available.

`view=deadlines&direction=postponed` includes only complete old/new target pairs
where the new target is later. One row remains one event, unlike `view=delays`
which is one tool whose last linked authorization exceeds its latest stored
target. Related executor/supervisor names are aggregated per request before
joining, preserving event grain. They are source activity participants, not
identified target editors, current owners or evidence of responsibility for
delay. The source has no target-editor name. MRB reports include separate survey
patterns, postponed-target charts and a Rekap 2026 SPARTA sheet using the same
adapters. Front widgets omit data-note disclosures; detail retains them.

## Deputy reporting years

The Deputy dashboard and analytical menu pages default to 2026. One compact
upper-right year control accepts one year, multiple explicit years, or all
recorded years. MRB retains its existing single-year control. Changing year
does not create a second current/historical copy of the same widget.

Navigation uses `year=2023,2026`; table adapters normalize that to `year=0` plus
`years=2023,2026` before source selection. Source-year filtering precedes chart
aggregation and is retained in detail tables and their Excel/CSV exports.
Customer tiers retain their certificate-number year; unique customers in the
executive summary are deduplicated across the selected years and directorates.
`/api/analytics/executive?years=2023,2026` returns the selected union and separate
yearly comparisons, with actual available source years. Non-consecutive choices
exclude intervening years. Existing scalar-year API consumers retain their
original response. Future months and missing amounts remain unavailable.

Annual comparisons use grouped columns, calendar-month lines or compact
matrices as category/year counts grow, within the shared InsightWidget shell.
Fixed source status/ratio contracts remain explicit. Sistu dated observations,
evidence and work follow source-year selection; undated stock and agreement
inventories retain their stated coverage. The full Pak Kris workbook action is
explicitly labelled as a complete all-year report; detail exports follow the
active selection.

When all years are selected, requests without a registration/source year appear
as `Tahun belum tercatat` in the comparison. Missing dates are kept in a separate
`Bulan belum tercatat` calendar category when applicable. Explicit year choices
exclude undated years; no date or year is inferred. Comparison facets include
zero calendar months and selected years without records so a zero chart cell
opens an empty detail cohort. Excel series use the same count, weight, currency
and remainder rules as the source-backed chart.

