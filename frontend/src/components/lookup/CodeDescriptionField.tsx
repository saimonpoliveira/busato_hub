import { Input } from 'antd';
import type { CSSProperties, ReactNode } from 'react';
export interface CodeDescriptionParts {
  code: string;
  description: string;
}

/** Separa um valor no formato `código - descrição`. */
export function splitCodeDescription(
  value?: string | null,
  separator = ' - ',
): CodeDescriptionParts {
  const text = value?.trim() ?? '';
  if (!text) return { code: '', description: '' };
  const idx = text.indexOf(separator);
  if (idx === -1) return { code: text, description: '' };
  return {
    code: text.slice(0, idx).trim(),
    description: text.slice(idx + separator.length).trim(),
  };
}

export interface CodeDescriptionFieldProps {
  /** Código exibido quando não há `codeEditor` (modo somente leitura). */
  code?: string | null;
  /** Descrição somente leitura ao lado do código. */
  description?: string | null;
  /** Editor do código (ex.: lookup). Omitir em modo somente leitura. */
  codeEditor?: ReactNode;
  /** Largura máxima da área do código. */
  codeMaxWidth?: number | string;
  descriptionPlaceholder?: string;
  className?: string;
  style?: CSSProperties;
}

export function CodeDescriptionField({
  code,
  description,
  codeEditor,
  codeMaxWidth = 168,
  descriptionPlaceholder = '—',
  className,
  style,
}: CodeDescriptionFieldProps) {
  const codeText = code?.trim() ?? '';
  const descriptionText = description?.trim() ?? '';

  const codePart = codeEditor ?? (
    <Input
      readOnly
      value={codeText}
      placeholder={descriptionPlaceholder}
    />
  );

  return (
    <div
      className={className}
      style={{ display: 'flex', width: '100%', alignItems: 'stretch', ...style }}
    >
      <div
        style={{
          flex: `0 1 ${typeof codeMaxWidth === 'number' ? `${codeMaxWidth}px` : codeMaxWidth}`,
          maxWidth: codeMaxWidth,
          minWidth: 96,
        }}
      >
        {codePart}
      </div>
      <Input
        readOnly
        value={descriptionText}
        placeholder={descriptionPlaceholder}
        style={{ flex: 1, minWidth: 80 }}
        tabIndex={-1}
      />
    </div>
  );
}