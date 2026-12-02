import { CopyOutlined, DeleteOutlined, EditOutlined } from '@ant-design/icons';
import { Button, Space } from 'antd';
import type { ICellRendererParams } from 'ag-grid-community';

export interface CrudGridContext {
  onEdit: (row: Record<string, unknown>) => void;
  onDelete: (row: Record<string, unknown>) => void;
  canDeleteRow: (row: Record<string, unknown>) => boolean;
  getDeleteBlockMessage: (row: Record<string, unknown>) => string;
  canEditRow: (row: Record<string, unknown>) => boolean;
  getEditBlockMessage: (row: Record<string, unknown>) => string;
  onDuplicate?: (row: Record<string, unknown>) => void;
}

export function ActionsCellRenderer(props: ICellRendererParams<Record<string, unknown>, unknown, CrudGridContext>) {
  const { data, context } = props;
  if (!data || !context) return null;

  const deletable = context.canDeleteRow(data);
  const editable = context.canEditRow(data);

  return (
    <Space>
      <Button
        size="small"
        icon={<EditOutlined />}
        disabled={!editable}
        title={editable ? 'Editar' : context.getEditBlockMessage(data)}
        onClick={() => context.onEdit(data)}
      />
      {context.onDuplicate && (
        <Button
          size="small"
          icon={<CopyOutlined />}
          title="Duplicar"
          onClick={() => context.onDuplicate?.(data)}
        />
      )}
      <Button
        size="small"
        danger
        icon={<DeleteOutlined />}
        disabled={!deletable}
        title={deletable ? 'Excluir' : context.getDeleteBlockMessage(data)}
        onClick={() => context.onDelete(data)}
      />
    </Space>
  );
}
