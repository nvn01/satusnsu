"use client";

import { useTransition } from "react";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import { customerTypeQuery, readCustomerType, type CustomerType } from "../lib/customer-type";
import styles from "./quick-customer-filter.module.css";

export default function QuickCustomerFilter() {
  const params = useSearchParams(), pathname = usePathname(), router = useRouter();
  const [pending, transition] = useTransition();
  return <label className={styles.filter}>Asal pelanggan
    <select aria-label="Asal pelanggan" value={readCustomerType(params)} disabled={pending} onChange={event => {
      const query = customerTypeQuery(new URLSearchParams(params), event.target.value as CustomerType);
      transition(() => router.replace(pathname + (query.size ? "?" + query : ""), { scroll: false }));
    }}>
      <option value="">Semua</option><option value="external">Eksternal</option><option value="internal">Internal / antar lab</option><option value="unknown">Tidak diketahui</option>
    </select>
  </label>;
}
