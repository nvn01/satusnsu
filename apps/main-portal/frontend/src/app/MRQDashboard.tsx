"use client";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import {
  INDONESIA_PROVINCE_PATHS,
  MAP_HEIGHT,
  MAP_LABELS,
  MAP_WIDTH,
  NEIGHBOR_PATHS,
  PROVINCE_COORDS,
} from "./indonesiaMapTemplate";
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
const divergingPalette = ["#056992", "#4f86a6", "#7da0b6", "#a9becb", "#d8dee3", "#e5b8a4", "#df8c6d", "#dc5b41"];
const splitPalette = ["#056992", "#7da0b6", "#dc5b41"];
const comparePalette = ["#056992", "#dc5b41"];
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
      {note ? <p className={styles.note}>* {note}</p> : null}
    </article>
  );
}

function Bars({
  items,
  unit = "count",
  maxRows = 0,
  color = "#dc5b41",
  onSelect,
}: {
  items: Value[];
  unit?: "count" | "money";
  maxRows?: number;
  color?: string;
  onSelect: (item: Value) => void;
}) {
  const visible = maxRows ? items.slice(0, maxRows) : items;
  const max = Math.max(1, ...visible.map(item => item.value));
  const total = Math.max(1, sum(visible));
  if (!visible.some(item => item.value)) return <p className={styles.empty}>Belum ada baris pada periode ini.</p>;
  return (
    <div className={styles.bars}>
      {visible.map(item => (
        <button
          type="button"
          className={styles.barRow}
          key={item.name}
          onClick={() => onSelect(item)}
          title={`Klik untuk melihat rincian ${item.name}`}
        >
          <span title={item.name}>{item.name}</span>
          <div className={styles.track}>
            <i style={{ width: `${Math.max((item.value / max) * 100, item.value ? 1.5 : 0)}%`, background: color }} />
          </div>
          <strong>{unit === "money" ? rupiah(item.value) : number(item.value)}</strong>
          <small className={styles.barPct}>{Math.round((item.value / total) * 100)}%</small>
        </button>
      ))}
    </div>
  );
}

function polarToCartesian(cx: number, cy: number, r: number, angleDeg: number) {
  const rad = ((angleDeg - 90) * Math.PI) / 180;
  return { x: cx + r * Math.cos(rad), y: cy + r * Math.sin(rad) };
}

function describeDonutSlice(cx: number, cy: number, outerR: number, innerR: number, startAngle: number, endAngle: number) {
  const clampedEnd = endAngle - startAngle >= 359.99 ? startAngle + 359.99 : endAngle;
  const startOuter = polarToCartesian(cx, cy, outerR, clampedEnd);
  const endOuter = polarToCartesian(cx, cy, outerR, startAngle);
  const startInner = polarToCartesian(cx, cy, innerR, clampedEnd);
  const endInner = polarToCartesian(cx, cy, innerR, startAngle);
  const largeArc = clampedEnd - startAngle <= 180 ? "0" : "1";
  return [
    "M", startOuter.x.toFixed(2), startOuter.y.toFixed(2),
    "A", outerR, outerR, 0, largeArc, 0, endOuter.x.toFixed(2), endOuter.y.toFixed(2),
    "L", endInner.x.toFixed(2), endInner.y.toFixed(2),
    "A", innerR, innerR, 0, largeArc, 1, startInner.x.toFixed(2), startInner.y.toFixed(2),
    "Z",
  ].join(" ");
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
  if (!total) return <p className={styles.empty}>Belum ada baris pada periode ini.</p>;

  const slices = positive.map((item, index) => {
    const before = sum(positive.slice(0, index));
    const pct = (item.value / total) * 100;
    const startAngle = (before / total) * 360;
    const endAngle = ((before + item.value) / total) * 360;
    const midAngle = (startAngle + endAngle) / 2;
    const labelPos = polarToCartesian(105, 105, 68, midAngle);
    const fill = divergingPalette[index % divergingPalette.length];
    const isDark = index === 0 || index === 1 || index === 7;
    return { item, index, pct, startAngle, endAngle, labelPos, fill, isDark };
  });

  return (
    <div className={styles.donutWrap}>
      <svg viewBox="0 0 210 210" className={styles.donutSvg} role="group" aria-label="Diagram donat">
        {slices.map(slice => (
          <g
            key={slice.item.name}
            className={styles.donutSlice}
            onClick={() => onSelect(slice.item)}
            role="button"
            tabIndex={0}
            aria-label={`${slice.item.name}: ${unit === "money" ? rupiah(slice.item.value) : number(slice.item.value)} (${slice.pct.toFixed(1)}%)`}
            onKeyDown={e => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                onSelect(slice.item);
              }
            }}
          >
            <title>{`${slice.item.name}: ${unit === "money" ? rupiah(slice.item.value) : number(slice.item.value)} (${slice.pct.toFixed(1)}%)`}</title>
            <path d={describeDonutSlice(105, 105, 96, 36, slice.startAngle, slice.endAngle)} fill={slice.fill} stroke="#ffffff" strokeWidth="0.6" />
            {slice.pct >= 6.5 ? (
              <text
                x={slice.labelPos.x.toFixed(1)}
                y={slice.labelPos.y.toFixed(1)}
                textAnchor="middle"
                dominantBaseline="central"
                fill={slice.isDark ? "#ffffff" : "#334155"}
                fontSize="10.5"
                fontWeight={slice.index === 0 ? "700" : "600"}
                pointerEvents="none"
              >
                {`${slice.pct.toFixed(1).replace(".0", "")}%`}
              </text>
            ) : null}
          </g>
        ))}
        <circle
          cx="105"
          cy="105"
          r="35"
          fill="#ffffff"
          className={styles.donutCenter}
          onClick={onOpenAll}
        >
          <title>Klik untuk melihat seluruh baris pembentuk</title>
        </circle>
      </svg>
      <div className={styles.legend}>
        {slices.map(slice => (
          <button
            type="button"
            className={styles.legendItem}
            key={slice.item.name}
            onClick={() => onSelect(slice.item)}
            title={`Lihat rincian ${slice.item.name}`}
          >
            <i style={{ background: slice.fill }} />
            <span>{slice.item.name}</span>
            <strong>{unit === "money" ? rupiah(slice.item.value) : number(slice.item.value)}</strong>
          </button>
        ))}
      </div>
    </div>
  );
}

