import { Button, Divider, Space, Typography } from 'antd';
import { useCallback, useState } from 'react';
import { Link } from 'react-router-dom';
import { CrudPage } from '../components/crud/CrudPage';
import { dashboardConfig, widgetConfig } from '../components/dashboard/dashboardConfig';

const { Title, Paragraph, Text } = Typography;

interface SelectedDashboard {
  id: number;
  name: string;
}

export function DashboardsPage() {
  const [selected, setSelected] = useState<SelectedDashboard | null>(null);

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

  return (
    <div>
      <Space align="start" style={{ width: '100%', justifyContent: 'space-between', marginBottom: 8 }}>
        <div>
          <Title level={2} style={{ marginBottom: 4 }}>Dashboards</Title>
          <Paragraph type="secondary" style={{ marginBottom: 0 }}>
            Cadastre os painéis do Hub. Cada dashboard agrupa widgets que posicionam cards na grade.
          </Paragraph>
        </div>
        {selected && (
          <Link to={`/dashboards/${selected.id}`}>
            <Button type="primary">Ver painel</Button>
          </Link>
        )}
      </Space>

      <CrudPage config={dashboardConfig} compact onRowSelected={handleRowSelected} />

      <Divider style={{ marginTop: 8, marginBottom: 16 }} />

      <Title level={4} style={{ marginBottom: 4 }}>
        Widgets{selected ? ` — ${selected.name}` : ''}
      </Title>
      <Paragraph type="secondary" style={{ marginBottom: 8 }}>
        {!selected ? (
          <Text type="secondary">Selecione um dashboard para ver seus widgets.</Text>
        ) : (
          <Text type="secondary">
            Cada widget aponta para um card e define ordem, posição (coluna/linha) e tamanho na grade.
            Deixe a ordem em branco para incluir o widget no fim.
          </Text>
        )}
      </Paragraph>

      <CrudPage
        config={widgetConfig}
        compact
        readOnly={!selected}
        parentFilter={{ field: 'dashboard_id', value: selected ? String(selected.id) : '' }}
        omitFromGrid={['dashboard_id']}
      />
    </div>
  );
}
