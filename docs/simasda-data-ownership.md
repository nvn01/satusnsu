# SI-MASDA data ownership and calculation boundary

This document maps the SI-MASDA SNSU MRB and SNSU TK components observed on 24 September 2026 to the five initial Satu SNSU laboratory applications. It defines who can contribute source records and how a future directorate aggregate may be calculated. It does not treat the development portal values as approved production truth.

## Ownership rule

- A laboratory owns and submits its detailed source records.
- A laboratory head or designated validator approves that laboratory's contribution.
- The directorate combines approved contributions and approves the aggregate.
- SI-MASDA submission/export is a separate status from the internal Satu SNSU workflow.
- The five initial applications provide partial coverage. Other MRB and TK laboratories must be added before a directorate total can be described as complete.
- A laboratory application may later display a read-only directorate summary. Visibility does not make that laboratory the owner of another laboratory's records.

## Initial component-to-laboratory map

| SI-MASDA component | Directorate | Initial lab contributors | Source records in Satu SNSU | Planned aggregate | Current evidence state |
| --- | --- | --- | --- | --- | --- |
| `MRB/001` Service scopes | MRB | Panjang, Massa, Akustik dan Vibrasi | `service_scopes` | Count accredited and non-accredited scopes | Block export: SI-MASDA uses a column named `Jumlah CMC SNSU MRB`; 2024–2025 also disagree with the CMC series |
| `MRB/002` Recognized/proposed CMC | MRB | Panjang, Massa, Akustik dan Vibrasi | `cmc_capabilities` | Count `RECOGNIZED` and `PROPOSED` capabilities | Mapping supported by metadata; observed series remains non-authoritative development data |
| `MRB/003` Metrology services | MRB | Panjang, Massa, Akustik dan Vibrasi | Operational orders/items, with `metrology_service_type` | Pending | The official counting event is unclear: order, service item, certificate, or customer instrument |
| `MRB/004` Published calibration guides | MRB | Panjang, Massa, Akustik dan Vibrasi | `knowledge_publications` | Count officially published MRB guide documents | Definition is clear; SI-MASDA currently has no imported values |
| `TEK/001` Service scopes | TK | Suhu, Kimia | `service_scopes` | Count accredited and non-accredited scopes | Definition is clear; initial values and official source column are absent |
| `TEK/002` Recognized/proposed CMC | TK | Suhu, Kimia | `cmc_capabilities` | Count `RECOGNIZED` and `PROPOSED` capabilities | Mapping supported by metadata; observed series remains non-authoritative development data |
| `TEK/003` Metrology services | TK | Suhu, Kimia | Operational orders/items, with `metrology_service_type` | Pending | The official counting event is unclear: order, service item, certificate, or customer instrument |
| `TEK/004` Published guides | TK | Suhu, Kimia | `knowledge_publications` | Count officially published TK guide documents | Definition is clear; SI-MASDA currently has no imported values |
| `TEK/005` Published scientific papers | TK | Suhu, Kimia | `knowledge_publications` | Count officially published scientific papers | Definition is clear; SI-MASDA currently has no imported values |

Panjang, Massa, and Akustik dan Vibrasi are initial MRB contributors. Suhu and Kimia are initial TK contributors. This map does not imply that those five laboratories are the only laboratories within each directorate.

## Database structures

### Laboratory source records

- `service_scopes`: scope identity, service type, KAN accreditation state and dates, source reference, and internal approval state.
- `cmc_capabilities`: laboratory capability, recognition/proposal state, KCDB reference and dates, source reference, and internal approval state.
- `knowledge_publications`: guide or scientific-paper identity, directorate/laboratory ownership, official-publication evidence, and internal approval state.
- `service_order_items.metrology_service_type`: classifies operational services as measurement, calibration, proficiency testing, reference material, or other. It does not decide the aggregate count by itself.

Technical readings, methods, units, standards, uncertainty budgets, and report-result fields remain deferred until representative laboratory workbooks are available.

### SI-MASDA catalogue and provenance

- `simasda_components`: all nine component definitions, publication metadata, source statuses, portal URLs, update time, and semantic state.
- `simasda_source_datasets` and `simasda_source_dataset_rows`: the two shared annual aggregate tables and their original rows.
- `simasda_series_values`: the 31 values visible in development, marked `EXTERNAL_OBSERVED` and `is_authoritative = false`.
- `simasda_component_lab_responsibilities`: which initial labs can view and submit a component.
- `simasda_lab_contributions`: one approved lab contribution per component and year.
- `simasda_export_mappings`: versioned source, filter, aggregation basis, and approval contract for each component.
- `simasda_submissions`: export/submission attempts and the returned SI-MASDA system and walidata statuses.

## Internal approval flow

```text
DRAFT
  -> FORMAT_VALID
  -> SUBMITTED
  -> REVISION_REQUIRED, or LAB_APPROVED
  -> DIRECTORATE_APPROVED
  -> INCLUDED_IN_AGGREGATE
  -> EXPORTED_TO_SIMASDA
```

The SI-MASDA statuses `NOT_UPDATED`, `UNVERIFIED`, `VERIFIED`, and `INVALID` are stored independently. The development portal showed publicly accessible records with `UNVERIFIED` or `NOT_UPDATED` status, so these external states must not silently control internal publication.

## Decisions still required

1. Confirm the correct source and official values for `MRB/001` and `TEK/001`.
2. Define one metrology service for `MRB/003` and `TEK/003` before implementing their calculation.
3. Identify the remaining MRB and TK laboratories and onboard their responsibilities before complete directorate totals are produced.
4. Confirm the annual cut-off, revision rule, laboratory approver, directorate approver, and SI-MASDA file/API contract.
