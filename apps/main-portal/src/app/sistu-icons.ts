import { BookOpen, ChartNoAxesColumn, ClipboardCheck, FileSpreadsheet, FolderOpen, MessageSquare, SearchCheck, ShieldCheck, Thermometer, Users, Wrench } from "lucide-react";
import type { LabDestination } from "../lib/sistu-navigation";

export const labIcons: Record<LabDestination["path"], typeof Wrench> = {
  equipment: Wrench, recalibration: ClipboardCheck, insitu: FolderOpen, maintenance: Wrench,
  documents: FolderOpen, environment: Thermometer, personnel: Users, quality: ShieldCheck,
  capabilities: BookOpen, overview: ChartNoAxesColumn,
  feedback: MessageSquare, "customer-coverage": SearchCheck, "manual-up": FileSpreadsheet,
};
