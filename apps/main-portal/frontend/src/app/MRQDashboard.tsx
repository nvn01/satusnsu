"use client";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./mrq-dashboard.module.css";

type Value = { name: string; value: number };
type Person = { name: string; total: number; quarterly: number[] };
type ScopeMonth = { name: string; months: number[] };
type MRQData = {
  year: number; requestThrough: string; certificateThrough: string; activityThrough: string;
  requestTotal: number; requestMonthly: number[]; requestStatus: Value[]; requestByScope: Value[];
  certificateTotal: number; certificateMonthly: number[]; certificateByScope: Value[];
  certificateScopeMonth: ScopeMonth[]; customerTypes: Record<string, Record<string, number>>;
  insituByScope: Value[]; insituKnown: number;
  paidBillingTotal: number; paidBillingCount: number; paidBillingByScope: Value[];
  topPaidCustomers: Value[]; topOrderCustomers: Value[];
  provinceKnown: number; provinceUnknown: number; ordersByProvince: Value[];
  executors: Person[]; supervisors: Person[];
};

type DetailField = { label: string; value: string };
type DetailRow = {
  id: string;
  sourceTable: string;
  sourceId: string;
  cells: string[];
  details: DetailField[];
};
type DetailResponse = {
  total: number;
  totalAmount?: number;
  page: number;
  pageSize: number;
  columns: string[];
  records: DetailRow[];
};
type DrillFilter = {
  metric: "pnbp" | "requests" | "insitu" | "certificates" | "executor" | "supervisor";
  title: string;
  description: string;
  badge: string;
  scope?: string;
  status?: string;
  month?: number;
  quarter?: number;
  relation?: string;
  customer?: string;
  province?: string;
  actor?: string;
};

const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const colors = ["#1386cf", "#49bfac", "#f0a335", "#836cdb", "#ec7793", "#729cc1", "#88bc55", "#e07a5f"];
const rupiah = (n: number) => new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }).format(n);
const number = (n: number) => new Intl.NumberFormat("id-ID").format(n);
const shortDate = (s: string) => s ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(`${s}T12:00:00Z`)) : "belum ada";
const sum = (items: Value[]) => items.reduce((total, item) => total + item.value, 0);

function Chart({
  title,
  note,
  onOpen,
  children,
  wide = false,
}: {
  title: string;
  note?: string;
  onOpen: () => void;
  children: React.ReactNode;
  wide?: boolean;
}) {
  return (
    <article className={`${styles.chart} ${wide ? styles.wide : ""}`}>
      <header className={styles.chartHeader}>
        <h3>{title}</h3>
        <button type="button" className={styles.openBtn} onClick={onOpen} aria-label={`Lihat data ${title}`}>
          Lihat data <span aria-hidden="true">↗</span>
        </button>
      </header>
      {children}
      {note ? <p className={styles.note}>{note}</p> : null}
    </article>
  );
}

function Bars({
  items,
  unit = "count",
  maxRows = 0,
  onSelect,
}: {
  items: Value[];
  unit?: "count" | "money";
  maxRows?: number;
  onSelect: (item: Value) => void;
}) {
  const visible = maxRows ? items.slice(0, maxRows) : items;
  const max = Math.max(1, ...visible.map(item => item.value));
  if (!visible.some(item => item.value)) return <p className={styles.empty}>Belum ada baris pada periode ini.</p>;
  return (
    <div className={styles.bars}>
      {visible.map((item, index) => (
        <button
          type="button"
          className={styles.barRow}
          key={item.name}
          onClick={() => onSelect(item)}
          title={`Klik untuk melihat rincian ${item.name}`}
        >
          <span title={item.name}>{item.name}</span>
          <div className={styles.track}>
            <i style={{ width: `${Math.max((item.value / max) * 100, item.value ? 1.5 : 0)}%`, background: colors[index % colors.length] }} />
          </div>
          <strong>{unit === "money" ? rupiah(item.value) : number(item.value)}</strong>
        </button>
      ))}
    </div>
  );
}

function Donut({
  items,
  unit = "count",
  onOpenAll,
  onSelect,
}: {
  items: Value[];
  unit?: "count" | "money";
  onOpenAll: () => void;
  onSelect: (item: Value) => void;
}) {
  const total = sum(items);
  const positive = items.filter(item => item.value > 0);
  const gradient = positive
    .map((item, index) => {
      const from = (sum(positive.slice(0, index)) / Math.max(total, 1)) * 100;
      const to = ((sum(positive.slice(0, index)) + item.value) / Math.max(total, 1)) * 100;
      return `${colors[index % colors.length]} ${from}% ${to}%`;
    })
    .join(", ");
  if (!total) return <p className={styles.empty}>Belum ada baris pada periode ini.</p>;
  return (
    <div className={styles.donutWrap}>
      <button
        type="button"
        className={styles.donut}
        style={{ background: `conic-gradient(${gradient})` }}
        onClick={onOpenAll}
        title="Klik untuk melihat seluruh baris pembentuk"
      >
        <div>
          <strong>{unit === "money" ? rupiah(total) : number(total)}</strong>
          <small>{unit === "money" ? "bertanggal bayar" : "baris"}</small>
        </div>
      </button>
      <div className={styles.legend}>
        {positive.map((item, index) => (
          <button
            type="button"
            className={styles.legendItem}
            key={item.name}
            onClick={() => onSelect(item)}
            title={`Lihat rincian ${item.name}`}
          >
            <i style={{ background: colors[index % colors.length] }} />
            <span>{item.name}</span>
            <strong>{unit === "money" ? rupiah(item.value) : number(item.value)}</strong>
          </button>
        ))}
      </div>
    </div>
  );
}

function MonthBars({
  values,
  onSelectMonth,
}: {
  values: number[];
  onSelectMonth: (monthIndex: number) => void;
}) {
  const max = Math.max(1, ...values);
  return (
    <div className={styles.monthBars} role="group" aria-label="Grafik batang bulanan">
      {months.map((month, i) => (
        <button
          key={month}
          type="button"
          className={styles.monthItem}
          onClick={() => onSelectMonth(i + 1)}
          title={`Klik untuk melihat rincian bulan ${month} (${number(values[i])})`}
        >
          <div className={styles.monthColumns}>
            <div className={styles.monthColumn}>
              <strong>{values[i] ? number(values[i]) : ""}</strong>
              <i
                style={{
                  height: `${(values[i] / max) * 100}%`,
                  background: `linear-gradient(180deg, ${colors[i % colors.length]}, ${colors[(i + 1) % colors.length]})`,
                }}
              />
            </div>
          </div>
          <small>{month}</small>
        </button>
      ))}
    </div>
  );
}

