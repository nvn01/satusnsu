import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import DashboardContent from "./DashboardContent";
import RoleDashboard from "./RoleDashboard";
import DashboardServiceFocus from "./DashboardServiceFocus";

export default function Home() {
  return <RoleDashboard mrb={<DashboardContent sources={["services", "mrb", "history"]}><DashboardServiceFocus /><MrbPerformance summary /><CertificateHistory /></DashboardContent>} />;
}
