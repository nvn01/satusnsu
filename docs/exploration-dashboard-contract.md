# Cross-laboratory exploration and Rekap2

The main portal provides separate SNSU, MRQ, service exploration and customer
recap views. All new APIs require an active main-portal grant. The lab-massa API
does not register these cross-laboratory, table or export routes (404).
A lab-massa session cannot authenticate the main
portal (401). The portal exploration handler also enforces application scope.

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
