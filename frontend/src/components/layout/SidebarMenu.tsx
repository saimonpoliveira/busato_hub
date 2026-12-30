import { MenuFoldOutlined } from '@ant-design/icons';
import { Button, Layout, Menu, Typography, theme } from 'antd';
import { useEffect, useMemo, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useTheme } from '../../theme/ThemeProvider';
import { buildRequisicaoPath, isRequisicaoPath } from '../requisicao/requisicaoNavigation';
import { filterMenuItemsByAccess, useAppModules, useMyScreenAccess } from '../../api/access';
import { buildMenuItems, screenCodeFromMenuKey, type MenuItem } from './menuItems';

const { Sider } = Layout;
const { Title } = Typography;

export const SIDEBAR_WIDTH = 290;
export const SIDEBAR_COLLAPSED_WIDTH = 60;
export const SIDEBAR_JANELA_ESTREITA = 992;

interface SidebarMenuProps {
  collapsed: boolean;
  hidden?: boolean;
  onCollapse?: () => void;
}

function getOpenKeys(pathname: string, items: MenuItem[]): string[] {
  const keys: string[] = [];

  for (const item of items) {
    if (!item || typeof item !== 'object' || !('key' in item) || typeof item.key !== 'string') {
      continue;
    }
    if (!item.key.startsWith('module:') || !('children' in item) || !Array.isArray(item.children)) {
      continue;
    }
    const containsPath = item.children.some((child) => {
      if (!child || typeof child !== 'object' || !('key' in child) || typeof child.key !== 'string') {
        return false;
      }
      const screenCode = screenCodeFromMenuKey(child.key);
      return pathname === screenCode || pathname.startsWith(`${screenCode}/`);
    });
    if (containsPath) {
      keys.push(item.key);
    }
  }

  return keys;
}

function selectedMenuKeys(pathname: string, items: MenuItem[]): string[] {
  const leaves: { key: string; screenCode: string }[] = [];
  const walk = (nodes: MenuItem[]) => {
    for (const item of nodes) {
      if (!item || typeof item !== 'object' || !('key' in item) || typeof item.key !== 'string') {
        continue;
      }
      if ('children' in item && Array.isArray(item.children)) {
        walk(item.children as MenuItem[]);
        continue;
      }
      leaves.push({ key: item.key, screenCode: screenCodeFromMenuKey(item.key) });
    }
  };
  walk(items);

  const exact = leaves.filter((leaf) => leaf.screenCode === pathname);
  if (exact.length > 0) {
    return exact.map((leaf) => leaf.key);
  }

  let matchedCode = '';
  for (const leaf of leaves) {
    if (leaf.screenCode === '/') {
      continue;
    }
    if (pathname.startsWith(`${leaf.screenCode}/`) && leaf.screenCode.length > matchedCode.length) {
      matchedCode = leaf.screenCode;
    }
  }
  if (!matchedCode) {
    return pathname === '/' ? ['/'] : [];
  }
  return leaves.filter((leaf) => leaf.screenCode === matchedCode).map((leaf) => leaf.key);
}

export function SidebarMenu({ collapsed, hidden = false, onCollapse }: SidebarMenuProps) {
  const navigate = useNavigate();
  const location = useLocation();
  const { isDark } = useTheme();
  const { token } = theme.useToken();

  const { data: screenAccess, isSuccess } = useMyScreenAccess();
  const { data: modules } = useAppModules();

  const visibleMenuItems = useMemo(
    () =>
      filterMenuItemsByAccess(
        buildMenuItems(modules),
        screenAccess?.screen_codes,
        screenAccess?.restricted,
        isSuccess,
      ),
    [isSuccess, modules, screenAccess?.restricted, screenAccess?.screen_codes],
  );

  const selectedKeys = useMemo(
    () => selectedMenuKeys(location.pathname, visibleMenuItems),
    [location.pathname, visibleMenuItems],
  );

  const activeOpenKeys = useMemo(
    () => getOpenKeys(location.pathname, visibleMenuItems),
    [location.pathname, visibleMenuItems],
  );
  const [openKeys, setOpenKeys] = useState<string[]>([]);

  useEffect(() => {
    setOpenKeys(collapsed ? [] : activeOpenKeys);
  }, [activeOpenKeys, collapsed]);

  const menuInstanceKey = (modules ?? []).map((module) => module.code).join(',');

  const menuTheme = isDark ? 'dark' : 'light';

  return (
    <Sider
      collapsible
      collapsed={collapsed}
      trigger={null}
      width={SIDEBAR_WIDTH}
      collapsedWidth={SIDEBAR_COLLAPSED_WIDTH}
      theme={menuTheme}
      className="app-sidebar theme-scrollbar"
      style={{
        overflow: 'auto',
        height: '100vh',
        position: 'fixed',
        left: 0,
        top: 0,
        bottom: 0,
        zIndex: 100,
        display: hidden ? 'none' : undefined,
        boxShadow: collapsed ? undefined : '4px 0 16px rgba(0, 0, 0, 0.18)',
        borderRight: isDark ? undefined : `1px solid ${token.colorBorder}`,
      }}
    >
      <div
        style={{
          height: 64,
          display: 'flex',
          alignItems: 'center',
          justifyContent: collapsed ? 'center' : 'space-between',
          padding: collapsed ? 0 : '0 8px 0 24px',
          borderBottom: `1px solid ${isDark ? 'rgba(255,255,255,0.1)' : token.colorBorder}`,
        }}
      >
        <Title
          level={4}
          style={{
            color: isDark ? '#fff' : token.colorText,
            margin: 0,
            whiteSpace: 'nowrap',
          }}
        >
          {collapsed ? 'BH' : 'Busato Hub'}
        </Title>
        {!collapsed && (
          <Button
            type="text"
            icon={<MenuFoldOutlined />}
            onClick={onCollapse}
            aria-label="Fechar menu"
            style={{ color: isDark ? '#fff' : token.colorText }}
          />
        )}
      </div>
      <Menu
        key={menuInstanceKey}
        theme={menuTheme}
        mode="inline"
        inlineCollapsed={collapsed}
        selectedKeys={selectedKeys}
        openKeys={openKeys}
        onOpenChange={setOpenKeys}
        items={visibleMenuItems}
        onClick={({ key }) => {
          if (key.startsWith('module:')) {
            return;
          }
          const path = screenCodeFromMenuKey(key);
          if (isRequisicaoPath(path)) {
            navigate(buildRequisicaoPath(path));
            return;
          }
          navigate(path);
        }}
        style={{ borderRight: 0, width: collapsed ? SIDEBAR_COLLAPSED_WIDTH : undefined }}
      />
    </Sider>
  );
}
