"use client";
import type { ReactNode } from "react";
import { usePortalAccount } from "./PortalAccount";
import ExecutiveDashboard from "./ExecutiveDashboard";
import LabWorkspace from "./LabWorkspace";
export default function RoleDashboard({ mrb }: { mrb: ReactNode }) {
  const { user } = usePortalAccount();
  return user?.profile === "lab" ? <LabWorkspace /> : user?.profile === "mrb" ? mrb : user ? <ExecutiveDashboard profile={user.profile} /> : null;
}
