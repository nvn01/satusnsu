# Selected report composer

`/reports` lets MRB/TK directors and the deputy choose one year (or all source years), authorized directorate/laboratory, optional canonical subscope/measurement, and up to eight report submenus. The old full-report downloads remain available separately. Operational accounts do not gain director analytics or document access through this page.

The catalogue is `GET /api/reports/composer`; the actual combined Excel export is `GET /api/reports/composer/export`. Export requests accept fixed submenu IDs, not arbitrary source queries. Scope can narrow existing access only. Laboratory/subscope filters are disabled or rejected for sources that do not support them; an unsupported filter is never silently ignored. PNBP follows its separately validated MRB/TK/combined source scope, while budget and maintenance reporting remain MRB-only.

The workbook contains a report index with source, date basis, observed date range and explicit cutoff, followed by each selected source's forming rows, source identities and diagram values. Compatible diagrams are editable native Excel charts. Special portal-only shapes retain a table of their values with an explanatory note. Quarter coverage keeps known zero distinct from an unavailable value and preserves partial/missing states. Sections with different cohorts are not summed into a single total. The workbook is a download-time value snapshot, not a replacement institutional source or a new official publication.

Exports share the existing one-at-a-time report slot and a targeted90second response deadline. Requests are bounded to eight menus,50,000forming rows,1.5million cells and32MiB output. An oversized selection returns a narrowing instruction rather than a truncated report. No source data, permissions or institutional files are mutated.

Acceptance includes real director/deputy browser selection and download; actual XLSX source-row counts, scope/year, native charts, raw numeric zero versus blank quarter cells; unsupported-filter/unknown-menu rejection; and operational/foreign-directorate denial. Unit and integration tests are run in the approved server/CI environment rather than on the laptop.
