import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";
import "./portal-polish.css";
import "./executive-elements.css";
import "./lab-workspace.css";
import PortalFrame from "./PortalFrame";

export const metadata: Metadata = {
  title: "Dashboard Kinerja | Satu SNSU",
  description: "Portal data dan kinerja Direktorat SNSU",
};

export default function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="id">
      <body><PortalFrame>{children}</PortalFrame></body>
    </html>
  );
}
