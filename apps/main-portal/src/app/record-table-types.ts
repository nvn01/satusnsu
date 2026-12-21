import type { Chart } from "./RecordDiagram";
import type { RecordRow as Row } from "./RecordDrawer";
import type { Facet, NumericFilter, FilterValues, BoundsValues } from "./TableFilters";
import type { AnalysisPeriodData } from "../lib/analysis-period";
import type { QuarterCoverage } from "../lib/quarter-insights";
import type { RecordTableColumn as Column } from "../lib/record-table-layout";
import type { RequestOutcomeContext } from "../lib/request-outcomes";
import type { PostponementPersonCount, PostponementReview } from "../lib/postponement-types";

export type TableData = {
  title: string; dateLabel: string; columns: Column[]; records: Row[];
  total: number; sourceTotal: number; page: number; pageSize: number; undated: number;
  metrics: { label: string; value: number; unit?: string }[];
  chart: Chart;
  quarterCoverage?: QuarterCoverage[];
  nativeChartType?: string;
  presentations?: { value: string; label: string }[];
  facets: Facet[];
  numericFilters: NumericFilter[];
  sourceLabel?: string; grainNote?: string;
  period?: AnalysisPeriodData;
  outcomeContext?: RequestOutcomeContext;
  postponementExecutors?: PostponementPersonCount[];
  postponementReview?: PostponementReview;
};
export type Range = { from: string; to: string };
export type Selection = { all: boolean; ids: Set<string> };
export type ExportScope = "all" | "selected";

export type RecordTableProps = { source: Record<string, string | number>; description: string; badge?: string; initialGroup?: string; initialSelection?: { search: string; filters: FilterValues; bounds: BoundsValues; range: Range; executorName?: string; executorId?: string; stage?: string; eventSort?: string }; explorable?: boolean; onPeriodChange?: (period?: AnalysisPeriodData) => void; onOutcomeContextChange?: (context?: RequestOutcomeContext) => void };
