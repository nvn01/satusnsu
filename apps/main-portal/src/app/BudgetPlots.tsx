import { budgetAxis, budgetMoney, budgetNumber, budgetReportedPercent, type BudgetOutput, type BudgetYear } from "../lib/budget-insights";
import styles from "./budget-insights.module.css";

function Axis({ ticks, maximum, percent = false }: { ticks: number[]; maximum: number; percent?: boolean }) {
  return <div className={styles.axis} aria-hidden="true">{ticks.map((tick, index) => <span key={tick} style={{ left: tick / maximum * 100 + "%", transform: index === 0 ? "none" : index === ticks.length - 1 ? "translateX(-100%)" : "translateX(-50%)" }}>{percent ? tick + "%" : tick === 0 ? "Rp 0" : "Rp " + budgetNumber(tick / 1e9, Number.isInteger(tick / 1e9) ? 0 : 1) + " miliar"}</span>)}</div>;
}

function Marks({ first, second, maximum, ticks, label, secondKind = "line", percent = false }: { first: number | null; second: number | null; maximum: number; ticks: number[]; label: string; secondKind?: "line" | "dot" | "bar"; percent?: boolean }) {
  const x = (value: number) => 8 + value / maximum * 584;
  return <svg className={styles.marks} role="img" aria-label={label} width="100%" height="56" viewBox="0 0 600 56" preserveAspectRatio="none" data-baseline="0" data-maximum={maximum}>
    <title>{label}</title>
    {ticks.map(tick => <line key={tick} className={styles.grid} x1={x(tick)} x2={x(tick)} y1="0" y2="56" />)}
    {first !== null && <g data-series={percent ? "serapan" : "pagu"} data-value={first}>{percent ? <><line className={styles.blueLine} x1="8" x2={x(first)} y1="14" y2="14" /><line className={styles.bluePoint} x1={x(first)} x2={x(first)} y1="14" y2="14" /></> : <rect className={styles.blue} x="8" y="6" width={x(first) - 8} height="16" />}</g>}
    {second !== null && <g data-series={percent ? "output" : secondKind === "bar" ? "penggunaan" : "blokir"} data-value={second}>
      {secondKind === "bar" ? <rect className={styles.usage} x="8" y="34" width={x(second) - 8} height="14" /> : <><line className={percent ? styles.outputLine : styles.blockedLine} x1="8" x2={x(second)} y1="41" y2="41" />{secondKind === "dot" ? <line className={styles.outputPoint} x1={x(second)} x2={x(second)} y1="41" y2="41" /> : <rect className={styles.blocked} x={x(second) - 3} y="37" width="6" height="8" />}</>}
    </g>}
  </svg>;
}

export function AllocationPlot({ rows }: { rows: BudgetOutput[] }) {
  const ticks = budgetAxis(Math.max(0, ...rows.flatMap(row => [row.pagu ?? 0, row.blocked ?? 0]))), maximum = ticks.at(-1)!;
  return <div data-budget-plot="allocation">
    <div className={styles.legend}><span><i className={styles.paguKey} />Pagu</span><span><i className={styles.blockedKey} />Blokir tercatat</span></div>
    {rows.map(row => <section className={styles.plotRow} key={row.id} data-ro={row.roNumber}>
      <h3>RO {row.roNumber} <span>{row.label}</span></h3>
      <div className={styles.values}><span>Pagu <strong>{budgetMoney(row.pagu)}</strong></span><span>Blokir <strong>{row.blocked === null ? "Belum dicantumkan" : budgetMoney(row.blocked)}</strong></span></div>
      <Marks first={row.pagu} second={row.blocked} maximum={maximum} ticks={ticks} label={`RO ${row.roNumber}. Pagu ${budgetMoney(row.pagu)}. Blokir ${row.blocked === null ? "belum dicantumkan" : budgetMoney(row.blocked)}.`} />
    </section>)}
    <Axis ticks={ticks} maximum={maximum} />
  </div>;
}

export function OutputPlot({ rows }: { rows: BudgetOutput[] }) {
  const maximum = Math.max(100, ...rows.flatMap(row => [row.absorptionPercent ?? 0, row.outputPercent ?? 0]));
  const ticks = maximum === 100 ? [0, 25, 50, 75, 100] : [0, maximum / 4, maximum / 2, maximum * .75, maximum];
  return <div data-budget-plot="output">
    <div className={styles.legend}><span><i className={styles.absorptionKey} />Serapan</span><span><i className={styles.outputKey} />Capaian output</span></div>
    {rows.map(row => <section className={styles.plotRow} key={row.id} data-ro={row.roNumber}>
      <h3>RO {row.roNumber} <span>{row.actualCount === null ? `Target ${row.targetCount === null ? "belum diisi" : budgetNumber(row.targetCount)} ${row.outputUnit}; jumlah aktual belum dicantumkan` : `${budgetNumber(row.actualCount)} dari ${row.targetCount === null ? "target belum diisi" : budgetNumber(row.targetCount)} ${row.outputUnit}`}</span></h3>
      <div className={styles.values}><span>Serapan <strong>{budgetReportedPercent(row.absorptionPercent)}</strong></span><span>Output <strong>{budgetReportedPercent(row.outputPercent)}</strong></span></div>
      <Marks first={row.absorptionPercent} second={row.outputPercent} maximum={maximum} ticks={ticks} percent secondKind="dot" label={`RO ${row.roNumber}. Serapan ${budgetReportedPercent(row.absorptionPercent)}. Capaian output ${budgetReportedPercent(row.outputPercent)}, sesuai laporan.`} />
    </section>)}
    <Axis ticks={ticks} maximum={maximum} percent />
  </div>;
}

export function AnnualBudgetPlot({ rows }: { rows: BudgetYear[] }) {
  const ticks = budgetAxis(Math.max(0, ...rows.flatMap(row => [row.pagu ?? 0, row.usage ?? 0]))), maximum = ticks.at(-1)!;
  return <div data-budget-plot="annual"><div className={styles.legend}><span><i className={styles.paguKey} />Pagu PNBP</span><span><i className={styles.usageKey} />Penggunaan PNBP</span></div>{rows.map(row => <section className={styles.annualRow} key={row.year} data-year={row.year}><h3>{row.year}</h3><div className={styles.values}><span>Pagu <strong>{row.paguSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.pagu)}</strong></span><span>Penggunaan <strong>{row.usageSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.usage)}</strong></span></div><Marks first={row.paguSources.length > 1 ? null : row.pagu} second={row.usageSources.length > 1 ? null : row.usage} maximum={maximum} ticks={ticks} secondKind="bar" label={`Anggaran PNBP ${row.year}. Pagu ${budgetMoney(row.pagu)}. Penggunaan ${budgetMoney(row.usage)}.`} /></section>)}<Axis ticks={ticks} maximum={maximum} /></div>;
}
