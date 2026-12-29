import { useCallback, useEffect, useState } from 'react';
import { api } from '../../api/client';
import type { SPessoas } from '../../types/cadastro';
import { CodeDescriptionField } from './CodeDescriptionField';
import { SPessoasLookup } from './SPessoasLookup';

interface SPessoasCodeDescriptionLookupProps {
  value?: string;
  onChange?: (value: string) => void;
  disabled?: boolean;
  readOnly?: boolean;
  comAdiantamento?: boolean;
  placeholder?: string;
}

async function fetchPessoaNomeFantasia(cod: string, comAdiantamento: boolean): Promise<string> {
  const trimmed = cod.trim();
  if (!trimmed) {
    return '';
  }

  const url = comAdiantamento
    ? `/spessoas/${encodeURIComponent(trimmed)}?com_adiantamento=1`
    : `/spessoas/${encodeURIComponent(trimmed)}`;

  try {
    const { data } = await api.get<SPessoas>(url);
    return data.nome_fantasia?.trim() ?? '';
  } catch {
    return '';
  }
}

export function SPessoasCodeDescriptionLookup({
  value,
  onChange,
  disabled,
  readOnly,
  comAdiantamento = false,
  placeholder,
}: SPessoasCodeDescriptionLookupProps) {
  const [description, setDescription] = useState('');

  const syncDescription = useCallback(
    async (cod: string) => {
      const nomeFantasia = await fetchPessoaNomeFantasia(cod, comAdiantamento);
      setDescription(nomeFantasia);
    },
    [comAdiantamento],
  );

  useEffect(() => {
    void syncDescription(value ?? '');
  }, [syncDescription, value]);

  const handleCodeChange = (cod: string) => {
    onChange?.(cod);
    void syncDescription(cod);
  };

  return (
    <CodeDescriptionField
      codeEditor={(
        <SPessoasLookup
          value={value}
          onChange={handleCodeChange}
          disabled={disabled}
          readOnly={readOnly}
          comAdiantamento={comAdiantamento}
          placeholder={placeholder}
        />
      )}
      description={description}
    />
  );
}