function ScopeComparison({
  request,
  certificate,
  onSelectRequest,
  onSelectCertificate,
}: {
  request: Value[];
  certificate: Value[];
  onSelectRequest: (scope: string) => void;
  onSelectCertificate: (scope: string) => void;
}) {
  const max = Math.max(1, ...request.map(item => item.value), ...certificate.map(item => item.value));
  return (
    <div className={styles.compare}>
      {request.map(item => {
        const issued = certificate.find(row => row.name === item.name)?.value ?? 0;
        return (
          <div className={styles.compareRow} key={item.name}>
            <button type="button" className={styles.compareLabel} onClick={() => onSelectRequest(item.name)}>
              {item.name}
            </button>
            <div className={styles.compareTracks}>
              <button
                type="button"
                className={styles.compareTrackBtn}
                onClick={() => onSelectRequest(item.name)}
                title={`Permohonan ${item.name}: ${number(item.value)}`}
              >
                <i style={{ width: `${Math.max((item.value / max) * 100, item.value ? 1.5 : 0)}%` }} />
              </button>
              <button
                type="button"
                className={styles.compareTrackBtn}
                onClick={() => onSelectCertificate(item.name)}
                title={`Sertifikat ${item.name}: ${number(issued)}`}
              >
                <b style={{ width: `${Math.max((issued / max) * 100, issued ? 1.5 : 0)}%` }} />
              </button>
            </div>
            <strong>
              <button type="button" onClick={() => onSelectRequest(item.name)} title="Lihat permohonan">
                {number(item.value)}
              </button>
              {" / "}
              <button type="button" onClick={() => onSelectCertificate(item.name)} title="Lihat sertifikat">
                {number(issued)}
              </button>
            </strong>
          </div>
        );
      })}
    </div>
  );
}

function ScopeMonthChart({
  items,
  onSelect,
}: {
  items: ScopeMonth[];
  onSelect: (month: number, scope?: string) => void;
}) {
  const max = Math.max(
    1,
    ...months.map((_, i) => items.reduce((total, item) => total + item.months[i], 0))
  );
  return (
    <div className={styles.scopeMonthChart}>
      {months.map((month, i) => (
        <div key={month} className={styles.scopeMonthCell}>
          <div className={styles.scopeMonthTrack}>
            {items.map((item, index) =>
              item.months[i] ? (
                <button
                  key={item.name}
                  type="button"
                  title={`${month} · ${item.name}: ${number(item.months[i])} sertifikat (klik untuk rincian)`}
                  style={{
                    height: `${(item.months[i] / max) * 100}%`,
                    background: colors[index % colors.length],
                  }}
                  onClick={() => onSelect(i + 1, item.name)}
                />
              ) : null
            )}
          </div>
          <button type="button" className={styles.monthLabelBtn} onClick={() => onSelect(i + 1)}>
            {month}
          </button>
        </div>
      ))}
    </div>
  );
}

function CustomerSplit({
  data,
  onSelect,
}: {
  data: MRQData;
  onSelect: (scope: string, relation?: string) => void;
}) {
  const rows = data.certificateByScope;
  const max = Math.max(1, ...rows.map(row => row.value));
  const relationTypes = ["Eksternal", "Internal/antar lab", "Tidak diketahui"] as const;
  return (
    <div className={styles.splitBars}>
      {rows.map(row => {
        const values = data.customerTypes[row.name] ?? {};
        return (
          <div className={styles.splitRow} key={row.name}>
            <button type="button" className={styles.splitLabel} onClick={() => onSelect(row.name)}>
              {row.name}
            </button>
            <div style={{ width: `${Math.max((row.value / max) * 100, row.value ? 3 : 0)}%` }}>
              {relationTypes.map((key, index) =>
                values[key] ? (
                  <button
                    key={key}
                    type="button"
                    title={`${row.name} · ${key}: ${number(values[key])} sertifikat`}
                    style={{
                      width: `${(values[key] / Math.max(row.value, 1)) * 100}%`,
                      background: colors[index],
                    }}
                    onClick={() => onSelect(row.name, key)}
                  />
                ) : null
              )}
            </div>
            <button type="button" className={styles.splitTotal} onClick={() => onSelect(row.name)}>
              {number(row.value)}
            </button>
          </div>
        );
      })}
    </div>
  );
}

// SVG coordinates (viewBox 0..1000 x 0..420) positioned on the Indonesian archipelago silhouette.
const provinceSvgCoords: Record<string, { x: number; y: number; dx?: number; dy?: number }> = {
  Aceh: { x: 82, y: 92, dx: 0, dy: -16 },
  "Sumatera Utara": { x: 118, y: 132, dx: -14, dy: -16 },
  "Sumatera Barat": { x: 144, y: 205, dx: -18, dy: 18 },
  Riau: { x: 168, y: 168, dx: 12, dy: -14 },
  "Kepulauan Riau": { x: 222, y: 162, dx: 14, dy: -12 },
  Jambi: { x: 188, y: 215, dx: 12, dy: -10 },
  Bengkulu: { x: 170, y: 252, dx: -16, dy: 16 },
  "Sumatera Selatan": { x: 214, y: 248, dx: 14, dy: -12 },
  "Bangka Belitung": { x: 258, y: 232, dx: 14, dy: -10 },
  Lampung: { x: 226, y: 286, dx: -22, dy: 18 },
  Banten: { x: 266, y: 318, dx: -44, dy: 22 },
  "DKI Jakarta": { x: 292, y: 308, dx: -18, dy: -24 },
  "Jawa Barat": { x: 316, y: 326, dx: 0, dy: 26 },
  "Jawa Tengah": { x: 368, y: 328, dx: 0, dy: -22 },
  "DI Yogyakarta": { x: 374, y: 344, dx: 0, dy: 24 },
  "Jawa Timur": { x: 424, y: 336, dx: 24, dy: -20 },
  Bali: { x: 476, y: 350, dx: 0, dy: 20 },
  "Nusa Tenggara Barat": { x: 518, y: 354, dx: 0, dy: 20 },
  "Nusa Tenggara Timur": { x: 604, y: 366, dx: 0, dy: 20 },
  "Kalimantan Barat": { x: 342, y: 186, dx: -12, dy: -14 },
  "Kalimantan Tengah": { x: 398, y: 214, dx: 0, dy: 18 },
  "Kalimantan Selatan": { x: 442, y: 238, dx: 18, dy: 16 },
  "Kalimantan Timur": { x: 462, y: 178, dx: 18, dy: -12 },
  "Kalimantan Utara": { x: 466, y: 126, dx: 16, dy: -12 },
  "Sulawesi Utara": { x: 632, y: 142, dx: 16, dy: -12 },
  Gorontalo: { x: 596, y: 156, dx: 0, dy: -14 },
  "Sulawesi Tengah": { x: 568, y: 198, dx: 16, dy: -10 },
  "Sulawesi Barat": { x: 534, y: 226, dx: -16, dy: 14 },
  "Sulawesi Selatan": { x: 554, y: 258, dx: -12, dy: 20 },
  "Sulawesi Tenggara": { x: 598, y: 254, dx: 18, dy: 16 },
  "Maluku Utara": { x: 702, y: 162, dx: 14, dy: -12 },
  Maluku: { x: 726, y: 248, dx: 14, dy: 16 },
  "Papua Barat Daya": { x: 792, y: 196, dx: -10, dy: -14 },
  "Papua Barat": { x: 826, y: 212, dx: 0, dy: -14 },
  "Papua Tengah": { x: 878, y: 238, dx: 0, dy: -14 },
  "Papua Pegunungan": { x: 916, y: 248, dx: 0, dy: -14 },
  "Papua Selatan": { x: 928, y: 296, dx: 0, dy: 18 },
  Papua: { x: 942, y: 216, dx: 0, dy: -14 },
};

