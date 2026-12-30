import { LogoutOutlined, MenuFoldOutlined, MenuUnfoldOutlined, UserOutlined } from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button, Layout, Space, Typography, theme } from 'antd';
import { useEffect, useRef, useState } from 'react';
import { Outlet, useLocation, useNavigate } from 'react-router-dom';
import { getPreferences, PREF_SIDEBAR_COLLAPSED, updatePreferences } from '../../api/preferences';
import { useAuth } from '../../auth/AuthContext';
import { RequireScreenAccess } from '../auth/RequireScreenAccess';
import { APP_HEADER_BASE_HEIGHT } from '../../preferences/dbRecordNavigatorPreferences';
import { DbRecordNavigator } from '../../screen';
import { SidebarMenu, SIDEBAR_COLLAPSED_WIDTH, SIDEBAR_JANELA_ESTREITA } from './SidebarMenu';
import { ThemeToggle } from './ThemeToggle';

const { Header, Content } = Layout;

const { Text } = Typography;

export function AppLayout() {
  const [collapsed, setCollapsed] = useState(true);
  const [janelaEstreita, setJanelaEstreita] = useState(() => window.innerWidth < SIDEBAR_JANELA_ESTREITA);
  const userChangedRef = useRef(false);
  const queryClient = useQueryClient();
  const { userId, logout } = useAuth();
  const location = useLocation();
  const navigatorPreview = location.pathname === '/configuracoes';
  const navigate = useNavigate();
  const preferencesQuery = useQuery({
    queryKey: ['preferences'],
    queryFn: getPreferences,
    staleTime: 5 * 60_000,
  });
  const { mutate: salvarSidebar } = useMutation({
    mutationFn: (value: boolean) => updatePreferences({ [PREF_SIDEBAR_COLLAPSED]: String(value) }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
  });

  useEffect(() => {
    if (!preferencesQuery.isFetched || userChangedRef.current) {
      return;
    }
    setCollapsed(preferencesQuery.data?.[PREF_SIDEBAR_COLLAPSED] !== 'false');
  }, [preferencesQuery.data, preferencesQuery.isFetched]);

  useEffect(() => {
    const atualizar = () => setJanelaEstreita(window.innerWidth < SIDEBAR_JANELA_ESTREITA);
    atualizar();
    window.addEventListener('resize', atualizar);
    return () => window.removeEventListener('resize', atualizar);
  }, []);
  const {
    token: { colorBgContainer, colorBgLayout, borderRadiusLG, colorBorder },
  } = theme.useToken();

  const handleLogout = () => {
    logout();
    navigate('/login', { replace: true });
  };

  const definirCollapsed = (proximo: boolean) => {
    userChangedRef.current = true;
    setCollapsed(proximo);
    salvarSidebar(proximo);
  };

  const sidebarOculta = janelaEstreita && collapsed;
  const margemEsquerda = janelaEstreita ? 0 : SIDEBAR_COLLAPSED_WIDTH;

  return (
    <Layout style={{ minHeight: '100vh', background: colorBgLayout }}>
      <SidebarMenu collapsed={collapsed} hidden={sidebarOculta} onCollapse={() => definirCollapsed(true)} />
      {!collapsed && (
        <div
          className="app-sidebar-backdrop"
          onClick={() => definirCollapsed(true)}
          aria-hidden="true"
        />
      )}
      <Layout style={{ marginLeft: margemEsquerda, transition: 'margin-left 0.2s', background: colorBgLayout, minHeight: '100vh', display: 'flex', flexDirection: 'column' }}>
        <Header
          style={{
            padding: '0 24px',
            height: APP_HEADER_BASE_HEIGHT,
            lineHeight: 'normal',
            background: colorBgContainer,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 16,
            borderBottom: `1px solid ${colorBorder}`,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 12, minWidth: 0, flex: 1 }}>
            <Button
              type="text"
              icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
              onClick={() => definirCollapsed(!collapsed)}
            />
            <DbRecordNavigator preview={navigatorPreview} />
          </div>
          <Space size="middle">
            <Space size={8}>
              <UserOutlined />
              <Text>{userId}</Text>
            </Space>
            <ThemeToggle />
            <Button type="text" icon={<LogoutOutlined />} onClick={handleLogout}>
              Sair
            </Button>
          </Space>
        </Header>
        <Content
          style={{
            flex: 1,
            display: 'flex',
            flexDirection: 'column',
            minHeight: 0,
            margin: 12,
            padding: '0 12px 12px',
            background: colorBgContainer,
            borderRadius: borderRadiusLG,
          }}
        >
          <RequireScreenAccess>
            <Outlet />
          </RequireScreenAccess>
        </Content>
      </Layout>
    </Layout>
  );
}
