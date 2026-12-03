"use client";
import Link from "./PortalRouting";
import type { ReactNode } from "react";
import { pagesForProfile, type Directorate } from "../lib/executive-pages";
import { usePortalAccount } from "./PortalAccount";
import AnalysisDetail from "./AnalysisDetail";
import AnalysisOverview from "./AnalysisOverview";
import RequestOutcomes from "./RequestOutcomes";
import { REQUEST_OUTCOME_CHART } from "../lib/request-outcomes";
import ExecutiveDashboard from "./ExecutiveDashboard";
import DirectorCmcPage from "./DirectorCmcPage";
import FeedbackFollowup from "./FeedbackFollowup";
import SistuWorkspace from "./SistuWorkspace";
import SistuInsights from "./SistuInsights";
import SistuCmcRedirect from "./SistuCmcRedirect";
import CooperationWorkspace from "./CooperationWorkspace";
import CooperationInsights from "./CooperationInsights";
import ManualUpWorkspace from "./ManualUpWorkspace";
import ServiceSubscopes from "./ServiceSubscopes";
import CustomerCmcCoverage from "./CustomerCmcCoverage";
import DirectorAnalysisFrame from "./DirectorAnalysisFrame";
import { directorYear } from "../lib/director-period";
import { analysisPath, analysisRoutePage } from "../lib/analysis-pages";
import { serviceAnalysisContext, serviceSubscopePage, serviceSubscopeSupported } from "../lib/service-subscopes";
import { customerTypeContext } from "../lib/customer-type";
import { backlogV2Metric } from "../lib/service-backlog";
import QuickCustomerFilter from "./QuickCustomerFilter";
import RecalibrationCalendar from "./RecalibrationCalendar";
import { useSearchParams } from "./PortalRouting";
import styles from "./analysis-detail.module.css";

