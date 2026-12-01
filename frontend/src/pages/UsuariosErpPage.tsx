import { App, Button, Card, Checkbox, Col, Input, Pagination, Row, Select, Spin, Typography } from 'antd';
import type { ColDef, RowClickedEvent } from 'ag-grid-community';
import { useEffect, useMemo, useState } from 'react';
import {
  HOME_SCREEN_ID,
  useAppModules,
  useAppScreens,
  useUpdateUserScreenAccess,
  useUserScreenAccess,
  type AppScreen,
} from '../api/access';
import { useSusrList, type SusrUser } from '../api/susr';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';

const { Title, Paragraph, Text } = Typography;

export function UsuariosErpPage() {
  const { message } = App.useApp();
  const [page, setPage] = useState(1);
  const [activeSearch, setActiveSearch] = useState('');
  const [selectedUser, setSelectedUser] = useState<SusrUser | null>(null);
  const [checkedScreens, setCheckedScreens] = useState<number[]>([]);
  const [selectedModuleCode, setSelectedModuleCode] = useState<string>();
  const pageSize = 50;

  const { data: usersData, isLoading: loadingUsers } = useSusrList(page, pageSize, activeSearch);
  const { data: screens = [], isLoading: loadingScreens } = useAppScreens();
  const { data: modules = [], isLoading: loadingModules } = useAppModules();
  const { data: userAccess, isLoading: loadingAccess } = useUserScreenAccess(selectedUser?.id);
  const updateAccess = useUpdateUserScreenAccess();

  useEffect(() => {
    if (!userAccess) {
      return;
    }
    const ids = userAccess.screen_ids.includes(HOME_SCREEN_ID)
      ? userAccess.screen_ids
      : [HOME_SCREEN_ID, ...userAccess.screen_ids];
    setCheckedScreens(ids);
  }, [userAccess]);

  useEffect(() => {
    if (selectedModuleCode || modules.length === 0) {
      return;
    }
    setSelectedModuleCode(modules[0].code);
  }, [modules, selectedModuleCode]);

  const ensureHomeScreenSelected = (values: number[]): number[] => (
    values.includes(HOME_SCREEN_ID) ? values : [HOME_SCREEN_ID, ...values]
  );

  const columnDefs = useMemo<ColDef<SusrUser>[]>(
    () => [
      { field: 'id', headerName: 'ID', width: gridColumnWidth(1, 140), minWidth: 120 },
      { field: 'name', headerName: 'Nome', width: gridColumnWidth(2, 220), minWidth: 180 },
    ],
    [],
  );

  const handleRowClicked = (event: RowClickedEvent<SusrUser>) => {
    if (event.data) {
      setSelectedUser(event.data);
    }
  };

  const handleSave = async () => {
    if (!selectedUser?.id) {
      return;
    }

    try {
      await updateAccess.mutateAsync({
        userId: selectedUser.id,
        screenIds: ensureHomeScreenSelected(checkedScreens),
      });
      message.success('Permissões salvas');
    } catch {
      message.error('Erro ao salvar permissões');
    }
  };

  const selectedModule = modules.find((module) => module.code === selectedModuleCode) ?? modules[0];

  const moduleScreens = useMemo(() => {
    if (!selectedModule) {
      return [];
    }
    const byCode = new Map(screens.map((screen) => [screen.code, screen]));
    return selectedModule.screens
      .map((screen) => byCode.get(screen.code))
      .filter((screen): screen is AppScreen => Boolean(screen));
  }, [screens, selectedModule]);

  const screenOptions = useMemo(
    () =>
      moduleScreens.map((screen) => ({
        label: screen.nome,
        value: screen.id,
      })),
    [moduleScreens],
  );

  const handleScreenChange = (values: number[]) => {
    const visibleIds = new Set(moduleScreens.map((screen) => screen.id));
    const kept = checkedScreens.filter((id) => !visibleIds.has(id));
    setCheckedScreens(ensureHomeScreenSelected([...kept, ...values]));
  };

  return (
    <div>
      <Title level={2}>Usuários do ERP</Title>
      <Paragraph type="secondary">
        Consulte os usuários do ERP (SUSR) e defina quais telas do aplicativo cada um pode acessar.
      </Paragraph>

      <Row gutter={[16, 16]}>
        <Col xs={24} xl={14}>
          <Card title="Usuários" size="small">
            <Input.Search
              allowClear
              placeholder="ID ou nome"
              style={{ marginBottom: 12, maxWidth: 320 }}
              onSearch={(value) => {
                setActiveSearch(value.trim());
                setPage(1);
              }}
            />
            <Spin spinning={loadingUsers}>
              <AgGridContainer height={420}>
                <AgGridThemed<SusrUser>
                  rowData={usersData?.items ?? []}
                  columnDefs={columnDefs}
                  getRowId={(params) => params.data.id}
                  rowSelection={{ mode: 'singleRow', checkboxes: false }}
                  onRowClicked={handleRowClicked}
                  defaultColDef={{ sortable: true, filter: true, resizable: true }}
                />
              </AgGridContainer>
            </Spin>
            <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
              <Pagination
                current={page}
                pageSize={pageSize}
                total={usersData?.total ?? 0}
                showSizeChanger={false}
                onChange={setPage}
              />
            </div>
          </Card>
        </Col>

        <Col xs={24} xl={10}>
          <Card
            title="Permissões de telas"
            size="small"
            extra={(
              <Button
                type="primary"
                onClick={handleSave}
                disabled={!selectedUser}
                loading={updateAccess.isPending}
              >
                Salvar
              </Button>
            )}
          >
            {!selectedUser ? (
              <Text type="secondary">Selecione um usuário para configurar as permissões.</Text>
            ) : (
              <Spin spinning={loadingScreens || loadingModules || loadingAccess}>
                <Paragraph style={{ marginBottom: 12 }}>
                  Usuário: <Text strong>{selectedUser.id}</Text>
                  {selectedUser.name ? ` — ${selectedUser.name}` : ''}
                </Paragraph>
                <Select
                  style={{ width: '100%', marginBottom: 12 }}
                  placeholder="Módulo"
                  value={selectedModule?.code}
                  options={modules.map((module) => ({ value: module.code, label: module.nome }))}
                  onChange={setSelectedModuleCode}
                />
                {userAccess && userAccess.screen_ids.filter((id) => id !== HOME_SCREEN_ID).length === 0 && (
                  <Paragraph type="secondary" style={{ marginBottom: 12 }}>
                    Sem outras telas liberadas: o usuário terá acesso apenas à tela Início.
                  </Paragraph>
                )}
                <Checkbox.Group
                  style={{ display: 'flex', flexDirection: 'column', gap: 8 }}
                  options={screenOptions}
                  value={checkedScreens}
                  onChange={(values) => handleScreenChange(values as number[])}
                />
              </Spin>
            )}
          </Card>
        </Col>
      </Row>
    </div>
  );
}
