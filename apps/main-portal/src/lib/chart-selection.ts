type SeriesContext = { seriesGroup?: string; series?: { label: string }[] };

// A renderer may label an unsegmented measure with its unit ("program").
// Only actual source series identify a second filter dimension.
export function chartPointSelection(chart: SeriesContext, category: string, series?: string) {
  return { category, ...(series && chart.seriesGroup && chart.series?.some(item => item.label === series) ? { series } : {}) };
}
