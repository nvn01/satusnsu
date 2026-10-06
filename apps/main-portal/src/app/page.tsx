import MrbPerformance from "./MrbPerformance";
import CertificateHistory from "./CertificateHistory";
import SpartaAnalytics from "./SpartaAnalytics";
import DataExploration from "./DataExploration";

export default function Home() {
  return <><MrbPerformance /><CertificateHistory /><SpartaAnalytics summary /><DataExploration kind="services" summary /></>;
}
