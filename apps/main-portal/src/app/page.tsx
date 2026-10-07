import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DataExploration from "./DataExploration";
import DashboardContent from "./DashboardContent";

export default function Home() {
  return <DashboardContent><MrbPerformance /><CertificateHistory /><SpartaAnalytics summary /><DataExploration kind="services" summary /></DashboardContent>;
}
