import { ApiOutlined } from '@ant-design/icons';
import { App, Button, Tooltip } from 'antd';
import { useMutation } from '@tanstack/react-query';
import { api } from '../../api/client';
import { getApiErrorMessage } from '../../api/errors';

interface DatasourceTestResult {
  ok: boolean;
  message: string;
  elapsed_ms: number;
}

interface DatasourceTestButtonProps {
  datasourceId: number | null;
  datasourceName?: string;
}

export function DatasourceTestButton({ datasourceId, datasourceName }: DatasourceTestButtonProps) {
  const { message } = App.useApp();

  const { mutate, isPending } = useMutation({
    mutationFn: async (id: number) => {
      const { data } = await api.post<DatasourceTestResult>(`/datasources/${id}/test`);
      return data;
    },
    onSuccess: (result) => {
      const elapsed = `${result.elapsed_ms} ms`;
      const prefix = datasourceName ? `${datasourceName}: ` : '';
      if (result.ok) {
        message.success(`${prefix}${result.message} (${elapsed})`);
        return;
      }
      // Falha de acesso é resultado do teste, não erro da aplicação.
      message.warning({ content: `${prefix}${result.message}`, duration: 8 });
    },
    onError: (error) => {
      message.error(getApiErrorMessage(error, 'Não foi possível testar a fonte de dados.'));
    },
  });

  const disabled = datasourceId === null;

  return (
    <Tooltip title={disabled ? 'Selecione uma fonte de dados' : 'Testar o acesso com as propriedades cadastradas'}>
      {/* O botão desabilitado não emite eventos de mouse; o span mantém o tooltip visível. */}
      <span style={{ display: 'inline-flex' }}>
        <Button
          size="small"
          icon={<ApiOutlined />}
          loading={isPending}
          disabled={disabled}
          onClick={() => datasourceId !== null && mutate(datasourceId)}
        >
          Testar conexão
        </Button>
      </span>
    </Tooltip>
  );
}
