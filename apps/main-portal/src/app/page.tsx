import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import MRQDashboard from "./MRQDashboard";
import DataExploration from "./DataExploration";

export default function Home() {
  return <><MrbPerformance /><CertificateHistory /><SpartaAnalytics /><MRQDashboard /><DataExploration kind="services" /><DataExploration kind="recap" /></>;
}
