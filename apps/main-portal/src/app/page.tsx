import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DataExploration from "./DataExploration";
import DashboardContent from "./DashboardContent";
import DashboardServiceFocus from "./DashboardServiceFocus";
import RoleDashboard from "./RoleDashboard";

export default function Home() {
  return <RoleDashboard mrb={<DashboardContent sources={["attention", "mrb", "history", "certificates", "services"]}><DashboardServiceFocus /><MrbPerformance /><CertificateHistory /><SpartaAnalytics summary showKpis={false} /><DataExploration kind="services" summary /></DashboardContent>} />;
}
