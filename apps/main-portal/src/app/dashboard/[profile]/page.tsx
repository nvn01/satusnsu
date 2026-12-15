import ExecutiveDashboard from "../../ExecutiveDashboard";
import MrbDashboard from "../../MrbDashboard";

export default async function DashboardPage({ params }: { params: Promise<{ profile: string }> }) {
  const { profile } = await params;
  if (profile === "mrb") return <MrbDashboard />;
  if (profile === "tk" || profile === "deputy") return <ExecutiveDashboard profile={profile} />;
  return null;
}
