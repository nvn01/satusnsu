import { notFound } from "next/navigation";
import AdminDataWorkspace from "../../AdminDataWorkspace";
import type { AdminSection } from "../../../lib/admin-data";

export default async function AdminDataPage({ params }: { params: Promise<{ section?: string[] }> }) {
  const { section = [] } = await params;
  if (section.length > 1 || (section.length === 1 && !["imports", "issues", "system"].includes(section[0]))) notFound();
  return <AdminDataWorkspace section={(section[0] || "overview") as AdminSection} />;
}
