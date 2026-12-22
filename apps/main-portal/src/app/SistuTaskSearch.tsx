"use client";

import { useId, useState } from "react";
import { ArrowRight, ChevronDown, ChevronUp, Search } from "lucide-react";
import { Button } from "./ui/Button";
import { labIcons } from "./sistu-icons";
import { findLabTasks, labTaskHref } from "../lib/sistu-navigation";
import { sistuScopeHref } from "../lib/sistu-subscopes";
import Link, { useRouter, useSearchParams } from "./PortalRouting";
import styles from "./sistu.module.css";
import css from "./sistu-task-search.module.css";

export default function SistuTaskSearch({ lab, query }: { lab: { id: string; code: string }; query: string }) {
  const params = useSearchParams(), router = useRouter();
  const [draft, setDraft] = useState(query);
  const [all, setAll] = useState(false);
  const list = useId();
  const filter = draft.trim();
  const matches = findLabTasks(all ? "" : filter, lab.code);
  // After submitting, keep the record results directly below the search.
  const suggesting = filter !== query && filter.length >= 2;
  const show = all || (suggesting && matches.length > 0);
  return <form className={styles.homeSearch} role="search" aria-label="Cari rekaman lab" onSubmit={event => {
    event.preventDefault();
    setAll(false);
    router.push(sistuScopeHref("overview", params, { lab: lab.id, year: "", subscope: "", measurement: "", q: filter }), { scroll: false });
  }}>
    <label htmlFor="sistu-home-search">Cari fitur, dokumen, alat, atau kegiatan insitu</label>
    <div className={styles.homeSearchRow}>
      <div><Search size={19} aria-hidden /><input id="sistu-home-search" name="q" type="search" maxLength={200}
        value={draft} onChange={event => { setDraft(event.target.value); setAll(false); }}
        placeholder="Suhu, nomor seri, atau nama berkas" /></div>
      <button className={styles.primary}>Cari</button>
    </div>
    <div className={css.help}>
      <p>Ketik untuk menemukan fitur. Tekan Cari untuk menelusuri rekaman.</p>
      <Button variant="link" size="compact" aria-expanded={all} aria-controls={list} onClick={() => setAll(!all)}>
        {all ? (suggesting ? "Kembali ke hasil pencarian" : "Tutup daftar fitur") : "Semua fitur lab"}{all ? <ChevronUp size={15} aria-hidden /> : <ChevronDown size={15} aria-hidden />}
      </Button>
    </div>
    <div id={list} hidden={!show}>
      {show && <section aria-label="Fitur lab" className={css.results}>
        <strong role="status">{all ? "Semua fitur" : "Fitur yang cocok"} ({matches.length})</strong>
        <div>{matches.map(({ path, label, description }) => {
          const Icon = labIcons[path];
          return <Link key={path} href={labTaskHref(path, params, lab.id)}>
            <Icon size={18} aria-hidden /><span><b>{label}</b><small>{description}</small></span><ArrowRight size={15} aria-hidden />
          </Link>;
        })}</div>
      </section>}
    </div>
  </form>;
}
