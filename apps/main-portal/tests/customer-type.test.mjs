import test from "node:test";
import assert from "node:assert/strict";
import { analysisCohortContext, customerTypeContext, customerTypeQuery, customerTypeSupported, readCustomerType, withCustomerType } from "../src/lib/customer-type.ts";
import { directorPeriodQuery } from "../src/lib/director-period.ts";

test("customer origin keeps all as the default and never guesses unknown records", () => {
  assert.equal(readCustomerType(new URLSearchParams()), "");
  assert.deepEqual(customerTypeContext(new URLSearchParams()), {});
  for (const value of ["external", "internal", "unknown"]) {
    assert.deepEqual(customerTypeContext(new URLSearchParams({ customerType: value })), { customerType: value });
  }
  assert.equal(readCustomerType(new URLSearchParams({ customerType: "invalid" })), "");
});

test("changing origin preserves year, lab, subscope and chart while resetting stale drilldown", () => {
  const old = new URLSearchParams({ year: "2025,2026", lab: "massa", subscope: "gaya-torsi", measurement: "torsi", directorate: "mrb", chart: "history-quarter-issued", explore: "old cohort", p: "8", q: "old customer" });
  const next = customerTypeQuery(old, "internal");
  assert.equal(next.get("customerType"), "internal");
  for (const key of ["year", "lab", "subscope", "measurement", "directorate", "chart"]) assert.equal(next.get(key), old.get(key));
  for (const key of ["explore", "p", "q"]) assert.equal(next.has(key), false);
  assert.equal(old.get("p"), "8");
  assert.equal(customerTypeQuery(next, "").has("customerType"), false);
  assert.equal(directorPeriodQuery(next, "2024").get("customerType"), "internal");
});

test("detail links preserve origin and source aggregates without row classifications stay unsupported", () => {
  assert.equal(withCustomerType("/services/certificates?chart=history-quarters&year=2026", { customerType: "external" }), "/services/certificates?chart=history-quarters&year=2026&customerType=external");
  assert.equal(customerTypeSupported({ view: "history" }), true);
  assert.equal(customerTypeSupported({ view: "services" }), true);
  assert.equal(customerTypeSupported({ view: "mrb", metric: "certificates" }), false);
  assert.equal(customerTypeSupported({ view: "survey" }), false);
  assert.equal(customerTypeSupported({ view: "services", metric: "materials" }), false);
  assert.equal(customerTypeSupported({ view: "mrq", metric: "comparison" }), false);
  assert.equal(customerTypeSupported({ view: "activities", kind: "revisi" }), false);
});

test("lab taxonomy and customer cohort travel independently to supported source grains", () => {
  const context = { customerType: "unknown", subscope: "gaya-torsi", measurement: "torsi" };
  assert.deepEqual(analysisCohortContext({ view: "history" }, context), context);
  assert.deepEqual(analysisCohortContext({ view: "services" }, context), context);
  assert.deepEqual(analysisCohortContext({ view: "sparta" }, context), { customerType: "unknown" });
  assert.deepEqual(analysisCohortContext({ view: "mrb" }, context), {});
});
