"use client";
import type { ReactNode } from "react";
import { usePortalAccount } from "./PortalAccount";
import ExecutiveDashboard from "./ExecutiveDashboard";
import LabWorkspace from "./LabWorkspace";
import FeedbackFollowup from "./FeedbackFollowup";
export default function RoleDashboard({ mrb }: { mrb: ReactNode }) {
  const { user } = usePortalAccount();
  return user?.profile === "service" ? <FeedbackFollowup scope="mrb" initial={{ year: "2026", lab: "" }} /> : user?.profile === "lab" ? <LabWorkspace /> : user?.profile === "mrb" ? mrb : user ? <ExecutiveDashboard profile={user.profile} /> : null;
}