function MonthBars({
  values,
  color = "#119cd9",
  onSelectMonth,
}: {
  values: number[];
  color?: string;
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
              {values[i] ? (
                <strong style={{ bottom: `calc(${(values[i] / max) * 100}% + 3px)` }}>
                  {number(values[i])}
                </strong>
              ) : null}
              <i
                style={{
                  height: `${(values[i] / max) * 100}%`,
                  background: color,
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
                    background: divergingPalette[index % divergingPalette.length],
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
            <div className={styles.splitTrackWrap}>
              <div style={{ width: `${Math.max((row.value / max) * 100, row.value ? 3 : 0)}%` }} className={styles.splitTrackFill}>
                {relationTypes.map((key, index) =>
                  values[key] ? (
                    <button
                      key={key}
                      type="button"
                      title={`${row.name} · ${key}: ${number(values[key])} sertifikat`}
                      style={{
                        width: `${(values[key] / Math.max(row.value, 1)) * 100}%`,
                        background: splitPalette[index],
                      }}
                      onClick={() => onSelect(row.name, key)}
                    />
                  ) : null
                )}
              </div>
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

function ProvinceMap({
  items,
  onSelectProvince,
}: {
  items: Value[];
  onSelectProvince: (province: string) => void;
}) {
  const [hovered, setHovered] = useState<Value | null>(null);
  const [focusRegion, setFocusRegion] = useState<"all" | "west">("all");
  const plot = items.filter(item => PROVINCE_COORDS[item.name] && item.value > 0);
  const totalOrders = sum(plot);
  const max = Math.max(1, ...plot.map(item => item.value));
  const min = plot.length ? Math.min(...plot.map(item => item.value)) : 1;
  const byProvince = new Map(plot.map(item => [item.name, item]));
  const viewBox = focusRegion === "west" ? "140 155 370 198" : `0 0 ${MAP_WIDTH} ${MAP_HEIGHT}`;

  return (
    <div className={styles.mapContainer}>
      <div className={styles.mapFrame}>
        <div className={styles.mapControls} role="group" aria-label="Pilih cakupan peta">
          <button
            type="button"
            className={focusRegion === "all" ? styles.mapControlActive : styles.mapControlBtn}
            onClick={() => setFocusRegion("all")}
          >
            Seluruh Indonesia
          </button>
          <button
            type="button"
            className={focusRegion === "west" ? styles.mapControlActive : styles.mapControlBtn}
            onClick={() => setFocusRegion("west")}
          >
            Fokus Jawa & Sumatera
          </button>
        </div>

        {hovered ? (
          <div className={styles.mapTooltip} role="status" aria-live="polite">
            <strong>{hovered.name}</strong>
            <span>
              {number(hovered.value)} order ({((hovered.value / Math.max(totalOrders, 1)) * 100).toFixed(1).replace(".", ",")}%)
            </span>
            <small>Klik untuk membuka tabel sumber ↗</small>
          </div>
        ) : null}

        <svg
          viewBox={viewBox}
          className={styles.mapSvg}
          role="img"
          aria-label="Peta sebaran order kalibrasi per provinsi di Indonesia"
        >
          <rect width={MAP_WIDTH} height={MAP_HEIGHT} fill="#bcbcbc" />

          {/* Neighboring countries (Malaysia, Singapore, Brunei, Timor-Leste, PNG, Philippines, Christmas Island, etc.) */}
          <g fill="#efefef" stroke="#d5d5d5" strokeWidth="0.7" strokeLinejoin="round">
            {NEIGHBOR_PATHS.map(neighbor => (
              <path key={neighbor.name} d={neighbor.d} />
            ))}
          </g>

          {/* Indonesian 1:10m province boundaries */}
          <g stroke="#d4d4d4" strokeWidth="0.85" strokeLinejoin="round">
            {INDONESIA_PROVINCE_PATHS.map(prov => {
              const stat = byProvince.get(prov.name);
              const isHovered = hovered?.name === prov.name;
              return (
                <path
                  key={prov.name}
                  d={prov.d}
                  fill={isHovered ? "#e8f0fe" : "#f7f7f7"}
                  className={stat ? styles.mapProvinceInteractive : undefined}
                  onMouseEnter={stat ? () => setHovered(stat) : undefined}
                  onMouseLeave={stat ? () => setHovered(prev => (prev?.name === prov.name ? null : prev)) : undefined}
                  onClick={stat ? () => onSelectProvince(prov.name) : undefined}
                >
                  <title>
                    {stat
                      ? `${prov.name}: ${number(stat.value)} order (klik untuk lihat tabel sumber)`
                      : prov.name}
                  </title>
                </path>
              );
            })}
          </g>

          {/* Geographic labels (countries, provinces, and seas) */}
          <g textAnchor="middle" pointerEvents="none">
            {MAP_LABELS.map(label => {
              const cls =
                label.type === "country"
                  ? styles.mapCountryLabel
                  : label.type === "countrySmall"
                  ? styles.mapCountrySmallLabel
                  : label.type === "sea"
                  ? styles.mapSeaLabel
                  : styles.mapStateLabel;
              const lines = label.text.split("\n");
              if (lines.length === 1) {
                return (
                  <text key={`${label.text}-${label.x}`} x={label.x} y={label.y} className={cls}>
                    {label.text}
                  </text>
                );
              }
              return (
                <text key={`${label.text}-${label.x}`} x={label.x} y={label.y - 4} className={cls}>
                  {lines.map((line, idx) => (
                    <tspan key={line} x={label.x} dy={idx === 0 ? 0 : 9.5}>
                      {line}
                    </tspan>
                  ))}
                </text>
              );
            })}
          </g>

          {/* Proportional Google Looker Studio translucent blue bubbles plotted at real [lon, lat] */}
          <g>
            {plot.map(item => {
              const coord = PROVINCE_COORDS[item.name];
              const radius = 2.6 + Math.sqrt(item.value / max) * 23.5;
              const isHovered = hovered?.name === item.name;
              return (
                <g
                  key={item.name}
                  className={styles.mapMarker}
                  onClick={() => onSelectProvince(item.name)}
                  onMouseEnter={() => setHovered(item)}
                  onMouseLeave={() => setHovered(prev => (prev?.name === item.name ? null : prev))}
                  onFocus={() => setHovered(item)}
                  onBlur={() => setHovered(prev => (prev?.name === item.name ? null : prev))}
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
                  <circle
                    cx={coord.x}
                    cy={coord.y}
                    r={Math.max(radius, 6)}
                    fill="transparent"
                  />
                  <circle
                    cx={coord.x}
                    cy={coord.y}
                    r={radius.toFixed(1)}
                    fill={isHovered ? "rgba(5, 105, 146, 0.65)" : "rgba(66, 133, 244, 0.45)"}
                    stroke={isHovered ? "#056992" : "#4285f4"}
                    strokeWidth={isHovered ? "2" : "1.35"}
                  />
                </g>
              );
            })}
          </g>
        </svg>

        <div className={styles.mapLegendBar}>
          <div className={styles.mapScale} aria-label={`Skala ukuran gelembung dari ${number(min)} sampai ${number(max)} order`}>
            <span>{number(min)}</span>
            <svg width="38" height="18" viewBox="0 0 38 18" aria-hidden="true">
              <circle cx="6" cy="9" r="2.8" fill="#757575" />
              <circle cx="25" cy="9" r="7.8" fill="#757575" />
            </svg>
            <span>{number(max)}</span>
          </div>
          <span className={styles.mapMetaHint}>
            Klik gelembung pada peta atau pilih provinsi di bawah untuk melihat rincian baris tabel sumber
          </span>
        </div>
      </div>

      <div className={styles.mapChips} aria-label="Pilih provinsi untuk melihat data">
        {plot.map(item => (
          <button
            key={item.name}
            type="button"
            className={styles.mapChip}
            onMouseEnter={() => setHovered(item)}
            onMouseLeave={() => setHovered(prev => (prev?.name === item.name ? null : prev))}
            onClick={() => onSelectProvince(item.name)}
          >
            <i style={{ background: "#056992" }} />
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
  color = "#056992",
  onSelectPerson,
}: {
  people: Person[];
  quarter?: number;
  color?: string;
  onSelectPerson: (personName: string) => void;
}) {
  const values = people
    .map(person => ({
      name: person.name,
      value: quarter === undefined ? person.total : person.quarterly[quarter],
    }))
    .filter(item => item.value > 0);
  return <Bars items={values} color={color} onSelect={item => onSelectPerson(item.name)} />;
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
            color="#dc5b41"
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
          note={`${number(data.paidBillingCount)} kode/baris tagihan unik bertanggal bayar pada 2026. Klik angka atau baris sublingkup untuk melihat tabel tagihan.`}
          onOpen={() =>
            openDrill({
              metric: "pnbp",
              title: "Grand Total Tagihan Bertanggal Bayar 2026",
              description: `Seluruh ${number(data.paidBillingCount)} baris tagihan unik bertanggal bayar yang membentuk Grand Total indikasi PNBP MRQ.`,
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
                description: `Seluruh ${number(data.paidBillingCount)} baris tagihan unik bertanggal bayar yang membentuk Grand Total indikasi PNBP MRQ.`,
                badge: "Grand Total PNBP",
              })
            }
          >
            <small className={styles.grandTotalLabel}>Total tagihan bertanggal bayar ({number(data.paidBillingCount)} tagihan)</small>
            <span className={styles.grandTotal}>{rupiah(data.paidBillingTotal)}</span>
          </button>
          <div className={styles.heatTable} role="table" aria-label="Ringkasan PNBP per sublingkup">
            <div className={styles.heatHead} role="row">
              <span>Sublingkup</span>
              <span>Porsi</span>
              <span>Nilai PNBP</span>
            </div>
            {data.paidBillingByScope.slice(0, 6).map((item, idx) => {
              const maxScope = Math.max(1, data.paidBillingByScope[0]?.value ?? 1);
              const ratio = item.value / maxScope;
              const pct = ((item.value / Math.max(data.paidBillingTotal, 1)) * 100).toFixed(1).replace(".", ",");
              const alpha = (0.1 + ratio * 0.78).toFixed(2);
              const textDark = ratio > 0.62;
              return (
                <button
                  key={item.name}
                  type="button"
                  className={styles.heatRow}
                  onClick={() =>
                    openDrill({
                      metric: "pnbp",
                      scope: item.name,
                      title: `PNBP Sublingkup ${item.name}`,
                      description: `Daftar tagihan bertanggal bayar pada sublingkup ${item.name}.`,
                      badge: `Sublingkup: ${item.name}`,
                    })
                  }
                >
                  <span>{item.name}</span>
                  <small style={{ background: idx === 0 ? "rgba(224, 145, 50, 0.38)" : `rgba(224, 145, 50, ${(0.07 + ratio * 0.24).toFixed(2)})` }}>
                    {pct}%
                  </small>
                  <strong
                    style={{
                      background: `rgba(17, 156, 217, ${alpha})`,
                      color: textDark ? "#ffffff" : "#0f1f32",
                    }}
                  >
                    {rupiah(item.value)}
                  </strong>
                </button>
              );
            })}
          </div>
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
            color="#e09132"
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
            color="#056992"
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
                <i style={{ background: splitPalette[idx] }} /> {rel}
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
            color="#119cd9"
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
          note="Membandingkan permohonan tahun daftar 2026 (petrol biru) dengan sertifikat tahun pengesahan 2026 (terakota). Klik batang untuk rincian."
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
            <span><i style={{ background: comparePalette[0] }} /> Daftar (Permohonan)</span>
            <span><i style={{ background: comparePalette[1] }} /> Sertifikat Disahkan</span>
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
            color="#056992"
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
                <i style={{ background: divergingPalette[i % divergingPalette.length] }} /> {item.name}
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
            color="#056992"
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
            color="#dc5b41"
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
          wide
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
            color="#dc5b41"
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
          note="Peta geografis 38 provinsi Indonesia (Web Mercator EPSG:3857) dengan gelembung proporsional per provinsi. Klik gelembung provinsi pada peta atau tombol provinsi di bawah peta untuk membuka rincian order."
          wide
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
            color="#056992"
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
            color="#4f86a6"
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
              color="#056992"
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
              color="#4f86a6"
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
