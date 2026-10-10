import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DataExploration from "./DataExploration";
import DashboardContent from "./DashboardContent";
import RoleDashboard from "./RoleDashboard";

export default function Home() {
  return <RoleDashboard mrb={<DashboardContent sources={["mrb", "history", "certificates", "services"]}><MrbPerformance /><CertificateHistory /><SpartaAnalytics summary showKpis={false} /><DataExploration kind="services" summary /></DashboardContent>} />;
}
