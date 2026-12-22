import { budgetAxis, budgetMoney, budgetNumber, budgetPercent, budgetReportedPercent, type BudgetOutput, type BudgetUsageEstimate, type BudgetYear } from "../lib/budget-insights";
import styles from "./budget-insights.module.css";

export function BudgetRoPlot({ rows }: { rows: BudgetOutput[] }) {
  return <div className={styles.roPlot} role="img" aria-label="Persentase serapan anggaran dan realisasi output per RO">
    <div className={styles.legend}><span><i className={styles.paguKey} />Serapan</span><span><i className={styles.outputKey} />Output</span></div>
    {rows.map(row => <div className={styles.roPlotRow} key={row.id}><strong title={row.label}>RO {row.roNumber} · {row.label}</strong><div><span className={styles.roTrack}><i style={{width:`${row.absorptionPercent ?? 0}%`}} /></span><span>{row.absorptionPercent === null ? "—" : budgetReportedPercent(row.absorptionPercent)}</span></div><div><span className={styles.roTrack}><i data-output style={{width:`${row.outputPercent ?? 0}%`}} /></span><span>{row.outputPercent === null ? "—" : budgetReportedPercent(row.outputPercent)}</span></div></div>)}
    <div className={styles.roAxis}><span>0%</span><span>100%</span></div>
  </div>;
}

export function AnnualBudgetPlot({ rows, estimate }: { rows: BudgetYear[]; estimate: BudgetUsageEstimate | null }) {
  const values = rows.map(row => { const projected = estimate?.year === row.year ? estimate : null; return { row, estimated: !!projected, usage: projected?.usage ?? row.usage, percent: projected?.usagePercent ?? (row.pairState === "complete" ? row.usagePercent : null) }; });
  const ticks = budgetAxis(Math.max(0, ...values.flatMap(({ row, usage }) => [row.pagu ?? 0, usage ?? 0]))), maximum = ticks.at(-1)!;
  const x = (value: number) => 8 + value / maximum * 584;
  return <div className={styles.annualPlot} data-budget-plot="annual">
    <div className={styles.legend}><span><i className={styles.paguKey} />Pagu</span><span><i className={styles.usageKey} />Penggunaan</span></div>
    {values.map(({ row, usage, estimated, percent }) => <section className={styles.annualRow} key={row.year} data-year={row.year} data-usage-basis={estimated ? "ro-estimate" : "source"}>
      <h3>{row.year}</h3>
      <div className={styles.values}><span>Pagu <strong>{row.paguSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.pagu)}</strong></span><span>{estimated ? "Estimasi penggunaan dari RO" : "Penggunaan"} <strong>{row.usageSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(usage)}</strong>{percent != null && <> · {budgetPercent(percent)} dari pagu</>}</span></div>
      <svg className={styles.marks} role="img" aria-label={`Anggaran PNBP ${row.year}. Pagu ${budgetMoney(row.pagu)}. ${estimated ? "Estimasi penggunaan dari RO" : "Penggunaan"} ${budgetMoney(usage)}.`} width="100%" height="66" viewBox="0 0 600 66" preserveAspectRatio="none" data-baseline="0" data-maximum={maximum}>
        {ticks.map(tick => <line key={tick} className={styles.grid} x1={x(tick)} x2={x(tick)} y1="0" y2="66" />)}
        {row.pagu !== null && row.paguSources.length <= 1 && <rect data-series="pagu" data-value={row.pagu} className={styles.blue} x="8" y="9" width={x(row.pagu) - 8} height="16" />}
        {usage !== null && row.usageSources.length <= 1 && <rect data-series="penggunaan" data-value={usage} data-estimated={estimated} className={styles.usage} x="8" y="39" width={x(usage) - 8} height="16" />}
      </svg>
    </section>)}
    <div className={styles.axis} aria-hidden="true">{ticks.map((tick, index) => <span key={tick} style={{ left: tick / maximum * 100 + "%", transform: index === 0 ? "none" : index === ticks.length - 1 ? "translateX(-100%)" : "translateX(-50%)" }}>{tick === 0 ? "Rp 0" : "Rp " + budgetNumber(tick / 1e9, Number.isInteger(tick / 1e9) ? 0 : 1) + " miliar"}</span>)}</div>
  </div>;
}
