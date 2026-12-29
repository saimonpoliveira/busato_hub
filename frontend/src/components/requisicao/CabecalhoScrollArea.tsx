import { useLayoutEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react';

const ROW_TOP_TOLERANCE_PX = 2;
const SCROLL_BOTTOM_BUFFER_PX = 4;

export const CABECALHO_FIELDS_COL_SELECTOR = '.requisicao-cabecalho-fields > .ant-row > .ant-col';

function groupElementsByVisualRow(elements: HTMLElement[], containerTop: number): Map<number, HTMLElement[]> {
  const grouped = new Map<number, HTMLElement[]>();

  for (const element of elements) {
    const relTop = Math.round(element.getBoundingClientRect().top - containerTop);
    let groupKey = relTop;

    for (const key of grouped.keys()) {
      if (Math.abs(key - relTop) <= ROW_TOP_TOLERANCE_PX) {
        groupKey = key;
        break;
      }
    }

    const list = grouped.get(groupKey) ?? [];
    list.push(element);
    grouped.set(groupKey, list);
  }

  return grouped;
}

function measureMaxHeightByRows(
  container: HTMLElement,
  rowSelector: string,
  maxLines: number,
): number | undefined {
  const rowElements = [...container.querySelectorAll(rowSelector)] as HTMLElement[];
  if (!rowElements.length) return undefined;

  const containerTop = container.getBoundingClientRect().top;
  const grouped = groupElementsByVisualRow(rowElements, containerTop);
  const sortedTops = [...grouped.keys()].sort((a, b) => a - b);
  const lastVisibleTop = sortedTops[Math.min(maxLines, sortedTops.length) - 1];
  if (lastVisibleTop === undefined) return undefined;

  const visibleRows = grouped.get(lastVisibleTop) ?? [];
  const bottom = Math.max(
    ...visibleRows.map((row) => row.getBoundingClientRect().bottom - containerTop),
  );

  return Math.ceil(bottom) + SCROLL_BOTTOM_BUFFER_PX;
}

export interface CabecalhoScrollAreaProps {
  children: ReactNode;
  measureKey?: string | number;
  maxLines?: number;
  rowSelector?: string;
}

export function CabecalhoScrollArea({
  children,
  measureKey,
  maxLines = 0,
  rowSelector,
}: CabecalhoScrollAreaProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [scrollStyle, setScrollStyle] = useState<CSSProperties | undefined>();

  useLayoutEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const updateScrollStyle = () => {
      let maxHeight: number | undefined;

      if (maxLines > 0 && rowSelector) {
        maxHeight = measureMaxHeightByRows(container, rowSelector, maxLines);
      }

      if (!maxHeight) {
        setScrollStyle(undefined);
        return;
      }

      setScrollStyle({
        maxHeight,
        overflowY: 'auto',
        overflowX: 'hidden',
        boxSizing: 'border-box',
      });
    };

    updateScrollStyle();

    const frame = window.requestAnimationFrame(updateScrollStyle);

    const observer = new ResizeObserver(updateScrollStyle);
    observer.observe(container);

    const rowHost = container.querySelector('.ant-row, .property-grid');
    if (rowHost) {
      observer.observe(rowHost);
    }

    window.addEventListener('resize', updateScrollStyle);

    return () => {
      window.cancelAnimationFrame(frame);
      observer.disconnect();
      window.removeEventListener('resize', updateScrollStyle);
    };
  }, [maxLines, measureKey, rowSelector]);

  return (
    <div ref={containerRef} className="requisicao-cabecalho-scroll" style={scrollStyle}>
      {children}
    </div>
  );
}
