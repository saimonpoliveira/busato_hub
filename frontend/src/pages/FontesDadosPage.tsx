import { useQueryClient } from '@tanstack/react-query';
import { App, Divider, Typography } from 'antd';
import { useCallback, useState } from 'react';
import { api } from '../api/client';
import { getApiErrorMessage } from '../api/errors';
import {
  datasourceConfig,
  datasourcePropertyConfig,
  isDatasourcePropertyFromTemplate,
} from '../components/datasource/datasourceConfig';
import { CrudPage } from '../components/crud/CrudPage';
import { DatasourceTestButton } from '../components/datasource/DatasourceTestButton';
import type { CrudFieldDef } from '../types/requisicao';

const PROPRIEDADE_DO_MODELO_MESSAGE =
  'Propriedade padrão do tipo da fonte de dados: não pode ser excluída.';

const { Title, Paragraph, Text } = Typography;

interface SelectedDatasource {
  id: number;
  name: string;
}

export function FontesDadosPage() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState<SelectedDatasource | null>(null);
  const [duplicating, setDuplicating] = useState(false);

  const handleRowSelected = useCallback((row: Record<string, unknown> | null) => {
    if (!row) {
      setSelected(null);
      return;
    }
    const id = Number(row.id);
    if (!Number.isFinite(id)) {
      return;
    }
    setSelected({ id, name: String(row.name ?? '') });
  }, []);

  const handleDuplicate = useCallback(
    async (row: Record<string, unknown>) => {
      const id = Number(row.id);
      if (!Number.isFinite(id) || duplicating) {
        return;
      }
      setDuplicating(true);
      try {
        const { data } = await api.post<{ id: number; name: string }>(`/datasources/${id}/duplicate`);
        setSelected({ id: data.id, name: data.name });
        await queryClient.invalidateQueries({ queryKey: ['datasources'] });
        await queryClient.invalidateQueries({ queryKey: ['datasource-properties'] });
        message.success('Fonte de dados duplicada');
      } catch (error) {
        message.error(getApiErrorMessage(error, 'Erro ao duplicar a fonte de dados'));
      } finally {
        setDuplicating(false);
      }
    },
    [duplicating, message, queryClient],
  );

  const canDeleteProperty = useCallback(
    (row: Record<string, unknown>) => !isDatasourcePropertyFromTemplate(row),
    [],
  );

  const isPropertyFieldDisabled = useCallback(
    (field: CrudFieldDef, row: Record<string, unknown> | null) =>
      isDatasourcePropertyFromTemplate(row) && (field.name === 'property' || field.name === 'encrypted'),
    [],
  );

  return (
    <div>
      <Title level={2} style={{ marginBottom: 4 }}>Fontes de Dados</Title>
      <Paragraph type="secondary">
        Cadastre as fontes de dados usadas pelo Hub. Os detalhes de acesso (host, banco, caminho do
        arquivo, usuário, senha) ficam nas propriedades da fonte selecionada. Selecione uma fonte e
        use “Testar conexão” para conferir o acesso com as propriedades gravadas.
      </Paragraph>

      <CrudPage
        config={datasourceConfig}
        compact
        onRowSelected={handleRowSelected}
        headerActions={
          <DatasourceTestButton datasourceId={selected?.id ?? null} datasourceName={selected?.name} />
        }
        onDuplicate={(row) => {
          void handleDuplicate(row);
        }}
      />

      <Divider style={{ marginTop: 8, marginBottom: 16 }} />

      <Title level={4} style={{ marginBottom: 4 }}>
        Propriedades{selected ? ` — ${selected.name}` : ''}
      </Title>
      <Paragraph type="secondary" style={{ marginBottom: 8 }}>
        {selected ? (
          <Text type="secondary">
            As propriedades padrão do tipo da fonte não podem ser excluídas e só aceitam alteração de
            valor. Propriedades protegidas não têm o valor exibido; deixe o valor em branco para
            manter o que já está gravado.
          </Text>
        ) : (
          <Text type="secondary">Selecione uma fonte de dados para ver suas propriedades.</Text>
        )}
      </Paragraph>

      <CrudPage
        config={datasourcePropertyConfig}
        compact
        parentFilter={{ field: 'datasource_id', value: selected ? String(selected.id) : '' }}
        omitFromGrid={['datasource_id']}
        canDeleteRow={canDeleteProperty}
        deleteBlockMessage={PROPRIEDADE_DO_MODELO_MESSAGE}
        isFieldDisabled={isPropertyFieldDisabled}
      />
    </div>
  );
}
