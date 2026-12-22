"use client";

import type { SistuLab } from "../lib/sistu";
import { labFieldChoices } from "../lib/sistu-lab";
import { useSubscopeChoices } from "../lib/use-sistu";
import styles from "./sistu.module.css";

export default function SistuFieldChoices({ lab, initial = [] }: { lab: SistuLab; initial?: string[] }) {
  const { data, error } = useSubscopeChoices(lab.code === "SNSU-MASSA" ? null : lab.id);
  const choices = !data && lab.code !== "SNSU-MASSA" ? initial : labFieldChoices(lab, data?.subscopes?.options ?? [], initial);
  return <>
    {!data && !error && lab.code !== "SNSU-MASSA" && <p role="status" className={styles.note}>Memuat lingkup lab…</p>}
    {error && <p role="alert" className={styles.note}>Pilihan sublingkup belum dapat dimuat. Lingkup lama tetap tersedia.</p>}
    <div className={styles.checkboxes}>{choices.map(field => <label key={field}>
      <input type="checkbox" name="fields" value={field} defaultChecked={initial.includes(field)} />{field}
    </label>)}</div>
  </>;
}