export default function RoleAnalysisPage({ section, slug, initial }: { section: string; slug: string; initial: { chart: string; lab: string; year: string; snapshot: string; directorate: string; form?: string; explore?: string; cmc?: string; feedback?: string; status?: string; q?: string; p?: string } }) {
  const { user } = usePortalAccount();
  const params = useSearchParams();
  if (!user) return null;
  const scope: Directorate = user.profile === "tk" ? "tk" : user.profile === "mrb" || user.profile === "service" ? "mrb" : user.profile === "lab" ? "" : initial.directorate === "mrb" || initial.directorate === "tk" ? initial.directorate : "";
  const availablePage = analysisRoutePage(pagesForProfile(user.profile, scope), section, slug);
  const quickCustomerFilter = section === "services" && ["laboratories", "certificate-issued", "certificates", "customers"].includes(slug);
  const page = availablePage && quickCustomerFilter && slug !== "laboratories" ? { ...availablePage, labFilter: true } : availablePage;
  if (!page) return <section className={styles.page}><h2>Halaman tidak tersedia untuk akun ini</h2><Link href="/">Kembali ke dashboard</Link></section>;
  if (section === "services" && slug === "manual-up") return <ManualUpWorkspace />;
  const unifiedYear = user.profile === "mrb" || user.profile === "deputy" || user.profile === "tk" && section === "financial" && page.slug === "pnbp";
  const effective = unifiedYear ? { ...initial, year: !initial.year && initial.cmc ? "0" : directorYear(initial.year) } : initial;
  const frame = (content: ReactNode, beforeHistory?: ReactNode) => unifiedYear ? <DirectorAnalysisFrame page={page} year={effective.year} deputy={user.profile === "deputy"} scope={scope} beforeHistory={beforeHistory}>{content}</DirectorAnalysisFrame> : content;
  if (section === "customers" && slug === "cmc-coverage") return frame(<CustomerCmcCoverage key={JSON.stringify([effective.lab, effective.year, scope])} laboratoryId={effective.lab} year={effective.year || "2026"} directorate={scope} operational={user.profile === "lab"} />);
  if (section === "cooperation") return frame(user.profile === "cooperation" ? <CooperationWorkspace /> : <CooperationInsights key={JSON.stringify([slug,effective.year,effective.directorate])} slug={slug} unifiedYear={unifiedYear} />);
  if (section === "sistu") return frame(user.profile === "lab" ? <SistuWorkspace module={slug} /> : <SistuInsights key={JSON.stringify([effective.year,effective.lab])} unifiedYear={unifiedYear} />);
  if (user.profile === "lab" && section === "scientific" && slug === "cmc") return <SistuCmcRedirect initial={initial} />;
  if (page.slug === "feedback-followup") return frame(<FeedbackFollowup key={JSON.stringify([scope, effective])} scope={scope} initial={effective} unifiedYear={unifiedYear} />);
  if (page.slug === "coverage" && user.profile !== "mrb") return <ExecutiveDashboard profile={user.profile} initialScope={scope} coverage />;
  const key = JSON.stringify([section, slug, effective, user.profile, params.get("customerType")]);
  const chartId = page.slug === "cmc" && effective.cmc && !effective.chart ? "cmc-submissions" : effective.chart;
  const chart = page.charts.find(option => option.id === chartId);
  if (serviceSubscopePage(section, page.slug) && ["mrb", "tk", "deputy"].includes(user.profile)) {
    const serviceContext = serviceAnalysisContext(params);
    const overviewOnScope = chart?.source.metric === backlogV2Metric ? "lab" : page.slug === "certificate-accuracy" && chart?.combinedOnly ? "lab"
      : page.slug === "cmc" && chart && !serviceSubscopeSupported(chart.source) ? "subscope" : undefined;
    return frame(<ServiceSubscopes key={key} path={analysisPath(page)} allowComparison={!!page.labEntry}
      compact={chart?.id === "standards-delays"}
      filters={quickCustomerFilter ? <QuickCustomerFilter /> : undefined}
      inline={page.slug === "rejections" || page.slug === "turnaround-time" && !chart}
      overviewOnScope={overviewOnScope}
    >{(field, renderScopeFilters) => {
      const contentKey = key + field + JSON.stringify(serviceContext);
      if (page.slug === "rejections") return <RequestOutcomes key={contentKey} scope={scope} lab={field} initialYear={effective.year || "2026"} initialForm={effective.form} detail={chartId === REQUEST_OUTCOME_CHART} unifiedYear={unifiedYear} serviceContext={serviceContext} renderScopeFilters={renderScopeFilters} />;
      if (chart) return <AnalysisDetail key={contentKey} page={page} initial={{ ...effective, chart: chart.id, lab: field }} unifiedYear={unifiedYear} subscopeFilter />;
      if (page.slug === "cmc") return <DirectorCmcPage lab={field} year={effective.year} serviceContext={serviceContext} />;
      return <AnalysisOverview key={contentKey} page={page} initialLab={field} initialYear={effective.year || "2026"} initialForm={effective.form} initialSelection={effective.explore} unifiedYear={unifiedYear} serviceContext={serviceContext} renderScopeFilters={renderScopeFilters} subscopeFilter />;
    }}</ServiceSubscopes>);
  }
  const recalibrationOverview = user.profile === "mrb" && section === "scientific" && page.slug === "recalibration" && !chart;
  return frame(<>
    {chart ? <AnalysisDetail key={key} page={page} initial={effective} unifiedYear={unifiedYear} quickCustomerFilter={quickCustomerFilter} /> : <AnalysisOverview key={key} page={page} initialLab={effective.lab} initialYear={effective.year || "2026"} initialForm={effective.form} initialSelection={effective.explore} unifiedYear={unifiedYear} serviceContext={quickCustomerFilter ? customerTypeContext(params) : undefined} quickCustomerFilter={quickCustomerFilter} />}
  </>, recalibrationOverview ? <RecalibrationCalendar /> : undefined);
}
