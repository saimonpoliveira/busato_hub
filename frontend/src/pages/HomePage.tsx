import { CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons';
import { Card, Col, Row, Spin, Statistic, Tag, Typography } from 'antd';
import type { ColDef } from 'ag-grid-community';
import { useMemo } from 'react';
import { useAppModules } from '../api/access';
import { useDashboard, useHealth } from '../api/queries';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';
import { useGridColumnVisibility } from '../components/grid/useGridColumnVisibility';

const { Title, Paragraph } = Typography;

interface ModuleRow {
  modulo: string;
  descricao: string;
  status: string;
}

export function HomePage() {
  const { data: dashboard, isLoading: loadingDashboard } = useDashboard();
  const { data: health, isLoading: loadingHealth } = useHealth();
  const { data: modules, isLoading: loadingModules } = useAppModules();

  const columnDefs = useMemo<ColDef<ModuleRow>[]>(
    () => [
      { field: 'modulo', headerName: 'Módulo', width: gridColumnWidth(1, 120), minWidth: 120 },
      { field: 'descricao', headerName: 'Descrição', width: gridColumnWidth(2, 200), minWidth: 200 },
      {
        field: 'status',
        headerName: 'Status',
        width: gridColumnWidth(1, 120),
        minWidth: 120,
        cellRenderer: (params: { value: string }) => (
          <Tag color={params.value === 'Ativo' ? 'green' : 'default'}>{params.value}</Tag>
        ),
      },
    ],
    [],
  );

  const {
    visibleColumnDefs,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
  } = useGridColumnVisibility({
    storageKey: 'home:modules',
    columns: columnDefs,
  });

  const rowData = useMemo<ModuleRow[]>(
    () =>
      (modules ?? []).map((module) => ({
        modulo: module.nome,
        descricao: module.screens.map((screen) => screen.nome).join(', '),
        status: 'Ativo',
      })),
    [modules],
  );

  const dbConnected = health?.database === 'connected';

  if (loadingDashboard || loadingModules) {
    return (
      <div style={{ textAlign: 'center', padding: 48 }}>
        <Spin size="large" />
      </div>
    );
  }

  return (
    <div>
      <Title level={2}>{dashboard?.title ?? 'Busato Hub'}</Title>
      <Paragraph type="secondary">{dashboard?.description}</Paragraph>

      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} md={8}>
          <Card>
            <Statistic
              title="Status da API"
              value={health?.status === 'ok' ? 'Online' : 'Degradado'}
              prefix={
                health?.status === 'ok' ? (
                  <CheckCircleOutlined style={{ color: '#52c41a' }} />
                ) : (
                  <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                )
              }
              loading={loadingHealth}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8}>
          <Card>
            <Statistic
              title="Banco de Dados"
              value={dbConnected ? 'Conectado' : 'Desconectado'}
              prefix={
                dbConnected ? (
                  <CheckCircleOutlined style={{ color: '#52c41a' }} />
                ) : (
                  <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                )
              }
              loading={loadingHealth}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8}>
          <Card>
            <Statistic
              title="Driver"
              value={health?.driver ?? '—'}
              loading={loadingHealth}
            />
          </Card>
        </Col>
      </Row>

      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
        <Title level={4} style={{ margin: 0 }}>Módulos</Title>
        {columnChooserButton}
      </div>
      <AgGridContainer height={220}>
        <AgGridThemed<ModuleRow>
          {...gridPersistenceProps}
          rowData={rowData}
          columnDefs={visibleColumnDefs}
          defaultColDef={{ sortable: true, filter: true, resizable: true }}
          domLayout="autoHeight"
        />
      </AgGridContainer>

      {columnChooserDialog}
    </div>
  );
}
