import { CircleHelp, TriangleAlert } from "lucide-react";

export default function ChartAttention({ attention }: { attention?: string }) {
  if (!attention) return null;
  const label = attention === "unknown" ? "Data belum lengkap" : attention === "warning" ? "Perlu ditinjau" : "Perlu perhatian";
  const Icon = attention === "unknown" ? CircleHelp : TriangleAlert;
  return <Icon size={13} role="img" aria-label={label} style={{ display: "inline", width: 13, height: 13, minWidth: 13, maxWidth: 13, maxHeight: 13, verticalAlign: "-2px", marginLeft: 5, color: attention === "danger" ? "#c43d3d" : attention === "warning" ? "#b77916" : "#80919f" }}><title>{label}</title></Icon>;
}
