"use client";
import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DashboardServiceFocus from "./DashboardServiceFocus";

export default function MrbDashboard() {
  return <>
    <MrbPerformance />
    <CertificateHistory />
    <SpartaAnalytics summary showKpis={false} showProcess={false} />
    <DashboardServiceFocus />
  </>;
}
