import { Select } from 'antd';
import { useMemo } from 'react';
import { useSilangitItems } from '../../api/silangit';

interface SilangitSelectProps {
  objKey: string;
  value?: string | null;
  onChange?: (value: string) => void;
  disabled?: boolean;
  readOnly?: boolean;
  placeholder?: string;
  allowClear?: boolean;
}

export function SilangitSelect({
  objKey,
  value,
  onChange,
  disabled,
  readOnly,
  placeholder = '—',
  allowClear = false,
}: SilangitSelectProps) {
  const { data: items = [], isLoading } = useSilangitItems(objKey);

  const options = useMemo(
    () =>
      items.map((item) => ({
        value: item.item_save,
        label: item.id_and_label,
      })),
    [items],
  );

  return (
    <Select
      value={value?.trim() ? value : undefined}
      onChange={onChange}
      options={options}
      loading={isLoading}
      disabled={disabled || readOnly}
      placeholder={placeholder}
      allowClear={allowClear && !readOnly}
      showSearch
      optionFilterProp="label"
      style={{ width: '100%' }}
    />
  );
}
