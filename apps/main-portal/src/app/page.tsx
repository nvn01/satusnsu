import LeadershipDashboard from "./LeadershipDashboard";
import RoleDashboard from "./RoleDashboard";

export default function Home() {
  return <RoleDashboard mrb={<LeadershipDashboard profile="mrb" />} />;
}
