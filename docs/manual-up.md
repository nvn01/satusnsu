# UP manual Kimia dan Biologi

The `/services/manual-up` workspace records **individual** UP transactions whose source evidence is not covered by SPARTA. A monthly AKIP count is not transformed into individual orders. The API lives at `/api/manual-up` and requires a current main-portal session and live grants.

AKIP operators can create corrections for Kimia/Biologi; AKIP reviewers can review. Laboratory staff/executors can edit only their current laboratory membership; supervisors/heads can also review that laboratory. MRB/TK directors and the deputy read only reviewed versions within their directorate scope. A mixed-role account does not receive draft access to other laboratories.

An immutable source key identifies a record. Changes append immutable versions; writes enforce optimistic revision checks, request idempotency and serializable transactions. Reviews require a note. Matching order/certificate numbers in SPARTA or reviewed manual evidence are **reconciliation candidates**, not proof of duplication; candidates cannot be approved as additive evidence. Later SPARTA matches dynamically withhold the manual contribution without deleting its history.

`manual_up_service_facts` remains separate from SPARTA and official certificate/PNBP facts. The summary uses only reviewed, non-withdrawn records without conflicts. A correction draft retains the previous reviewed contribution. Withdrawal is another version requiring review. Registration and approval dates stay nullable and are grouped independently. Source year is a recording-year filter, not an invented event date. Billed values are not cash realization.

The Excel register export uses the same authorization and filters, preserves blank versus zero, and is limited to 5,000 records. Source URLs open only as credential-free HTTPS links and are never fetched by this module. Migration `202611020001_manual_up_register` is additive; feature rollback preserves the tables and history.
