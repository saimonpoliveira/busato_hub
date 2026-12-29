import { Empty } from 'antd';
import { useMemo } from 'react';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Legend,
  Line,
  LineChart,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import type { DataViewResult } from '../../api/dataviewExecute';
import type { ChartAggregation } from '../../types/dashboard';

const CHART_COLORS = ['#0f766e', '#b45309', '#1d4ed8', '#be123c', '#365314', '#0e7490', '#9a3412', '#4338ca'];

export type ChartKind = 'BAR' | 'BAR_STACKED' | 'LINE' | 'PIE' | string;

interface DashboardWidgetChartProps {
  result: DataViewResult;
  chartKind?: string;
  aggregation?: string;
  categoryField?: string;
  valueField?: string;
  valueFields?: string[];
  /** Altura do gráfico em pixels (padrão 240). */
  height?: number;
}

interface AccBucket {
  sum: number;
  count: number;
  max: number;
  min: number;
}

export interface ChartSeriesModel {
  rows: Record<string, string | number>[];
  seriesKeys: string[];
}

function isNumeric(value: unknown): boolean {
  if (typeof value === 'number') {
    return Number.isFinite(value);
  }
  if (typeof value === 'boolean' || value == null) {
    return false;
  }
  const text = String(value).trim();
  if (text === '') {
    return false;
  }
  return Number.isFinite(Number(text));
}

function toNumber(value: unknown): number {
  if (typeof value === 'number') {
    return Number.isFinite(value) ? value : 0;
  }
  const n = Number(String(value ?? '').trim());
  return Number.isFinite(n) ? n : 0;
}

function formatLabel(value: unknown): string {
  if (value == null) {
    return '(vazio)';
  }
  if (typeof value === 'object') {
    return JSON.stringify(value);
  }
  const text = String(value).trim();
  return text === '' ? '(vazio)' : text;
}

function normalizeAggregation(value?: string): ChartAggregation {
  const normalized = String(value ?? 'SUM').trim().toUpperCase();
  switch (normalized) {
    case 'COUNT':
    case 'AVG':
    case 'MAX':
    case 'MIN':
    case 'SUM':
      return normalized;
    default:
      return 'SUM';
  }
}

function findColumnIndex(columns: string[], name?: string) {
  const trimmed = name?.trim();
  if (!trimmed) {
    return -1;
  }
  return columns.findIndex((column) => column.toLowerCase() === trimmed.toLowerCase());
}

function resolveValueFields(
  columns: string[],
  rows: unknown[][],
  categoryIndex: number,
  valueFields?: string[],
  valueField?: string,
): string[] {
  const requested = (valueFields && valueFields.length > 0
    ? valueFields
    : valueField
      ? [valueField]
      : [])
    .map((name) => name.trim())
    .filter(Boolean);

  if (requested.length > 0) {
    const resolved: string[] = [];
    const seen = new Set<string>();
    for (const name of requested) {
      const index = findColumnIndex(columns, name);
      if (index < 0) {
        continue;
      }
      const key = columns[index];
      const lower = key.toLowerCase();
      if (seen.has(lower)) {
        continue;
      }
      seen.add(lower);
      resolved.push(key);
    }
    return resolved;
  }

  let numericIndex = -1;
  for (let i = 0; i < columns.length; i += 1) {
    if (i === categoryIndex) {
      continue;
    }
    const sample = rows.find((row) => row[i] != null && String(row[i]).trim() !== '');
    if (!sample) {
      continue;
    }
    if (isNumeric(sample[i])) {
      numericIndex = i;
      break;
    }
  }
  if (numericIndex >= 0) {
    return [columns[numericIndex]];
  }
  if (columns.length > 1) {
    const fallback = categoryIndex === 0 ? 1 : 0;
    return [columns[fallback]];
  }
  return [];
}

