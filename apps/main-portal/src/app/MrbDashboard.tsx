"use client";
import { mrbHome, usesPerformance, visibleGroups } from "../lib/dashboard-layout";
import { usePortalAccount } from "./PortalAccount";
import DashboardSettings, { WidgetTile } from "./DashboardSettings";
import MrbPerformance, { useMrbPerformance } from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DashboardServiceFocus from "./DashboardServiceFocus";

export default function MrbDashboard() {
  const { user } = usePortalAccount();
  const groups = visibleGroups(mrbHome, user?.dashboard?.panels ?? {});
  const { data, error } = useMrbPerformance(groups.some(usesPerformance));
  return <section aria-label="Rekap capaian SNSU MRB">
    <DashboardSettings groups={mrbHome} title="Rekap capaian SNSU MRB">
    {!groups.length && <p>Tidak ada widget yang ditampilkan. Pilih daftar widget tersembunyi untuk mengembalikannya.</p>}
    {groups.some(usesPerformance) && (error ? <p role="alert">{error}</p> : !data && <p role="status">Memuat rekap capaian…</p>)}
    {groups.map(group => {
      const ids = group.items.map(item => item.id);
      if (group.id === "history") return <WidgetTile id="history-year" key={group.id} separate><CertificateHistory /></WidgetTile>;
      if (group.id === "volume") return <SpartaAnalytics key={group.id} summary showKpis={false} showProcess={false} widgets={ids} />;
      if (group.id === "focus") return <DashboardServiceFocus key={group.id} widgets={ids} />;
      return data && <MrbPerformance key={group.id} group={group} data={data} />;
    })}
    </DashboardSettings>
  </section>;
}
