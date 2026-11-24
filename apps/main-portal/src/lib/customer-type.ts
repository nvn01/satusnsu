import { serviceSubscopeSupported } from "./service-subscopes.ts";
import { backlogV2Metric } from "./service-backlog.ts";

export type CustomerType = "" | "external" | "internal" | "unknown";

export function readCustomerType(params: Pick<URLSearchParams, "get">): CustomerType {
  const value = params.get("customerType");
  return value === "external" || value === "internal" || value === "unknown" ? value : "";
}

export function customerTypeContext(params: Pick<URLSearchParams, "get">): Record<string, string> {
  const value = readCustomerType(params);
  return value ? { customerType: value } : {};
}

export function customerTypeSupported(source: Record<string, string | number>) {
  return ["history", "services", "sparta", "recap", "activities", "validated", "mrq"].includes(String(source.view))
    && !(source.view === "services" && ["materials", "service-standards", "service-timing", backlogV2Metric].includes(String(source.metric)))
    && !(source.view === "activities" && !["pelaksana", "penyelia", "billing"].includes(String(source.kind)))
    && !(source.view === "mrq" && source.metric === "comparison");
}

export function analysisCohortContext(source: Record<string, string | number>, context?: Record<string, string>) {
  const result: Record<string, string> = {};
  if (serviceSubscopeSupported(source)) {
    for (const key of ["subscope", "measurement"]) if (context?.[key]) result[key] = context[key];
  }
  if (customerTypeSupported(source) && context?.customerType) result.customerType = context.customerType;
  return result;
}

export function customerTypeQuery(params: URLSearchParams, value: CustomerType) {
  const next = new URLSearchParams(params);
  if (value) next.set("customerType", value); else next.delete("customerType");
  // Changing the base cohort starts a new drilldown, rather than retaining a
  // clicked customer-type point or a stale detail page from the previous one.
  for (const key of ["p", "page", "explore", "q"]) next.delete(key);
  return next;
}

export function withCustomerType(href: string, context?: Record<string, string>) {
  if (!context?.customerType) return href;
  const url = new URL(href, "https://portal.invalid");
  url.searchParams.set("customerType", context.customerType);
  return url.pathname + url.search;
}
