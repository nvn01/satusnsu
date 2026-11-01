"use client";
import Link from "next/link";
import type { ReactNode } from "react";
import { pagesForProfile, type Directorate } from "../lib/executive-pages";
import { usePortalAccount } from "./PortalAccount";
import AnalysisDetail from "./AnalysisDetail";
import AnalysisOverview from "./AnalysisOverview";
import RequestOutcomes from "./RequestOutcomes";
import { REQUEST_OUTCOME_CHART } from "../lib/request-outcomes";
import ExecutiveDashboard from "./ExecutiveDashboard";
import CmcInsights from "./CmcInsights";
import DirectorCmcPage from "./DirectorCmcPage";
import FeedbackFollowup from "./FeedbackFollowup";
import SistuWorkspace from "./SistuWorkspace";
import SistuInsights from "./SistuInsights";
import SistuCmcRedirect from "./SistuCmcRedirect";
import CooperationWorkspace from "./CooperationWorkspace";
import CooperationInsights from "./CooperationInsights";
import ServiceSubscopes from "./ServiceSubscopes";
import CustomerRelations from "./CustomerRelations";
import CustomerCmcCoverage from "./CustomerCmcCoverage";
import DirectorAnalysisFrame from "./DirectorAnalysisFrame";
import { directorYear } from "../lib/director-period";
import { analysisRoutePage } from "../lib/analysis-pages";
import { serviceAnalysisContext } from "../lib/service-subscopes";
import { useSearchParams } from "next/navigation";
import styles from "./analysis-detail.module.css";

export default function RoleAnalysisPage({ section, slug, initial }: { section: string; slug: string; initial: { chart: string; lab: string; year: string; snapshot: string; directorate: string; form?: string; explore?: string; cmc?: string; feedback?: string; status?: string; q?: string; p?: string } }) {
  const { user } = usePortalAccount();
  const params = useSearchParams();
  if (!user) return null;
  const scope: Directorate = user.profile === "tk" ? "tk" : user.profile === "mrb" || user.profile === "service" ? "mrb" : user.profile === "lab" ? "" : initial.directorate === "mrb" || initial.directorate === "tk" ? initial.directorate : "";
  const page = analysisRoutePage(pagesForProfile(user.profile, scope), section, slug);
  if (!page) return <section className={styles.page}><h2>Halaman tidak tersedia untuk akun ini</h2><Link href="/">Kembali ke dashboard</Link></section>;
  const unifiedYear = user.profile === "mrb" || user.profile === "deputy";
  const effective = unifiedYear ? { ...initial, year: !initial.year && initial.cmc ? "0" : directorYear(initial.year) } : initial;
  const frame = (content: ReactNode) => unifiedYear ? <DirectorAnalysisFrame page={page} year={effective.year} deputy={user.profile === "deputy"} scope={scope}>{content}</DirectorAnalysisFrame> : content;
  if (section === "financial" && page.slug === "pnbp" && scope === "tk") return frame(<section className={styles.page}><div className={styles.pending}><h2>PNBP SNSU TK belum tersedia</h2><p>Sumber pelaporan yang tersimpan baru mencakup SNSU MRB. Pilih SNSU MRB untuk melihat laporan tersebut.</p></div></section>);
  if (section === "customers" && slug === "cmc-coverage") return frame(<CustomerCmcCoverage key={JSON.stringify([effective.lab, effective.year, scope])} laboratoryId={effective.lab} year={effective.year || "2026"} directorate={scope} operational={user.profile === "lab"} />);
  if (section === "cooperation") return frame(user.profile === "cooperation" ? <CooperationWorkspace /> : <CooperationInsights key={JSON.stringify([slug,effective.year,effective.directorate])} slug={slug} unifiedYear={unifiedYear} />);
  if (section === "sistu") return frame(user.profile === "lab" ? <SistuWorkspace module={slug} /> : <SistuInsights key={JSON.stringify([effective.year,effective.lab])} unifiedYear={unifiedYear} />);
  if (user.profile === "lab" && section === "scientific" && slug === "cmc") return <SistuCmcRedirect initial={initial} />;
  if (user.profile === "mrb" && section === "scientific" && slug === "cmc" && effective.cmc && !effective.chart) return frame(<AnalysisDetail key={effective.cmc} page={page} initial={{ ...effective,chart:"cmc-submissions" }} unifiedYear />);
  if (user.profile === "mrb" && section === "scientific" && slug === "cmc" && !page.charts.some(chart => chart.id === effective.chart)) return frame(<DirectorCmcPage initial={effective} unifiedYear />);
  if (page.slug === "feedback-followup") return frame(<FeedbackFollowup key={JSON.stringify([scope, effective])} scope={scope} initial={effective} unifiedYear={unifiedYear} />);
  if (page.slug === "coverage" && user.profile !== "mrb") return <ExecutiveDashboard profile={user.profile} initialScope={scope} coverage />;
  const key = JSON.stringify([section, slug, effective, user.profile]);
  if (section === "services" && page.slug === "laboratories" && ["mrb", "tk", "deputy"].includes(user.profile)) return frame(<ServiceSubscopes key={key}>{field => page.charts.some(chart => chart.id === effective.chart)
    ? <AnalysisDetail key={key + field} page={page} initial={{ ...effective, lab: field }} unifiedYear={unifiedYear} />
    : <AnalysisOverview key={key + field} page={page} initialLab={field} initialYear={effective.year || "2026"} initialForm={effective.form} initialSelection={effective.explore} unifiedYear={unifiedYear} serviceContext={serviceAnalysisContext(params)} />}</ServiceSubscopes>);
  return frame(<>
    {section === "services" && page.slug === "customers" && ["mrb", "tk", "deputy"].includes(user.profile) && <CustomerRelations />}
    {page.slug === "cmc" && (user.profile === "lab" || !effective.chart) ? <section className={styles.page}><CmcInsights key={key} scope={scope} initial={effective} /></section> : page.slug === "rejections" ? <RequestOutcomes key={key} scope={scope} initialLab={effective.lab} initialYear={effective.year || "2026"} initialForm={effective.form} detail={effective.chart === REQUEST_OUTCOME_CHART} unifiedYear={unifiedYear} /> : page.charts.some(chart => chart.id === effective.chart) ? <AnalysisDetail key={key} page={page} initial={effective} unifiedYear={unifiedYear} /> : <AnalysisOverview key={key} page={page} initialLab={effective.lab} initialYear={effective.year || "2026"} initialForm={effective.form} initialSelection={effective.explore} unifiedYear={unifiedYear} />}
  </>);
}
