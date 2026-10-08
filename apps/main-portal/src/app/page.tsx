import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DataExploration from "./DataExploration";
import DashboardContent from "./DashboardContent";
import RoleDashboard from "./RoleDashboard";
import CustomerProvinceMap from "./CustomerProvinceMap";

export default function Home() {
  return <RoleDashboard mrb={<DashboardContent><MrbPerformance /><CertificateHistory /><SpartaAnalytics summary /><DataExploration kind="services" summary /><CustomerProvinceMap /></DashboardContent>} />;
}
