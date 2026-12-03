"use client";
import { useEffect } from "react";
import Link from "./PortalRouting";
import { useRouter } from "./PortalRouting";
import { cmcWorkspaceHref } from "../lib/sistu-capabilities";
import type { CmcInitial } from "../lib/cmc-tracking";
import { usePortalAccount } from "./PortalAccount";
import styles from "./sistu.module.css";

export default function SistuCmcRedirect({ initial }: { initial: CmcInitial }) {
 const { user } = usePortalAccount(), router = useRouter();
 const href = cmcWorkspaceHref(initial, user?.laboratories || []);
 useEffect(() => { router.replace(href); }, [href, router]);
 return <section className={styles.page}><p role="status">Membuka Pengajuan CMC dalam ruang kerja lab…</p><Link href={href}>Buka Pengajuan CMC</Link></section>;
}
