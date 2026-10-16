"use client";

import styles from "./maintenance-estimate-chart.module.css";

type Point = { label: string; value: number; missing?: boolean };
type Props = {
  title: string;
  categoryLabel?: string;
  points: Point[];
  onPoint?: (category: string) => void;
  selection?: { category: string; series?: string } | null;
};

const rupiah = (value: number) => `Rp ${value.toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;
const tick = (value: number) => `Rp ${value.toLocaleString("id-ID", { notation: "compact", maximumFractionDigits: 1 })}`;
const missing = (point: Point) => !!point.missing || !Number.isFinite(point.value);

export default function MaintenanceEstimateChart({ title, categoryLabel = "Pekerjaan pemeliharaan", points, onPoint, selection }: Props) {
  // Keep the original category key for drill-down, including zero and missing rows.
  const rows = points.map((point, index) => ({ point, index })).sort((a, b) => Number(missing(a.point)) - Number(missing(b.point)) || (missing(a.point) ? 0 : b.point.value - a.point.value) || a.index - b.index);
  const maximum = Math.max(0, ...points.filter(point => !missing(point)).map(point => point.value));
  const magnitude = maximum > 0 ? 10 ** Math.floor(Math.log10(maximum)) : 1;
  const domain = maximum > 0 ? Math.ceil(maximum / magnitude) * magnitude : 1;
  const ticks = maximum > 0 ? [0, .5, 1] : [0];
  const grid = maximum > 0 ? [0, .25, .5, .75, 1] : [0];

  return <div className={styles.chart} data-maintenance-estimates data-visual-type="bar" data-estimate-domain={domain} role="group" aria-label={title}>
    <div className={styles.axis} aria-hidden="true">
      <span className={styles.categoryHeading}>{categoryLabel}</span>
      <div className={styles.scale}>{ticks.map(position => <span key={position} style={{ left: `${position * 100}%` }} data-position={position}>{tick(position * domain)}</span>)}</div>
      <span className={styles.amountHeading}>Estimasi (Rp)</span>
    </div>
    <div className={styles.rows} role="list">
      {rows.map(({ point }) => {
        const absent = missing(point);
        const amount = absent ? "Belum diisi" : rupiah(point.value);
        const state = {
          "data-chart-category": point.label,
          "data-value-state": absent ? "missing" : point.value === 0 ? "zero" : "recorded",
          "data-estimate-value": absent ? undefined : point.value,
          "data-selected": selection ? selection.category === point.label : undefined,
        };
        const content = <>
          <span className={styles.label} data-estimate-label>{point.label}</span>
          <span className={styles.track} aria-hidden="true">
            {grid.map(position => <b key={position} className={styles.gridline} style={{ left: `${position * 100}%` }} data-baseline={position === 0 || undefined} />)}
            {!absent && <i className={styles.bar} data-estimate-bar style={{ width: `${point.value / domain * 100}%` }} />}
          </span>
          <strong className={styles.amount} data-estimate-amount>{amount}</strong>
        </>;
        return <div key={point.label} role="listitem" data-estimate-row>
          {onPoint ? <button type="button" className={styles.row} {...state} aria-label={`${point.label}. Estimasi: ${amount}`} title={`${point.label}: ${amount}`} onClick={event => { event.stopPropagation(); onPoint(point.label); }}>{content}</button> : <div className={styles.row} {...state}>{content}</div>}
        </div>;
      })}
    </div>
    <p className={styles.note}>Estimasi pada sumber, bukan realisasi pengeluaran. Rp 0 yang tercatat tidak memastikan pekerjaan tanpa biaya. “Belum diisi” tidak digambar sebagai nol.</p>
  </div>;
}
