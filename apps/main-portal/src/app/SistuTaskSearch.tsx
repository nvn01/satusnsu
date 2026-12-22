"use client";

import { useId, useState } from "react";
import { ArrowRight, ChevronDown, Search } from "lucide-react";
import { labIcons } from "./sistu-icons";
import { findLabTasks, labTaskHref } from "../lib/sistu-navigation";
import { sistuScopeHref } from "../lib/sistu-subscopes";
import Link, { useRouter, useSearchParams } from "./PortalRouting";
import styles from "./sistu.module.css";
import css from "./sistu-task-search.module.css";

export default function SistuTaskSearch({ lab, query }: { lab: string; query: string }) {
  const params = useSearchParams(), router = useRouter();
  const [draft, setDraft] = useState(query);
  const [all, setAll] = useState(false);
  const list = useId();
  const filter = draft.trim();
  const matches = findLabTasks(all ? "" : filter);
  const show = all || (filter.length >= 2 && matches.length > 0);
  return <form className={styles.homeSearch} role="search" aria-label="Cari rekaman lab" onSubmit={event => {
    event.preventDefault();
    router.push(sistuScopeHref("overview", params, { lab, year: "", subscope: "", measurement: "", q: filter }), { scroll: false });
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
      <button className={css.toggle} type="button" aria-expanded={all} aria-controls={list} onClick={() => setAll(!all)}>
        {all ? (filter ? "Kembali ke hasil pencarian" : "Tutup daftar fitur") : "Semua fitur lab"}<ChevronDown size={15} aria-hidden />
      </button>
    </div>
    <div id={list} hidden={!show}>
      {show && <section aria-label="Fitur lab" className={css.results}>
        <strong role="status">{all ? "Semua fitur" : "Fitur yang cocok"} ({matches.length})</strong>
        <div>{matches.map(({ path, label, description }) => {
          const Icon = labIcons[path];
          return <Link key={path} href={labTaskHref(path, params, lab)}>
            <Icon size={18} aria-hidden /><span><b>{label}</b><small>{description}</small></span><ArrowRight size={15} aria-hidden />
          </Link>;
        })}</div>
      </section>}
    </div>
  </form>;
}
