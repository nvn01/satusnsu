import { redirect } from "next/navigation";

// Preserve old bookmarks while certificate data lives under its own domain page.
export default function LegacyDataPage() {
  redirect("/sertifikat");
}
