import { App, DatePicker } from 'antd';
import type { Dayjs } from 'dayjs';
import { useCallback, useRef, useState, type CSSProperties } from 'react';
import {
  DATE_FORMAT,
  formatTypedDate,
  parseDateValue,
  parseTypedDate,
} from './dateInputParsing';

export interface FlexibleDatePickerProps {
  value?: Dayjs | null;
  onChange?: (value: Dayjs | null) => void;
  disabled?: boolean;
  readOnly?: boolean;
  allowClear?: boolean;
  autoFocus?: boolean;
  placeholder?: string;
  style?: CSSProperties;
  className?: string;
  popupClassName?: string;
  getPopupContainer?: () => HTMLElement;
  initialOpen?: boolean;
  onAfterCommit?: () => void;
  onBlurWithoutCommit?: () => void;
  onKeyDown?: (event: React.KeyboardEvent<HTMLElement>) => void;
  invalidDateMessage?: string;
}

const DEFAULT_INVALID_DATE_MESSAGE = 'Data inválida.';

export function FlexibleDatePicker({
  value = null,
  onChange,
  disabled,
  readOnly,
  allowClear = true,
  autoFocus,
  placeholder = DATE_FORMAT,
  style,
  className,
  popupClassName,
  getPopupContainer,
  initialOpen = false,
  onAfterCommit,
  onBlurWithoutCommit,
  onKeyDown,
  invalidDateMessage = DEFAULT_INVALID_DATE_MESSAGE,
}: FlexibleDatePickerProps) {
  const { modal } = App.useApp();
  const [open, setOpen] = useState(initialOpen);
  const selectingRef = useRef(false);
  const committedRef = useRef(false);
  const skipNextBlurRef = useRef(false);

  const commitTypedValue = useCallback(
    (rawValue: string): boolean => {
      const parsed = parseTypedDate(rawValue);
      if (rawValue.trim() !== '' && !parsed) {
        return false;
      }

      committedRef.current = true;
      onChange?.(parsed);
      setOpen(false);
      onAfterCommit?.();
      return true;
    },
    [onAfterCommit, onChange],
  );

  const syncInputDisplay = useCallback((input: HTMLInputElement, rawValue: string) => {
    const formatted = formatTypedDate(rawValue);
    if (formatted !== rawValue) {
      input.value = formatted;
    }
  }, []);

  const resetInputDisplay = useCallback((input: HTMLInputElement) => {
    input.value = value?.isValid() ? value.format(DATE_FORMAT) : '';
  }, [value]);

  const rejectInvalidInput = useCallback(
    (input: HTMLInputElement, options?: { notifyBlurWithoutCommit?: boolean }) => {
      resetInputDisplay(input);
      modal.warning({
        title: invalidDateMessage,
        okText: 'Ok',
      });
      if (options?.notifyBlurWithoutCommit !== false) {
        onBlurWithoutCommit?.();
      }
    },
    [invalidDateMessage, modal, onBlurWithoutCommit, resetInputDisplay],
  );

  const handleChange = useCallback(
    (next: Dayjs | null) => {
      if (next === null) {
        committedRef.current = true;
        onChange?.(null);
        setOpen(false);
        onAfterCommit?.();
        return;
      }

      if (!open) {
        return;
      }

      selectingRef.current = true;
      committedRef.current = true;
      onChange?.(next.startOf('day'));
      setOpen(false);
      onAfterCommit?.();
    },
    [onAfterCommit, onChange, open],
  );

  const handleOpenChange = useCallback((nextOpen: boolean) => {
    if (!readOnly && !disabled) {
      setOpen(nextOpen);
    }
  }, [disabled, readOnly]);

  const handleBlur = useCallback(
    (event: React.FocusEvent<HTMLElement>) => {
      if (readOnly || disabled || selectingRef.current || committedRef.current) {
        return;
      }

      if (skipNextBlurRef.current) {
        skipNextBlurRef.current = false;
        return;
      }

      const related = event.relatedTarget as Node | null;
      const popup = document.querySelector('.ant-picker-dropdown');
      if (related && popup?.contains(related)) {
        return;
      }

      const input = event.target as HTMLInputElement;
      const rawValue = input.value ?? '';
      if (rawValue.trim() !== '' && !parseTypedDate(rawValue)) {
        rejectInvalidInput(input);
        return;
      }

      syncInputDisplay(input, rawValue);
      if (commitTypedValue(rawValue)) {
        queueMicrotask(() => {
          committedRef.current = false;
        });
        return;
      }

      if (rawValue.trim() !== '') {
        rejectInvalidInput(input);
        return;
      }

      onBlurWithoutCommit?.();
    },
    [commitTypedValue, disabled, onBlurWithoutCommit, readOnly, rejectInvalidInput, syncInputDisplay],
  );

  const handleKeyDown = useCallback(
    (keyboardEvent: React.KeyboardEvent<HTMLElement>) => {
      if (readOnly || disabled) {
        onKeyDown?.(keyboardEvent);
        return;
      }

      if (keyboardEvent.key === 'F4') {
        keyboardEvent.preventDefault();
        setOpen(true);
        return;
      }

      if (keyboardEvent.key === 'Enter') {
        const input = keyboardEvent.target as HTMLInputElement | null;
        if (input) {
          keyboardEvent.preventDefault();
          const rawValue = input.value;
          if (rawValue.trim() !== '' && !parseTypedDate(rawValue)) {
            rejectInvalidInput(input);
            return;
          }
          syncInputDisplay(input, rawValue);
          if (!commitTypedValue(rawValue)) {
            if (rawValue.trim() !== '') {
              rejectInvalidInput(input);
            }
            return;
          }
          queueMicrotask(() => {
            committedRef.current = false;
          });
        }
        return;
      }

      if (keyboardEvent.key === 'ArrowDown' || keyboardEvent.key === 'ArrowUp') {
        const input = keyboardEvent.target as HTMLInputElement | null;
        const rawValue = input?.value ?? '';
        if (rawValue.trim() !== '' && !parseTypedDate(rawValue)) {
          keyboardEvent.preventDefault();
          keyboardEvent.stopPropagation();
          skipNextBlurRef.current = true;
          rejectInvalidInput(input!, { notifyBlurWithoutCommit: false });
          return;
        }
      }

      onKeyDown?.(keyboardEvent);
    },
    [commitTypedValue, disabled, onKeyDown, readOnly, rejectInvalidInput, syncInputDisplay],
  );

  if (readOnly) {
    return (
      <DatePicker
        value={parseDateValue(value)}
        open={false}
        inputReadOnly
        allowClear={false}
        format={DATE_FORMAT}
        placeholder="—"
        style={style}
        className={className}
      />
    );
  }

  return (
    <DatePicker
      value={parseDateValue(value)}
      open={open}
      onOpenChange={handleOpenChange}
      onChange={handleChange}
      onBlur={handleBlur}
      onKeyDown={handleKeyDown}
      format={DATE_FORMAT}
      placeholder={placeholder}
      style={style}
      className={className}
      popupClassName={popupClassName}
      getPopupContainer={getPopupContainer}
      autoFocus={autoFocus}
      allowClear={allowClear}
      disabled={disabled}
    />
  );
}
