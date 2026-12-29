import type { CSSProperties } from 'react';
import type { DashboardWidgetView } from '../../types/dashboard';
import { DashboardWidgetTile } from './DashboardWidgetTile';

const GRID_COLUMNS = 12;

interface DashboardGridProps {
  widgets: DashboardWidgetView[];
}

function usesExplicitLayout(widgets: DashboardWidgetView[]) {
  return widgets.some(
    (widget) => widget.col > 0 || widget.row > 0 || widget.col_span > 1 || widget.row_span > 1,
  );
}

function tileStyle(widget: DashboardWidgetView, explicit: boolean): CSSProperties {
  const colSpan = Math.min(Math.max(widget.col_span || 1, 1), GRID_COLUMNS);
  const rowSpan = Math.max(widget.row_span || 1, 1);
  const baseMinHeight = 140 * rowSpan;
  const minHeight = widget.card_type === 'PIVOT' ? Math.max(baseMinHeight, 420) : baseMinHeight;

  if (!explicit) {
    return {
      gridColumn: `span ${colSpan}`,
      gridRow: `span ${rowSpan}`,
      minHeight,
    };
  }

  const colStart = Math.min(Math.max(widget.col, 0), GRID_COLUMNS - 1) + 1;
  const rowStart = Math.max(widget.row, 0) + 1;
  return {
    gridColumn: `${colStart} / span ${colSpan}`,
    gridRow: `${rowStart} / span ${rowSpan}`,
    minHeight,
  };
}

export function DashboardGrid({ widgets }: DashboardGridProps) {
  const explicit = usesExplicitLayout(widgets);

  return (
    <div
      style={{
        display: 'grid',
        gridTemplateColumns: `repeat(${GRID_COLUMNS}, minmax(0, 1fr))`,
        gap: 16,
        alignItems: 'stretch',
      }}
    >
      {widgets.map((widget) => (
        <div
          key={widget.id}
          style={{
            ...tileStyle(widget, explicit),
            display: 'flex',
            flexDirection: 'column',
            height: '100%',
          }}
        >
          <DashboardWidgetTile widget={widget} />
        </div>
      ))}
    </div>
  );
}
