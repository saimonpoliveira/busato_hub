import type { CSSProperties, MouseEventHandler, ReactNode } from 'react';

interface AgGridContainerProps {
  height: number | string;
  children: ReactNode;
  style?: CSSProperties;
  className?: string;
  onMouseDown?: MouseEventHandler<HTMLDivElement>;
}

export function AgGridContainer({ height, children, style, className, onMouseDown }: AgGridContainerProps) {
  return (
    <div
      className={className ? `ag-grid-container ${className}` : 'ag-grid-container'}
      style={{ height, width: '100%', ...style }}
      onMouseDown={onMouseDown}
    >
      {children}
    </div>
  );
}
