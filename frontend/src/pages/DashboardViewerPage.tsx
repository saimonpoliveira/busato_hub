import { Empty, Select, Spin, Typography } from 'antd';
import { useEffect, useMemo } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useCrudList } from '../api/crud';
import { useDashboardView } from '../api/dashboardView';
import { DashboardGrid } from '../components/dashboard/DashboardGrid';
import type { DashboardBoardSummary } from '../types/dashboard';

const { Title, Paragraph, Text } = Typography;

export function DashboardViewerPage() {
  const { id: idParam } = useParams();
  const navigate = useNavigate();
  const selectedId = idParam ? Number(idParam) : null;
  const validSelectedId = selectedId != null && Number.isFinite(selectedId) ? selectedId : null;

  const boardsQuery = useCrudList<DashboardBoardSummary>('dashboards', 1, 200);
  const boards = useMemo(
    () => (boardsQuery.data?.items ?? []).filter((board) => board.enabled),
    [boardsQuery.data],
  );

  const viewQuery = useDashboardView(validSelectedId);

  // Sem id na URL, abre o primeiro painel ativo.
  useEffect(() => {
    if (validSelectedId != null || boardsQuery.isLoading || boards.length === 0) {
      return;
    }
    navigate(`/dashboards/${boards[0].id}`, { replace: true });
  }, [validSelectedId, boards, boardsQuery.isLoading, navigate]);

  const options = boards.map((board) => ({
    value: board.id,
    label: board.name,
  }));

  if (boardsQuery.isLoading) {
    return (
      <div style={{ textAlign: 'center', padding: 48 }}>
        <Spin size="large" />
      </div>
    );
  }

  if (boards.length === 0) {
    return (
      <div>
        <Title level={2} style={{ marginBottom: 4 }}>Dashboards</Title>
        <Empty
          description={
            <span>
              Nenhum dashboard ativo. Cadastre um em{' '}
              <Link to="/configuracoes/dashboards">Configurações → Dashboards</Link>.
            </span>
          }
        />
      </div>
    );
  }

  return (
    <div>
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          gap: 16,
          alignItems: 'flex-end',
          justifyContent: 'space-between',
          marginBottom: 20,
        }}
      >
        <div style={{ minWidth: 240, flex: 1 }}>
          <Title level={2} style={{ marginBottom: 4 }}>
            {viewQuery.data?.name ?? 'Dashboards'}
          </Title>
          <Paragraph type="secondary" style={{ marginBottom: 0 }}>
            {viewQuery.data?.description || 'Painéis montados a partir dos cards e widgets cadastrados.'}
          </Paragraph>
        </div>

        <div style={{ minWidth: 220 }}>
          <Text type="secondary" style={{ display: 'block', marginBottom: 4 }}>Painel</Text>
          <Select
            style={{ width: '100%', minWidth: 220 }}
            options={options}
            value={validSelectedId ?? undefined}
            onChange={(value) => navigate(`/dashboards/${value}`)}
            placeholder="Selecione um dashboard"
          />
        </div>
      </div>

      {viewQuery.isLoading && (
        <div style={{ textAlign: 'center', padding: 48 }}>
          <Spin size="large" />
        </div>
      )}

      {viewQuery.isError && (
        <Empty description="Não foi possível carregar este dashboard. Ele pode estar inativo." />
      )}

      {viewQuery.data && viewQuery.data.widgets.length === 0 && (
        <Empty description="Este dashboard ainda não tem widgets ativos." />
      )}

      {viewQuery.data && viewQuery.data.widgets.length > 0 && (
        <DashboardGrid widgets={viewQuery.data.widgets} />
      )}
    </div>
  );
}
