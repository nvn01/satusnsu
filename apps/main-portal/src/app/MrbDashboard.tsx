"use client";
import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DashboardContent from "./DashboardContent";
import DashboardServiceFocus from "./DashboardServiceFocus";

export default function MrbDashboard() {
  return <DashboardContent sources={["mrb", "history", "certificates", "attention"]}><MrbPerformance /><CertificateHistory /><SpartaAnalytics summary showKpis={false} showProcess={false} /><DashboardServiceFocus /></DashboardContent>;
}
