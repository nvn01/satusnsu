"use client";
import type { ReactNode } from "react";
import { usePortalAccount } from "./PortalAccount";
import LeadershipDashboard from "./LeadershipDashboard";
import SistuOverview from "./SistuOverview";
import FeedbackFollowup from "./FeedbackFollowup";
import CooperationWorkspace from "./CooperationWorkspace";
import AdminDataWorkspace from "./AdminDataWorkspace";
import AkipWorkspace from "./AkipWorkspace";
import ManualUpWorkspace from "./ManualUpWorkspace";
export default function RoleDashboard({ mrb }: { mrb: ReactNode }) {
  const { user } = usePortalAccount();
  return user?.profile === "up" ? <ManualUpWorkspace /> : user?.profile === "akip" ? <AkipWorkspace /> : user?.profile === "admin" ? <AdminDataWorkspace section="overview" /> : user?.profile === "cooperation" ? <CooperationWorkspace /> : user?.profile === "service" ? <FeedbackFollowup scope="mrb" initial={{ year: "2026", lab: "" }} /> : user?.profile === "lab" ? <SistuOverview /> : user?.profile === "mrb" ? mrb : user ? <LeadershipDashboard profile={user.profile} /> : null;
}
