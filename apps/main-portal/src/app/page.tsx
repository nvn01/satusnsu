import PortalShell from "./PortalShell";
import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import MRQDashboard from "./MRQDashboard";
import DataExploration from "./DataExploration";

export default function Home() {
  return <PortalShell><MrbPerformance /><CertificateHistory /><SpartaAnalytics /><MRQDashboard /><DataExploration kind="services" /><DataExploration kind="recap" /></PortalShell>;
}