function ProvinceMap({
  items,
  onSelectProvince,
}: {
  items: Value[];
  onSelectProvince: (province: string) => void;
}) {
  const plot = items.filter(item => provinceSvgCoords[item.name] && item.value > 0);
  const max = Math.max(1, ...plot.map(item => item.value));
  return (
    <div className={styles.mapContainer}>
      <div className={styles.mapBox}>
        <svg
          viewBox="0 0 1000 400"
          className={styles.mapSvg}
          role="img"
          aria-label="Peta sebaran order kalibrasi per provinsi di Indonesia"
        >
          <defs>
            <linearGradient id="seaGrad" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0%" stopColor="#e8f4fc" />
              <stop offset="100%" stopColor="#f4fafe" />
            </linearGradient>
            <linearGradient id="landGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#cfe6f5" />
              <stop offset="100%" stopColor="#badbf0" />
            </linearGradient>
          </defs>

          <rect width="1000" height="400" fill="url(#seaGrad)" rx="10" />

          {/* Equator and subtle graticules */}
          <line x1="0" y1="180" x2="1000" y2="180" stroke="#c3ddec" strokeDasharray="5 5" strokeWidth="1" />
          <line x1="250" y1="0" x2="250" y2="400" stroke="#d7eaf5" strokeDasharray="3 5" strokeWidth="1" />
          <line x1="500" y1="0" x2="500" y2="400" stroke="#d7eaf5" strokeDasharray="3 5" strokeWidth="1" />
          <line x1="750" y1="0" x2="750" y2="400" stroke="#d7eaf5" strokeDasharray="3 5" strokeWidth="1" />
          <text x="14" y="174" fill="#7fa6be" fontSize="9" fontWeight="700">GARIS KHATULISTIWA (0°)</text>

          {/* Indonesian Archipelago Landmasses */}
          <g fill="url(#landGrad)" stroke="#7eb0d1" strokeWidth="1.4" strokeLinejoin="round">
            {/* Sumatera */}
            <path d="M 64 74 L 95 78 L 134 114 L 176 150 L 214 196 L 242 238 L 240 282 L 216 296 L 184 268 L 146 224 L 108 172 L 74 118 Z" />
            {/* Kepulauan Riau & Bangka Belitung */}
            <path d="M 214 154 L 234 156 L 236 170 L 216 168 Z" />
            <path d="M 248 218 L 274 224 L 272 244 L 250 238 Z" />
            <path d="M 282 232 L 298 236 L 296 250 L 280 246 Z" />
            {/* Jawa & Madura */}
            <path d="M 252 310 L 296 304 L 348 314 L 404 318 L 454 326 L 460 344 L 402 346 L 340 340 L 286 332 L 250 326 Z" />
            <path d="M 426 312 L 456 314 L 454 322 L 424 320 Z" />
            {/* Bali, NTB, NTT */}
            <path d="M 468 340 L 488 342 L 486 354 L 466 352 Z" />
            <path d="M 498 344 L 542 346 L 540 358 L 496 356 Z" />
            <path d="M 554 348 L 612 350 L 610 362 L 552 360 Z" />
            <path d="M 562 368 L 592 372 L 588 382 L 558 378 Z" />
            <path d="M 618 358 L 658 352 L 662 366 L 620 372 Z" />
            {/* Kalimantan */}
            <path d="M 328 156 L 368 136 L 418 128 L 458 106 L 484 122 L 476 162 L 492 188 L 468 224 L 452 256 L 414 252 L 372 246 L 336 218 L 322 184 Z" />
            {/* Sulawesi */}
            <path d="M 554 146 L 638 134 L 644 148 L 578 162 L 574 188 L 618 184 L 620 200 L 578 206 L 612 248 L 594 268 L 568 226 L 558 272 L 538 268 L 542 214 L 528 196 L 544 166 Z" />
            {/* Maluku Utara & Maluku */}
            <path d="M 692 138 L 714 142 L 718 178 L 698 184 L 688 162 Z" />
            <path d="M 684 226 L 748 228 L 752 244 L 686 242 Z" />
            <path d="M 728 262 L 752 268 L 748 282 L 724 276 Z" />
            {/* Papua */}
            <path d="M 776 184 L 822 178 L 842 198 L 826 222 L 856 206 L 918 196 L 966 208 L 968 312 L 916 318 L 898 286 L 852 262 L 814 236 L 774 208 Z" />
          </g>

          {/* Island group labels */}
          <g fill="#5b88a6" fontSize="10" fontWeight="800" letterSpacing="1.5" opacity="0.75">
            <text x="115" y="255">SUMATERA</text>
            <text x="330" y="376">JAWA</text>
            <text x="368" y="195">KALIMANTAN</text>
            <text x="548" y="126">SULAWESI</text>
            <text x="690" y="214">MALUKU</text>
            <text x="868" y="248">PAPUA</text>
          </g>

          {/* Interactive Province Bubbles */}
          {plot.map((item, idx) => {
            const coord = provinceSvgCoords[item.name];
            const radius = 7 + Math.sqrt(item.value / max) * 17;
            const color = colors[idx % colors.length];
            const labelX = coord.x + (coord.dx ?? 0);
            const labelY = coord.y + (coord.dy ?? -16);
            const showPermanentLabel = idx < 6;
            return (
              <g
                key={item.name}
                className={styles.mapMarker}
                onClick={() => onSelectProvince(item.name)}
                role="button"
                tabIndex={0}
                aria-label={`${item.name}: ${number(item.value)} order`}
                onKeyDown={e => {
                  if (e.key === "Enter" || e.key === " ") {
                    e.preventDefault();
                    onSelectProvince(item.name);
                  }
                }}
              >
                <title>{`${item.name}: ${number(item.value)} order (klik untuk melihat tabel sumber)`}</title>
                {showPermanentLabel ? (
                  <line
                    x1={coord.x}
                    y1={coord.y}
                    x2={labelX}
                    y2={labelY}
                    stroke="#173c55"
                    strokeWidth="1.2"
                    strokeDasharray="2 2"
                    opacity="0.55"
                  />
                ) : null}
                <circle
                  cx={coord.x}
                  cy={coord.y}
                  r={radius + 4}
                  fill={color}
                  opacity="0.22"
                />
                <circle
                  cx={coord.x}
                  cy={coord.y}
                  r={radius}
                  fill={color}
                  stroke="#ffffff"
                  strokeWidth="2"
                  opacity="0.9"
                />
                {showPermanentLabel ? (
                  <g transform={`translate(${labelX}, ${labelY})`}>
                    <rect
                      x="-52"
                      y="-11"
                      width="104"
                      height="19"
                      rx="5"
                      fill="#163950"
                      opacity="0.92"
                    />
                    <text
                      x="0"
                      y="2"
                      textAnchor="middle"
                      fill="#ffffff"
                      fontSize="9.5"
                      fontWeight="700"
                    >
                      {`${item.name}: ${number(item.value)}`}
                    </text>
                  </g>
                ) : null}
              </g>
            );
          })}
        </svg>
      </div>
      <div className={styles.mapChips} aria-label="Pilih provinsi untuk melihat data">
        {plot.map((item, idx) => (
          <button
            key={item.name}
            type="button"
            className={styles.mapChip}
            onClick={() => onSelectProvince(item.name)}
          >
            <i style={{ background: colors[idx % colors.length] }} />
            <span>{item.name}</span>
            <strong>{number(item.value)}</strong>
          </button>
        ))}
      </div>
    </div>
  );
}