function finishBucket(bucket: AccBucket, aggregation: ChartAggregation): number {
  switch (aggregation) {
    case 'COUNT':
      return bucket.count;
    case 'AVG':
      return bucket.count === 0 ? 0 : bucket.sum / bucket.count;
    case 'MAX':
      return bucket.count === 0 ? 0 : bucket.max;
    case 'MIN':
      return bucket.count === 0 ? 0 : bucket.min;
    case 'SUM':
    default:
      return bucket.sum;
  }
}

function emptyBucket(): AccBucket {
  return {
    sum: 0,
    count: 0,
    max: Number.NEGATIVE_INFINITY,
    min: Number.POSITIVE_INFINITY,
  };
}

function accumulate(bucket: AccBucket, numeric: number) {
  bucket.sum += numeric;
  bucket.count += 1;
  bucket.max = Math.max(bucket.max, numeric);
  bucket.min = Math.min(bucket.min, numeric);
}

/** Monta séries por categoria a partir do resultado da visão. */
export function buildChartSeries(
  result: DataViewResult,
  categoryField?: string,
  valueFields?: string[],
  valueField?: string,
  aggregation?: string,
): ChartSeriesModel {
  const agg = normalizeAggregation(aggregation);
  if (result.columns.length === 0) {
    return { rows: [], seriesKeys: [] };
  }

  let categoryIndex = findColumnIndex(result.columns, categoryField);
  if (categoryIndex < 0) {
    let labelIndex = -1;
    for (let i = 0; i < result.columns.length; i += 1) {
      const sample = result.rows.find((row) => row[i] != null && String(row[i]).trim() !== '');
      if (!sample) {
        continue;
      }
      if (!isNumeric(sample[i])) {
        labelIndex = i;
        break;
      }
    }
    categoryIndex = labelIndex >= 0 ? labelIndex : 0;
  }

  if (agg === 'COUNT') {
    const buckets = new Map<string, AccBucket>();
    for (const row of result.rows) {
      const name = formatLabel(row[categoryIndex]);
      const current = buckets.get(name) ?? emptyBucket();
      current.count += 1;
      buckets.set(name, current);
    }
    return {
      seriesKeys: ['value'],
      rows: Array.from(buckets.entries()).map(([name, bucket]) => ({
        name,
        value: finishBucket(bucket, 'COUNT'),
      })),
    };
  }

  const seriesNames = resolveValueFields(
    result.columns,
    result.rows,
    categoryIndex,
    valueFields,
    valueField,
  );

  if (seriesNames.length === 0) {
    const buckets = new Map<string, AccBucket>();
    for (const row of result.rows) {
      const name = formatLabel(row[categoryIndex]);
      const current = buckets.get(name) ?? emptyBucket();
      current.count += 1;
      buckets.set(name, current);
    }
    return {
      seriesKeys: ['value'],
      rows: Array.from(buckets.entries()).map(([name, bucket]) => ({
        name,
        value: finishBucket(bucket, 'COUNT'),
      })),
    };
  }

  const seriesIndexes = seriesNames.map((name) => findColumnIndex(result.columns, name));
  const categoryBuckets = new Map<string, AccBucket[]>();

  for (const row of result.rows) {
    const name = formatLabel(row[categoryIndex]);
    let buckets = categoryBuckets.get(name);
    if (!buckets) {
      buckets = seriesNames.map(() => emptyBucket());
      categoryBuckets.set(name, buckets);
    }
    seriesIndexes.forEach((index, seriesPos) => {
      if (index < 0) {
        return;
      }
      accumulate(buckets![seriesPos], toNumber(row[index]));
    });
  }

  const seriesKeys = seriesNames.length === 1 ? ['value'] : seriesNames;
  const rows = Array.from(categoryBuckets.entries()).map(([name, buckets]) => {
    const point: Record<string, string | number> = { name };
    buckets.forEach((bucket, index) => {
      const key = seriesKeys[index] ?? seriesNames[index];
      point[key] = finishBucket(bucket, agg);
    });
    return point;
  });

  return { rows, seriesKeys };
}

