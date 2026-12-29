import { Descriptions, type DescriptionsProps } from 'antd';
import type { ReactNode } from 'react';

export interface PropertyGridItem {
  key: string;
  label: ReactNode;
  children: ReactNode;
  span?: number;
}

export interface PropertyGridProps {
  items: PropertyGridItem[];
  columns?: number;
  size?: DescriptionsProps['size'];
  bordered?: boolean;
}

export function PropertyGrid({
  items,
  columns = 2,
  size = 'small',
  bordered = true,
}: PropertyGridProps) {
  return (
    <Descriptions
      className="property-grid"
      bordered={bordered}
      size={size}
      column={columns}
      items={items.map(({ key, label, children, span }) => ({
        key,
        label,
        children,
        span,
      }))}
    />
  );
}
