export type CardType = 'METRIC' | 'TABLE' | 'CHART' | 'LIST' | 'PIVOT';
export type ChartKind = 'BAR' | 'BAR_STACKED' | 'LINE' | 'PIE';
export type ChartAggregation = 'SUM' | 'COUNT' | 'AVG' | 'MAX' | 'MIN';

export interface DashboardBoardSummary {
  id: number;
  name: string;
  description: string;
  enabled: boolean;
}

export interface DashboardWidgetView {
  id: number;
  title: string;
  ordinal: number;
  col: number;
  row: number;
  col_span: number;
  row_span: number;
  card_id: number;
  card_name: string;
  card_type: CardType | string;
  card_description: string;
  chart_kind?: ChartKind | string;
  chart_aggregation?: ChartAggregation | string;
  category_field?: string;
  value_field?: string;
  value_fields?: string[];
  dataview_id: number | null;
  dataview_name: string;
}

export interface DashboardView {
  id: number;
  name: string;
  description: string;
  widgets: DashboardWidgetView[];
}
