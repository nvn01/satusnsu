import type { Metadata } from "next";
import ReportLibrary from "../ReportLibrary";

export const metadata: Metadata = { title: "Pelaporan | Satu SNSU" };

export default function Reports() {
  return <ReportLibrary />;
}