function StaffBars({
  people,
  quarter,
  onSelectPerson,
}: {
  people: Person[];
  quarter?: number;
  onSelectPerson: (personName: string) => void;
}) {
  const values = people
    .map(person => ({
      name: person.name,
      value: quarter === undefined ? person.total : person.quarterly[quarter],
    }))
    .filter(item => item.value > 0);
  return <Bars items={values} onSelect={item => onSelectPerson(item.name)} />;
}

export default function MRQDashboard() {
  const [data, setData] = useState<MRQData | null>(null);
  const [error, setError] = useState("");
  const [active, setActive] = useState<DrillFilter | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [detail, setDetail] = useState<DetailResponse | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");
  const [selectedRow, setSelectedRow] = useState<DetailRow | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/analytics/mrq-dashboard", { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => {
        if (!response.ok) throw new Error("API tidak tersedia");
        return response.json() as Promise<MRQData>;
      })
      .then(setData)
      .catch(cause => {
        if (cause.name !== "AbortError") setError("Ringkasan MRQ belum dapat dimuat.");
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search.trim()), 260);
    return () => window.clearTimeout(timer);
  }, [search]);

  const openDrill = useCallback((filter: DrillFilter) => {
    setActive(filter);
    setPage(1);
    setSearch("");
    setDebouncedSearch("");
    setDetail(null);
    setSelectedRow(null);
    setDetailLoading(true);
    setDetailError("");
  }, []);

  const closeDrill = useCallback(() => {
    setActive(null);
    setSelectedRow(null);
  }, []);

  useEffect(() => {
    if (!active) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") closeDrill();
    };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = "";
    };
  }, [active, closeDrill]);

  useEffect(() => {
    if (!active) return;
    const controller = new AbortController();
    const params = new URLSearchParams({ metric: active.metric, page: String(page) });
    if (active.scope) params.set("scope", active.scope);
    if (active.status) params.set("status", active.status);
    if (active.month) params.set("month", String(active.month));
    if (active.quarter) params.set("quarter", String(active.quarter));
    if (active.relation) params.set("relation", active.relation);
    if (active.customer) params.set("customer", active.customer);
    if (active.province) params.set("province", active.province);
    if (active.actor) params.set("actor", active.actor);
    if (debouncedSearch) params.set("q", debouncedSearch);

    fetch(`/api/analytics/mrq-dashboard/records?${params}`, {
      credentials: "same-origin",
      cache: "no-store",
      signal: controller.signal,
    })
      .then(async response => {
        if (!response.ok) throw new Error("Gagal memuat rincian");
        setDetail((await response.json()) as DetailResponse);
      })
      .catch(cause => {
        if (cause.name !== "AbortError") setDetailError("Rincian tabel sumber belum dapat dimuat.");
      })
      .finally(() => {
        if (!controller.signal.aborted) setDetailLoading(false);
      });
    return () => controller.abort();
  }, [active, page, debouncedSearch]);

  if (error) return <section className={styles.section}><p role="alert">{error}</p></section>;
  if (!data) return <section className={styles.section}><p>Memuat diagram MRQ…</p></section>;

  return (
    <section className={styles.section} aria-labelledby="mrq-title">
      <div className={styles.intro}>
        <div>
          <span className={styles.eyebrow}>LABORATORIUM MASSA DAN BESARAN TERKAIT · 2026</span>
          <h2 id="mrq-title">Kinerja MRQ</h2>
          <p>
            Seluruh diagram dihitung langsung dari tabel database (permohonan, sertifikat, dan aktivitas layanan) serta akan otomatis diperbarui mengikuti data terbaru. Klik diagram atau tombol <strong>Lihat data ↗</strong> untuk melihat baris tabel pembentuknya.
          </p>
        </div>
        <div className={styles.cutoffs}>
          <span>Permohonan sampai <strong>{shortDate(data.requestThrough)}</strong></span>
          <span>Sertifikat sampai <strong>{shortDate(data.certificateThrough)}</strong></span>
          <span>Aktivitas sampai <strong>{shortDate(data.activityThrough)}</strong></span>
        </div>
      </div>

      <div className={styles.grid}>
        <Chart
          title="PNBP MRQ"
          note="Indikasi dari tagihan unik bernilai positif dengan tanggal bayar, bukan laporan realisasi kas resmi."
          onOpen={() =>
            openDrill({
              metric: "pnbp",
              title: "PNBP MRQ (Seluruh Sublingkup)",
              description: "Daftar kode tagihan unik bertanggal bayar tahun 2026 untuk permohonan kalibrasi Laboratorium Massa.",
              badge: "Semua sublingkup",
            })
          }
        >
          <Donut
            items={data.paidBillingByScope}
            unit="money"
            onOpenAll={() =>
              openDrill({
                metric: "pnbp",
                title: "PNBP MRQ (Seluruh Sublingkup)",
                description: "Daftar kode tagihan unik bertanggal bayar tahun 2026 untuk permohonan kalibrasi Laboratorium Massa.",
                badge: "Semua sublingkup",
              })
            }
            onSelect={item =>
              openDrill({
                metric: "pnbp",
                scope: item.name,
                title: `PNBP Sublingkup ${item.name}`,
                description: `Tagihan unik bertanggal bayar tahun 2026 pada sublingkup ${item.name}.`,
                badge: `Sublingkup: ${item.name}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Order MRQ"
          note="Satu baris permohonan sumber dihitung satu kali; kategori memakai status analitik terkini."
          onOpen={() =>
            openDrill({
              metric: "requests",
              title: "Seluruh Permohonan (Order) MRQ 2026",
              description: "Daftar permohonan kalibrasi Laboratorium Massa yang terdaftar pada tahun 2026.",
              badge: "Semua status",
            })
          }
        >
          <Donut
            items={data.requestStatus}
            onOpenAll={() =>
              openDrill({
                metric: "requests",
                title: "Seluruh Permohonan (Order) MRQ 2026",
                description: "Daftar permohonan kalibrasi Laboratorium Massa yang terdaftar pada tahun 2026.",
                badge: "Semua status",
              })
            }
            onSelect={item =>
              openDrill({
                metric: "requests",
                status: item.name,
                title: `Permohonan MRQ · Status ${item.name}`,
                description: `Baris permohonan kalibrasi Massa 2026 dengan status analitik "${item.name}".`,
                badge: `Status: ${item.name}`,
              })
            }
          />
        </Chart>

        <Chart
          title="PNBP per Sublingkup"
          note="Sublingkup diturunkan dari nama layanan pada katalog. Klik batang untuk melihat daftar tagihan."
          onOpen={() =>
            openDrill({
              metric: "pnbp",
              title: "PNBP per Sublingkup",
              description: "Seluruh baris tagihan unik bertanggal bayar tahun 2026 menurut sublingkup layanan.",
              badge: "Semua sublingkup",
            })
          }
        >
          <Bars
            items={data.paidBillingByScope}
            unit="money"
            onSelect={item =>
              openDrill({
                metric: "pnbp",
                scope: item.name,
                title: `PNBP Sublingkup ${item.name}`,
                description: `Daftar tagihan bertanggal bayar pada sublingkup ${item.name}.`,
                badge: `Sublingkup: ${item.name}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Grand Total (Rp.)"
          note={`${number(data.paidBillingCount)} kode/baris tagihan unik bertanggal bayar pada 2026. Klik angka untuk melihat tabel tagihan.`}
          onOpen={() =>
            openDrill({
              metric: "pnbp",
              title: "Grand Total Tagihan Bertanggal Bayar 2026",
              description: "Seluruh 433 baris tagihan unik bertanggal bayar yang membentuk Grand Total indikasi PNBP MRQ.",
              badge: "Grand Total PNBP",
            })
          }
        >
          <button
            type="button"
            className={styles.grandTotalBtn}
            onClick={() =>
              openDrill({
                metric: "pnbp",
                title: "Grand Total Tagihan Bertanggal Bayar 2026",
                description: "Seluruh 433 baris tagihan unik bertanggal bayar yang membentuk Grand Total indikasi PNBP MRQ.",
                badge: "Grand Total PNBP",
              })
            }
          >
            <span className={styles.grandTotal}>{rupiah(data.paidBillingTotal)}</span>
            <small className={styles.grandTotalHint}>Klik untuk melihat {number(data.paidBillingCount)} baris tagihan pembentuk ↗</small>
          </button>
        </Chart>

        <Chart
          title="Insitu"
          note={`Sumber menandai ${number(data.insituKnown)} permohonan insitu. Klik batang untuk melihat permohonan insitu per sublingkup.`}
          onOpen={() =>
            openDrill({
              metric: "insitu",
              title: "Permohonan Kalibrasi Insitu MRQ 2026",
              description: "Daftar permohonan kalibrasi Laboratorium Massa tahun 2026 yang ditandai insitu pada sumber SPARTA.",
              badge: "Insitu (Semua Sublingkup)",
            })
          }
        >
          <div className={styles.metric}>
            {number(data.insituKnown)} <small>permohonan insitu</small>
          </div>
          <Bars
            items={data.insituByScope}
            onSelect={item =>
              openDrill({
                metric: "insitu",
                scope: item.name,
                title: `Permohonan Insitu · Sublingkup ${item.name}`,
                description: `Permohonan kalibrasi insitu tahun 2026 pada sublingkup ${item.name}.`,
                badge: `Insitu: ${item.name}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Jumlah Sertifikat"
          note="Tanggal pengesahan 2026; satu nomor sertifikat dihitung sekali. Klik batang untuk membuka daftar sertifikat."
          onOpen={() =>
            openDrill({
              metric: "certificates",
              title: "Sertifikat Kalibrasi MRQ 2026",
              description: "Seluruh sertifikat kalibrasi bidang Massa yang disahkan pada tahun 2026.",
              badge: "Semua sublingkup",
            })
          }
        >
          <div className={styles.metric}>
            {number(data.certificateTotal)} <small>sertifikat</small>
          </div>
          <Bars
            items={data.certificateByScope}
            onSelect={item =>
              openDrill({
                metric: "certificates",
                scope: item.name,
                title: `Sertifikat Sublingkup ${item.name}`,
                description: `Daftar sertifikat tahun 2026 pada sublingkup ${item.name}.`,
                badge: `Sublingkup: ${item.name}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Internal vs Eksternal"
          note="Kategori internal dan antarlaboratorium digabung. Klik segmen batang untuk melihat sertifikat per jenis pelanggan."
          onOpen={() =>
            openDrill({
              metric: "certificates",
              title: "Sertifikat MRQ · Internal vs Eksternal",
              description: "Daftar sertifikat kalibrasi Massa 2026 beserta klasifikasi pelanggan Eksternal dan Internal/antar lab.",
              badge: "Semua jenis pelanggan",
            })
          }
        >
          <CustomerSplit
            data={data}
            onSelect={(scope, relation) =>
              openDrill({
                metric: "certificates",
                scope,
                relation,
                title: `Sertifikat ${scope}${relation ? ` · ${relation}` : ""}`,
                description: `Daftar sertifikat sublingkup ${scope}${relation ? ` dengan jenis pelanggan ${relation}` : ""}.`,
                badge: `${scope}${relation ? ` · ${relation}` : ""}`,
              })
            }
          />
          <div className={styles.key}>
            {(["Eksternal", "Internal/antar lab", "Tidak diketahui"] as const).map((rel, idx) => (
              <button
                key={rel}
                type="button"
                className={styles.keyBtn}
                onClick={() =>
                  openDrill({
                    metric: "certificates",
                    relation: rel,
                    title: `Sertifikat MRQ · Pelanggan ${rel}`,
                    description: `Seluruh sertifikat kalibrasi Massa 2026 untuk kategori pelanggan ${rel}.`,
                    badge: `Pelanggan: ${rel}`,
                  })
                }
              >
                <i style={{ background: colors[idx] }} /> {rel}
              </button>
            ))}
          </div>
        </Chart>
      </div>

      <div className={styles.subheading}>
        <span>ALUR LAYANAN</span>
        <h2>Permohonan, sertifikat, dan pelanggan</h2>
      </div>
      <div className={styles.grid}>
        <Chart
          title="Daftar per Bulan"
          note="Tanggal daftar permohonan pada 2026. Klik batang bulan untuk melihat permohonan bulan tersebut."
          onOpen={() =>
            openDrill({
              metric: "requests",
              title: "Permohonan Masuk per Bulan (2026)",
              description: "Seluruh permohonan kalibrasi Massa yang didaftarkan sepanjang tahun 2026.",
              badge: "Tahun 2026",
            })
          }
        >
          <MonthBars
            values={data.requestMonthly}
            onSelectMonth={m =>
              openDrill({
                metric: "requests",
                month: m,
                title: `Permohonan Masuk · ${months[m - 1]} 2026`,
                description: `Daftar permohonan kalibrasi Massa yang terdaftar pada bulan ${months[m - 1]} 2026.`,
                badge: `Bulan: ${months[m - 1]} 2026`,
              })
            }
          />
        </Chart>

        <Chart
          title="Daftar vs. Sertifikat"
          note="Membandingkan permohonan tahun daftar 2026 (biru) dengan sertifikat tahun pengesahan 2026 (hijau toska). Klik batang untuk rincian."
          onOpen={() =>
            openDrill({
              metric: "requests",
              title: "Perbandingan Daftar Permohonan vs Sertifikat (2026)",
              description: "Daftar permohonan kalibrasi Massa tahun 2026 menurut sublingkup.",
              badge: "Permohonan 2026",
            })
          }
        >
          <div className={styles.key}>
            <span><i style={{ background: colors[0] }} /> Daftar (Permohonan)</span>
            <span><i style={{ background: colors[1] }} /> Sertifikat Disahkan</span>
          </div>
          <ScopeComparison
            request={data.requestByScope}
            certificate={data.certificateByScope}
            onSelectRequest={scope =>
              openDrill({
                metric: "requests",
                scope,
                title: `Permohonan Masuk · Sublingkup ${scope}`,
                description: `Daftar permohonan kalibrasi tahun 2026 pada sublingkup ${scope}.`,
                badge: `Permohonan: ${scope}`,
              })
            }
            onSelectCertificate={scope =>
              openDrill({
                metric: "certificates",
                scope,
                title: `Sertifikat Disahkan · Sublingkup ${scope}`,
                description: `Daftar sertifikat kalibrasi tahun 2026 pada sublingkup ${scope}.`,
                badge: `Sertifikat: ${scope}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Jumlah Sertifikat per Bulan"
          note="Tanggal pengesahan pada 2026. Klik batang bulan untuk membuka sertifikat bulan tersebut."
          onOpen={() =>
            openDrill({
              metric: "certificates",
              title: "Sertifikat Disahkan per Bulan (2026)",
              description: "Seluruh sertifikat kalibrasi Massa yang disahkan pada tahun 2026.",
              badge: "Sertifikat 2026",
            })
          }
        >
          <MonthBars
            values={data.certificateMonthly}
            onSelectMonth={m =>
              openDrill({
                metric: "certificates",
                month: m,
                title: `Sertifikat Disahkan · ${months[m - 1]} 2026`,
                description: `Daftar sertifikat kalibrasi Massa yang disahkan pada bulan ${months[m - 1]} 2026.`,
                badge: `Bulan: ${months[m - 1]} 2026`,
              })
            }
          />
        </Chart>

        <Chart
          title="Jumlah Sertifikat per Bulan (Pembagian Sublingkup)"
          note="Tiap warna mewakili satu sublingkup; klik segmen warna atau nama sublingkup untuk melihat sertifikat pembentuknya."
          wide
          onOpen={() =>
            openDrill({
              metric: "certificates",
              title: "Sertifikat per Bulan & Sublingkup (2026)",
              description: "Seluruh sertifikat kalibrasi Massa tahun 2026 menurut bulan pengesahan dan sublingkup.",
              badge: "Semua bulan & sublingkup",
            })
          }
        >
          <ScopeMonthChart
            items={data.certificateScopeMonth}
            onSelect={(month, scope) =>
              openDrill({
                metric: "certificates",
                month,
                scope,
                title: `Sertifikat ${scope ?? "Semua Sublingkup"} · ${months[month - 1]} 2026`,
                description: `Daftar sertifikat kalibrasi Massa pada bulan ${months[month - 1]} 2026${scope ? ` untuk sublingkup ${scope}` : ""}.`,
                badge: `${months[month - 1]} 2026${scope ? ` · ${scope}` : ""}`,
              })
            }
          />
          <div className={styles.key}>
            {data.certificateScopeMonth.map((item, i) => (
              <button
                key={item.name}
                type="button"
                className={styles.keyBtn}
                onClick={() =>
                  openDrill({
                    metric: "certificates",
                    scope: item.name,
                    title: `Sertifikat Sublingkup ${item.name}`,
                    description: `Daftar sertifikat kalibrasi Massa 2026 pada sublingkup ${item.name}.`,
                    badge: `Sublingkup: ${item.name}`,
                  })
                }
              >
                <i style={{ background: colors[i % colors.length] }} /> {item.name}
              </button>
            ))}
          </div>
        </Chart>

        <Chart
          title="Top PNBP Terbesar"
          note="10 pelanggan dengan nilai tagihan bertanggal bayar terbesar pada 2026. Klik nama pelanggan untuk melihat daftar tagihannya."
          onOpen={() =>
            openDrill({
              metric: "pnbp",
              title: "Tagihan Bertanggal Bayar menurut Pelanggan",
              description: "Daftar seluruh tagihan unik bertanggal bayar tahun 2026 pada Laboratorium Massa.",
              badge: "Semua pelanggan",
            })
          }
        >
          <Bars
            items={data.topPaidCustomers}
            unit="money"
            onSelect={item =>
              openDrill({
                metric: "pnbp",
                customer: item.name,
                title: `Tagihan Pelanggan · ${item.name}`,
                description: `Daftar tagihan bertanggal bayar tahun 2026 untuk pelanggan "${item.name}".`,
                badge: item.name,
              })
            }
          />
        </Chart>

        <Chart
          title="Top Order Terbanyak"
          note="10 pelanggan dengan jumlah permohonan masuk terbanyak pada 2026. Klik pelanggan untuk melihat daftar permohonannya."
          onOpen={() =>
            openDrill({
              metric: "requests",
              title: "Permohonan Masuk menurut Pelanggan",
              description: "Daftar seluruh permohonan kalibrasi Massa tahun 2026.",
              badge: "Semua pelanggan",
            })
          }
        >
          <Bars
            items={data.topOrderCustomers}
            onSelect={item =>
              openDrill({
                metric: "requests",
                customer: item.name,
                title: `Permohonan Pelanggan · ${item.name}`,
                description: `Daftar permohonan kalibrasi Massa tahun 2026 dari "${item.name}".`,
                badge: item.name,
              })
            }
          />
        </Chart>
      </div>

      <div className={styles.subheading}>
        <span>SEBARAN WILAYAH</span>
        <h2>Order per provinsi se-Indonesia</h2>
      </div>
      <div className={styles.grid}>
        <Chart
          title="Order Per Provinsi Se-Indonesia"
          note={`${number(data.provinceKnown)} dari ${number(data.requestTotal)} permohonan (${Math.round((data.provinceKnown / Math.max(data.requestTotal, 1)) * 100)}%) berhasil dipetakan ke provinsi dari alamat/kota pemilik.${data.provinceUnknown ? ` ${number(data.provinceUnknown)} belum terpetakan.` : ""} Klik provinsi untuk melihat daftar permohonan.`}
          onOpen={() =>
            openDrill({
              metric: "requests",
              title: "Permohonan MRQ per Provinsi Se-Indonesia",
              description: "Daftar seluruh permohonan kalibrasi Massa 2026 beserta provinsi hasil pemetaan alamat.",
              badge: "Seluruh Indonesia",
            })
          }
        >
          <Bars
            items={data.ordersByProvince}
            onSelect={item =>
              openDrill({
                metric: "requests",
                province: item.name,
                title: `Permohonan Provinsi ${item.name}`,
                description: `Daftar permohonan kalibrasi Massa tahun 2026 yang berasal dari Provinsi ${item.name}.`,
                badge: `Provinsi: ${item.name}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Peta Order Per Provinsi"
          note="Peta kepulauan Indonesia dengan gelembung proporsional per provinsi. Klik titik provinsi pada peta atau tombol provinsi di bawah peta untuk membuka rincian order."
          onOpen={() =>
            openDrill({
              metric: "requests",
              title: "Peta Sebaran Order per Provinsi",
              description: "Daftar seluruh permohonan kalibrasi Massa 2026 menurut provinsi alamat pelanggan.",
              badge: "Peta Provinsi",
            })
          }
        >
          <ProvinceMap
            items={data.ordersByProvince}
            onSelectProvince={province =>
              openDrill({
                metric: "requests",
                province,
                title: `Permohonan Provinsi ${province}`,
                description: `Daftar permohonan kalibrasi Massa tahun 2026 dari Provinsi ${province}.`,
                badge: `Provinsi: ${province}`,
              })
            }
          />
        </Chart>
      </div>

      <div className={styles.subheading}>
        <span>PELAKSANAAN DAN PENYELIAAN</span>
        <h2>Kontribusi petugas</h2>
        <p>Satu catatan aktivitas sumber dihitung satu kali menurut tanggal kegiatannya. Klik nama petugas untuk melihat rincian order dan alat yang ditangani.</p>
      </div>
      <div className={styles.grid}>
        <Chart
          title="Pelaksanaan"
          onOpen={() =>
            openDrill({
              metric: "executor",
              title: "Seluruh Aktivitas Pelaksanaan Kalibrasi (2026)",
              description: "Daftar catatan pelaksanaan kalibrasi bidang Massa sepanjang tahun 2026.",
              badge: "Pelaksanaan 2026",
            })
          }
        >
          <StaffBars
            people={data.executors}
            onSelectPerson={actor =>
              openDrill({
                metric: "executor",
                actor,
                title: `Pelaksanaan · ${actor}`,
                description: `Daftar kegiatan pelaksanaan kalibrasi tahun 2026 oleh ${actor}.`,
                badge: `Pelaksana: ${actor}`,
              })
            }
          />
        </Chart>

        <Chart
          title="Penyeliaan"
          onOpen={() =>
            openDrill({
              metric: "supervisor",
              title: "Seluruh Aktivitas Penyeliaan Kalibrasi (2026)",
              description: "Daftar catatan penyeliaan kalibrasi bidang Massa sepanjang tahun 2026.",
              badge: "Penyeliaan 2026",
            })
          }
        >
          <StaffBars
            people={data.supervisors}
            onSelectPerson={actor =>
              openDrill({
                metric: "supervisor",
                actor,
                title: `Penyeliaan · ${actor}`,
                description: `Daftar kegiatan penyeliaan kalibrasi tahun 2026 oleh ${actor}.`,
                badge: `Penyelia: ${actor}`,
              })
            }
          />
        </Chart>

        {[0, 1, 2, 3].map(q => (
          <Chart
            key={`executor-${q}`}
            title={`Pelaksanaan TW${q + 1}`}
            note={
              q === 3 && !data.executors.some(person => person.quarterly[q])
                ? "Belum ada aktivitas pelaksanaan pada triwulan ini."
                : undefined
            }
            onOpen={() =>
              openDrill({
                metric: "executor",
                quarter: q + 1,
                title: `Pelaksanaan Kalibrasi · TW${q + 1} 2026`,
                description: `Daftar kegiatan pelaksanaan kalibrasi Massa pada Triwulan ${q + 1} tahun 2026.`,
                badge: `Pelaksanaan TW${q + 1}`,
              })
            }
          >
            <StaffBars
              people={data.executors}
              quarter={q}
              onSelectPerson={actor =>
                openDrill({
                  metric: "executor",
                  actor,
                  quarter: q + 1,
                  title: `Pelaksanaan TW${q + 1} · ${actor}`,
                  description: `Catatan pelaksanaan kalibrasi oleh ${actor} pada Triwulan ${q + 1} tahun 2026.`,
                  badge: `${actor} · TW${q + 1}`,
                })
              }
            />
          </Chart>
        ))}

        {[0, 1, 2, 3].map(q => (
          <Chart
            key={`supervisor-${q}`}
            title={`Penyeliaan TW${q + 1}`}
            note={
              q === 3 && !data.supervisors.some(person => person.quarterly[q])
                ? "Belum ada aktivitas penyeliaan pada triwulan ini."
                : undefined
            }
            onOpen={() =>
              openDrill({
                metric: "supervisor",
                quarter: q + 1,
                title: `Penyeliaan Kalibrasi · TW${q + 1} 2026`,
                description: `Daftar kegiatan penyeliaan kalibrasi Massa pada Triwulan ${q + 1} tahun 2026.`,
                badge: `Penyeliaan TW${q + 1}`,
              })
            }
          >
            <StaffBars
              people={data.supervisors}
              quarter={q}
              onSelectPerson={actor =>
                openDrill({
                  metric: "supervisor",
                  actor,
                  quarter: q + 1,
                  title: `Penyeliaan TW${q + 1} · ${actor}`,
                  description: `Catatan penyeliaan kalibrasi oleh ${actor} pada Triwulan ${q + 1} tahun 2026.`,
                  badge: `${actor} · TW${q + 1}`,
                })
              }
            />
          </Chart>
        ))}
      </div>

      <p className={styles.footerNote}>
        Semua diagram dihitung secara dinamis dari baris database (`permohonan_layanan`, `fakta_sertifikat`, `aktivitas_layanan`, dan `katalog_layanan`). Nilai tagihan bertanggal bayar merupakan indikasi operasional dan perlu rekonsiliasi dengan laporan PNBP resmi sebelum dipakai sebagai angka keuangan final.
      </p>

      {active && typeof document !== "undefined"
        ? createPortal(
            <div className={styles.detailOverlay} role="dialog" aria-modal="true" aria-labelledby="mrq-detail-title">
              <div className={styles.detailTop}>
                <div>
                  <small>RINCIAN DATA SUMBER · MRQ 2026</small>
                  <h2 id="mrq-detail-title">{active.title}</h2>
                </div>
                <button type="button" onClick={closeDrill} aria-label="Tutup rincian">
                  ×
                </button>
              </div>
              <div className={styles.detailBody}>
                <div className={styles.detailIntro}>
                  <p>{active.description}</p>
                  <span>
                    {number(detail?.total ?? 0)} baris sesuai filter
                    {detail?.totalAmount ? ` · Total ${rupiah(detail.totalAmount)}` : ""}
                  </span>
                </div>
                <div className={styles.toolbar}>
                  <label>
                    <span>Cari nomor order, sertifikat, pelanggan, sublingkup, atau alat</span>
                    <input
                      type="search"
                      value={search}
                      onChange={event => {
                        setSearch(event.target.value);
                        setPage(1);
                        setSelectedRow(null);
                        setDetailLoading(true);
                        setDetailError("");
                      }}
                      placeholder="Ketik kata kunci pencarian…"
                    />
                  </label>
                  <div className={styles.filterBadge}>Filter: {active.badge}</div>
                </div>
                {detailError ? <p role="alert" className={styles.detailMessage}>{detailError}</p> : null}
                <div className={styles.tableShell}>
                  <div className={styles.tableScroll}>
                    <table>
                      <thead>
                        <tr>
                          {(detail?.columns ?? []).map(col => (
                            <th key={col}>{col}</th>
                          ))}
                          <th>Tindakan</th>
                        </tr>
                      </thead>
                      <tbody>
                        {detail?.records.map(row => (
                          <tr key={row.id}>
                            {row.cells.map((cell, idx) => (
                              <td key={`${row.id}-${idx}`}>
                                {idx === 0 ? <strong>{cell || "–"}</strong> : cell || "–"}
                              </td>
                            ))}
                            <td>
                              <button
                                type="button"
                                className={styles.rowAction}
                                onClick={() => setSelectedRow(row)}
                              >
                                Rincian ↗
                              </button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                    {detailLoading ? (
                      <div className={styles.detailMessage}>Memuat baris sumber dari database…</div>
                    ) : !detail?.records.length ? (
                      <div className={styles.detailMessage}>Tidak ada baris data yang cocok dengan filter ini.</div>
                    ) : null}
                  </div>
                  <div className={styles.tableFooter}>
                    <span>
                      {detail
                        ? `${number((page - 1) * detail.pageSize + (detail.records.length ? 1 : 0))}–${number(
                            (page - 1) * detail.pageSize + detail.records.length
                          )} dari ${number(detail.total)} baris`
                        : "Memuat…"}
                    </span>
                    <div>
                      <button
                        type="button"
                        disabled={page <= 1 || detailLoading}
                        onClick={() => {
                          setPage(page - 1);
                          setSelectedRow(null);
                          setDetailLoading(true);
                        }}
                      >
                        ← Sebelumnya
                      </button>
                      <span>Halaman {page}</span>
                      <button
                        type="button"
                        disabled={!detail || page * detail.pageSize >= detail.total || detailLoading}
                        onClick={() => {
                          setPage(page + 1);
                          setSelectedRow(null);
                          setDetailLoading(true);
                        }}
                      >
                        Berikutnya →
                      </button>
                    </div>
                  </div>
                </div>
                {selectedRow ? (
                  <section className={styles.recordDetail}>
                    <div>
                      <span>
                        TABEL SUMBER: {selectedRow.sourceTable.toUpperCase()} · ID {selectedRow.sourceId}
                      </span>
                      <h3>{selectedRow.cells[0]}</h3>
                    </div>
                    <button type="button" onClick={() => setSelectedRow(null)} aria-label="Tutup rincian baris">
                      ×
                    </button>
                    <dl>
                      {selectedRow.details.map(item => (
                        <div key={item.label}>
                          <dt>{item.label}</dt>
                          <dd>{item.value || "–"}</dd>
                        </div>
                      ))}
                    </dl>
                  </section>
                ) : null}
              </div>
            </div>,
            document.body
          )
        : null}
    </section>
  );
}
