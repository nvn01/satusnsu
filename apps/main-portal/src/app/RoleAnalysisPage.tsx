"use client";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { pagesForProfile, scopeLabel, type Directorate } from "../lib/executive-pages";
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
import styles from "./analysis-detail.module.css";

export default function RoleAnalysisPage({ section, slug, initial }: { section: string; slug: string; initial: { chart: string; lab: string; year: string; snapshot: string; directorate: string; form?: string; explore?: string; cmc?: string; feedback?: string; status?: string; q?: string; p?: string } }) {
  const { user } = usePortalAccount();
  const router = useRouter();
  if (!user) return null;
  const scope: Directorate = user.profile === "tk" ? "tk" : user.profile === "mrb" || user.profile === "service" ? "mrb" : user.profile === "lab" ? "" : initial.directorate === "mrb" || initial.directorate === "tk" ? initial.directorate : "";
  const page = pagesForProfile(user.profile, scope).find(item => item.section === section && item.slug === slug);
  if (!page) return <section className={styles.page}><h2>Halaman tidak tersedia untuk akun ini</h2><Link href="/">Kembali ke dashboard</Link></section>;
  if (section === "cooperation") return user.profile === "cooperation" ? <CooperationWorkspace /> : <CooperationInsights slug={slug} />;
  if (section === "sistu") return user.profile === "lab" ? <SistuWorkspace module={slug} /> : <SistuInsights />;
  if (user.profile === "lab" && section === "scientific" && slug === "cmc") return <SistuCmcRedirect initial={initial} />;
  if (user.profile === "mrb" && section === "scientific" && slug === "cmc") return <DirectorCmcPage key={initial.cmc || "overview"} initial={initial} />;
  if (page.slug === "feedback-followup") return <FeedbackFollowup key={JSON.stringify([scope, initial])} scope={scope} initial={initial} />;
  if (page.slug === "coverage" && user.profile !== "mrb") return <ExecutiveDashboard profile={user.profile} initialScope={scope} coverage />;
  const key = JSON.stringify([section, slug, initial, user.profile]);
  return <>
    {user.profile === "deputy" && <div className={styles.controls}><label>Direktorat<select aria-label="Cakupan direktorat" value={scope} onChange={event => {
      const query = new URLSearchParams();
      query.set("directorate", event.target.value);
      if (initial.chart) query.set("chart", initial.chart);
      if (initial.year) query.set("year", initial.year);
      if (initial.lab) query.set("lab", initial.lab);
      if (initial.form) query.set("form", initial.form);
      if (initial.explore) query.set("explore", initial.explore);
      if (initial.cmc) query.set("cmc", initial.cmc);
      if (initial.status) query.set("status", initial.status);
      if (initial.q) query.set("q", initial.q);
      query.set("snapshot", initial.snapshot);
      router.replace(`/${section}/${slug}?${query}`, { scroll: false });
    }}><option value="">Seluruh SNSU · MRB dan TK</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label><p>{scopeLabel(scope)}</p></div>}
    {page.slug === "cmc" && (user.profile === "lab" || !initial.chart) ? <section className={styles.page}><CmcInsights key={key} scope={scope} initial={initial} /></section> : page.slug === "rejections" ? <RequestOutcomes key={key} scope={scope} initialLab={initial.lab} initialYear={initial.year || "2026"} initialForm={initial.form} detail={initial.chart === REQUEST_OUTCOME_CHART} /> : page.charts.some(chart => chart.id === initial.chart) ? <AnalysisDetail key={key} page={page} initial={initial} /> : <AnalysisOverview key={key} page={page} initialLab={initial.lab} initialYear={initial.year || "2026"} initialForm={initial.form} initialSelection={initial.explore} />}
  </>;
}
