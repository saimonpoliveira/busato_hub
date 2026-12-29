import { ReloadOutlined, TableOutlined } from '@ant-design/icons';
import { useQuery } from '@tanstack/react-query';
import { Alert, Button, Empty, Input, Spin, Tooltip, Typography } from 'antd';
import { useMemo, useState } from 'react';
import { fetchSqlSchemaObjects, qualifiedObjectName, type SqlSchemaObject } from '../../api/sqlQuery';
import { getApiErrorMessage } from '../../api/errors';

const { Text } = Typography;

interface SqlSchemaBrowserProps {
  datasourceId?: number;
  onSelect: (qualifiedName: string) => void;
}

export function SqlSchemaBrowser({ datasourceId, onSelect }: SqlSchemaBrowserProps) {
  const [filter, setFilter] = useState('');

  const { data, isFetching, isError, error, refetch } = useQuery({
    queryKey: ['sql-query', 'schema', datasourceId],
    queryFn: () => fetchSqlSchemaObjects(datasourceId as number),
    enabled: Boolean(datasourceId),
    staleTime: 5 * 60_000,
    retry: false,
  });

  const groups = useMemo(() => {
    const term = filter.trim().toLowerCase();
    const matches = (data ?? []).filter((object) =>
      term ? qualifiedObjectName(object).toLowerCase().includes(term) : true,
    );
    return {
      tabelas: matches.filter((object) => object.type !== 'view'),
      views: matches.filter((object) => object.type === 'view'),
    };
  }, [data, filter]);

  if (!datasourceId) {
    return (
      <div style={{ padding: 8 }}>
        <Text type="secondary">Selecione uma fonte de dados para listar tabelas e views.</Text>
      </div>
    );
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8, height: '100%', minHeight: 0 }}>
      <div style={{ display: 'flex', gap: 4 }}>
        <Input
          size="small"
          allowClear
          placeholder="Filtrar objeto"
          value={filter}
          onChange={(event) => setFilter(event.target.value)}
        />
        <Tooltip title="Atualizar lista">
          <Button size="small" icon={<ReloadOutlined />} onClick={() => void refetch()} />
        </Tooltip>
      </div>

      {isError && (
        <Alert
          type="warning"
          showIcon
          message={getApiErrorMessage(error, 'Não foi possível listar os objetos.')}
        />
      )}

      <div style={{ flex: 1, overflow: 'auto', minHeight: 0 }}>
        <Spin spinning={isFetching}>
          {groups.tabelas.length === 0 && groups.views.length === 0 && !isFetching ? (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="Nenhum objeto" />
          ) : (
            <>
              <SchemaGroup title="Tabelas" objects={groups.tabelas} onSelect={onSelect} />
              <SchemaGroup title="Views" objects={groups.views} onSelect={onSelect} />
            </>
          )}
        </Spin>
      </div>
    </div>
  );
}

interface SchemaGroupProps {
  title: string;
  objects: SqlSchemaObject[];
  onSelect: (qualifiedName: string) => void;
}

function SchemaGroup({ title, objects, onSelect }: SchemaGroupProps) {
  if (objects.length === 0) {
    return null;
  }

  return (
    <div style={{ marginBottom: 12 }}>
      <Text type="secondary" style={{ fontSize: 12 }}>
        {title} ({objects.length})
      </Text>
      <div style={{ display: 'flex', flexDirection: 'column', marginTop: 4 }}>
        {objects.map((object) => {
          const name = qualifiedObjectName(object);
          return (
            <Button
              key={`${object.type}:${name}`}
              type="text"
              size="small"
              icon={<TableOutlined />}
              onClick={() => onSelect(name)}
              style={{ justifyContent: 'flex-start', textAlign: 'left' }}
              title={`Inserir SELECT de ${name}`}
            >
              <span style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>{name}</span>
            </Button>
          );
        })}
      </div>
    </div>
  );
}