/** Compatível com o preview antigo de uma série. */
export function buildChartPoints(
  result: DataViewResult,
  categoryField?: string,
  valueField?: string,
  aggregation?: string,
  valueFields?: string[],
) {
  const model = buildChartSeries(result, categoryField, valueFields, valueField, aggregation);
  return model.rows.map((row) => ({
    name: String(row.name),
    value: Number(row[model.seriesKeys[0]] ?? 0),
  }));
}

export function DashboardWidgetChart({
  result,
  chartKind = 'BAR',
  aggregation = 'SUM',
  categoryField,
  valueField,
  valueFields,
  height = 240,
}: DashboardWidgetChartProps) {
  const model = useMemo(
    () => buildChartSeries(result, categoryField, valueFields, valueField, aggregation),
    [result, categoryField, valueFields, valueField, aggregation],
  );

  const kind = (chartKind || 'BAR').toUpperCase() as ChartKind;
  const stacked = kind === 'BAR_STACKED';
  const pieData = model.rows.map((row) => ({
    name: String(row.name),
    value: Number(row[model.seriesKeys[0]] ?? 0),
  }));

  if (model.rows.length === 0 || model.seriesKeys.length === 0) {
    return (
      <Empty
        image={Empty.PRESENTED_IMAGE_SIMPLE}
        description="Sem dados suficientes para montar o gráfico. Confira as colunas categoria/valor do card."
      />
    );
  }

  if (kind === 'PIE') {
    return (
      <div style={{ width: '100%', height }}>
        <ResponsiveContainer>
          <PieChart>
            <Pie
              data={pieData}
              dataKey="value"
              nameKey="name"
              cx="50%"
              cy="50%"
              outerRadius={Math.max(48, height * 0.33)}
              label={height >= 200 ? ({ name, percent }) => `${name} (${((percent ?? 0) * 100).toFixed(0)}%)` : false}
            >
              {pieData.map((_, index) => (
                <Cell key={index} fill={CHART_COLORS[index % CHART_COLORS.length]} />
              ))}
            </Pie>
            <Tooltip />
            {height >= 200 && <Legend />}
          </PieChart>
        </ResponsiveContainer>
      </div>
    );
  }

  if (kind === 'LINE') {
    return (
      <div style={{ width: '100%', height }}>
        <ResponsiveContainer>
          <LineChart data={model.rows} margin={{ top: 8, right: 12, left: 0, bottom: 0 }}>
            <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
            <XAxis dataKey="name" tick={{ fontSize: 12 }} />
            <YAxis tick={{ fontSize: 12 }} />
            <Tooltip />
            {model.seriesKeys.length > 1 && <Legend />}
            {model.seriesKeys.map((key, index) => (
              <Line
                key={key}
                type="monotone"
                dataKey={key}
                name={key === 'value' ? 'Valor' : key}
                stroke={CHART_COLORS[index % CHART_COLORS.length]}
                strokeWidth={2}
                dot={false}
              />
            ))}
          </LineChart>
        </ResponsiveContainer>
      </div>
    );
  }

  return (
    <div style={{ width: '100%', height }}>
      <ResponsiveContainer>
        <BarChart data={model.rows} margin={{ top: 8, right: 12, left: 0, bottom: 0 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
          <XAxis dataKey="name" tick={{ fontSize: 12 }} />
          <YAxis tick={{ fontSize: 12 }} />
          <Tooltip />
          {model.seriesKeys.length > 1 && <Legend />}
          {model.seriesKeys.map((key, index) => (
            <Bar
              key={key}
              dataKey={key}
              name={key === 'value' ? 'Valor' : key}
              fill={CHART_COLORS[index % CHART_COLORS.length]}
              stackId={stacked ? 'stack' : undefined}
              radius={stacked ? undefined : [2, 2, 0, 0]}
            />
          ))}
        </BarChart>
      </ResponsiveContainer>
    </div>
  );
}
