import { Wrench } from "lucide-react";

type IconName = "dashboard" | "science" | "qms" | "service" | "cooperation" | "financial" | "reports" | "equipment";

export default function NavigationIcon({ name }: { name: IconName }) {
  if (name === "equipment") return <Wrench size={20} strokeWidth={1.8} aria-hidden="true" />;
  const common = { width: 20, height: 20, viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true };
  if (name === "dashboard") return <svg {...common}><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></svg>;
  if (name === "science") return <svg {...common}><path d="M9 3h6" /><path d="M10 3v6l-5.2 8.4A2.3 2.3 0 0 0 6.8 21h10.4a2.3 2.3 0 0 0 2-3.6L14 9V3" /><path d="M7.4 16h9.2" /></svg>;
  if (name === "qms") return <svg {...common}><path d="m12 3 7 3v5c0 4.7-2.8 8-7 10-4.2-2-7-5.3-7-10V6l7-3Z" /><path d="m9 12 2 2 4-4" /></svg>;
  if (name === "service") return <svg {...common}><path d="M4 5h16v14H4z" /><path d="M8 3v4M16 3v4M4 10h16" /><path d="m9 15 2 2 4-4" /></svg>;
  if (name === "cooperation") return <svg {...common}><circle cx="8" cy="8" r="3" /><circle cx="17" cy="9" r="2.5" /><path d="M3 20c.5-4 2.2-6 5-6s4.5 2 5 6" /><path d="M14 15c3.5-.4 5.7 1.2 6.5 4.5" /></svg>;
  if (name === "reports") return <svg {...common}><path d="M14 3H5v18h14V8z" /><path d="M14 3v5h5M8 12h8M8 16h8" /></svg>;
  return <svg {...common}><path d="M4 20V10M9 20V4M15 20v-7M20 20V7" /><path d="M2 20h20" /></svg>;
}
