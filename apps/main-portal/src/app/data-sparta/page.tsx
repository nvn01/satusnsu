import { redirect } from "next/navigation";

// Older bookmarks lead back to the dashboard, where every chart now opens
// its own filtered source records.
export default function LegacySpartaPage() {
  redirect("/");
}
