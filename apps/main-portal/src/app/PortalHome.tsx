"use client";

import { usePortalAccount } from "./PortalAccount";
import { AdminDataWorkspace, AkipWorkspace, CooperationWorkspace, ExecutiveDashboard, FeedbackFollowup, ManualUpWorkspace, MrbDashboard, SistuOverview } from "./PortalFeatures";

export default function PortalHome() {
  const { user } = usePortalAccount();
  if (!user) return null;
  switch (user.profile) {
    case "up": return <ManualUpWorkspace />;
    case "akip": return <AkipWorkspace />;
    case "admin": return <AdminDataWorkspace section="overview" />;
    case "cooperation": return <CooperationWorkspace />;
    case "service": return <FeedbackFollowup scope="mrb" initial={{ year: "2026", lab: "" }} />;
    case "lab": return <SistuOverview />;
    case "mrb": return <MrbDashboard />;
    default: return <ExecutiveDashboard profile={user.profile} />;
  }
}
