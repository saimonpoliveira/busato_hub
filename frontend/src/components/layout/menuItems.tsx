import {
  ApiOutlined,
  AppstoreOutlined,
  BankOutlined,
  BlockOutlined,
  CodeOutlined,
  ConsoleSqlOutlined,
  DashboardOutlined,
  ExperimentOutlined,
  FileSearchOutlined,
  FileTextOutlined,
  HomeOutlined,
  PartitionOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
  ShoppingCartOutlined,
  TeamOutlined,
  InboxOutlined,
} from '@ant-design/icons';
import type { MenuProps } from 'antd';
import type { ReactNode } from 'react';

export interface MenuModuleScreen {
  code: string;
  nome: string;
}

export interface MenuModule {
  code: string;
  nome: string;
  screens: MenuModuleScreen[];
}

export type MenuItem = Required<MenuProps>['items'][number];

export const REQUISICAO_PATH = '/erp/requisicao';
export const REQUISICAO_LABEL = 'Requisição';
export const REQUISICAO_STORAGE_SCOPE = 'requisicao';

export const REQUISICAO_AJUSTE_FINANCEIRO_PATH = '/erp/requisicao_ajuste_financeiro';
export const REQUISICAO_AJUSTE_FINANCEIRO_LABEL = 'Requisição (Ajuste Financeiro)';
export const REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE = 'requisicao_ajuste_financeiro';

export const REQUISICAO_BETA_PATH = '/erp/requisicao_beta';
export const REQUISICAO_BETA_LABEL = 'Requisição (Beta)';
export const REQUISICAO_BETA_STORAGE_SCOPE = 'requisicao_beta';

export const USUARIOS_ERP_PATH = '/configuracoes/usuarios-erp';
export const USUARIOS_ERP_LABEL = 'Usuários do ERP';

export const SCRIPTS_PATH = '/configuracoes/scripts';
export const SCRIPTS_LABEL = 'Scripts';

export const FONTES_DADOS_PATH = '/configuracoes/fontes-dados';
export const FONTES_DADOS_LABEL = 'Fontes de Dados';

export const CONSULTAS_SQL_PATH = '/configuracoes/consultas-sql';
export const CONSULTAS_SQL_LABEL = 'Consultas SQL';

export const VISOES_DADOS_PATH = '/configuracoes/visoes-dados';
export const VISOES_DADOS_LABEL = 'Visões de Dados';

export const CARDS_PATH = '/configuracoes/cards';
export const CARDS_LABEL = 'Cards';

export const DASHBOARDS_PATH = '/configuracoes/dashboards';
export const DASHBOARDS_LABEL = 'Dashboards';

export const PAINEIS_PATH = '/dashboards';
export const PAINEIS_LABEL = 'Painéis';
export const PRINCIPAL_MODULE_CODE = 'principal';

export const EMPRESAS_PATH = '/monitor-dfe/empresas';
export const EMPRESAS_LABEL = 'Empresas';

export const CERTIFICADOS_PATH = '/monitor-dfe/certificados';
export const CERTIFICADOS_LABEL = 'Certificado';

export const CONSULTA_DFE_PATH = '/monitor-dfe/consulta';
export const CONSULTA_DFE_LABEL = 'Consulta DF-e';

export const CONSULTA_ESTOQUE_MULTI_PATH = '/estoque/consulta-multi-empresa';
export const CONSULTA_ESTOQUE_MULTI_LABEL = 'Estoque multi-empresa';

export const REGISTERED_SCREEN_CODES = [
  '/',
  PAINEIS_PATH,
  REQUISICAO_PATH,
  REQUISICAO_BETA_PATH,
  REQUISICAO_AJUSTE_FINANCEIRO_PATH,
  '/erp/consultas',
  '/configuracoes',
  USUARIOS_ERP_PATH,
  SCRIPTS_PATH,
  FONTES_DADOS_PATH,
  CONSULTAS_SQL_PATH,
  VISOES_DADOS_PATH,
  CARDS_PATH,
  DASHBOARDS_PATH,
  CERTIFICADOS_PATH,
  EMPRESAS_PATH,
  CONSULTA_DFE_PATH,
  CONSULTA_ESTOQUE_MULTI_PATH,
] as const;

export const MODULE_MENU_KEY_SEPARATOR = '|';

export function moduleMenuKey(moduleCode: string): string {
  return `module:${moduleCode}`;
}

export function moduleScreenMenuKey(moduleCode: string, screenCode: string): string {
  return `${moduleCode}${MODULE_MENU_KEY_SEPARATOR}${screenCode}`;
}

export function screenCodeFromMenuKey(key: string): string {
  const separator = key.indexOf(MODULE_MENU_KEY_SEPARATOR);
  if (separator < 0) {
    return key;
  }
  return key.slice(separator + 1);
}

function moduleIcon(code: string): ReactNode {
  if (code === 'compras') {
    return <ShoppingCartOutlined />;
  }
  if (code === 'configuracoes') {
    return <SettingOutlined />;
  }
  if (code === 'monitor-dfe') {
    return <SafetyCertificateOutlined />;
  }
  if (code === 'estoque') {
    return <InboxOutlined />;
  }
  if (code === PRINCIPAL_MODULE_CODE) {
    return <HomeOutlined />;
  }
  return <AppstoreOutlined />;
}

function screenIcon(code: string): ReactNode {
  switch (code) {
    case REQUISICAO_PATH:
      return <FileTextOutlined />;
    case REQUISICAO_BETA_PATH:
      return <ExperimentOutlined />;
    case REQUISICAO_AJUSTE_FINANCEIRO_PATH:
      return <PartitionOutlined />;
    case '/configuracoes':
      return <SettingOutlined />;
    case USUARIOS_ERP_PATH:
      return <TeamOutlined />;
    case SCRIPTS_PATH:
      return <CodeOutlined />;
    case FONTES_DADOS_PATH:
      return <ApiOutlined />;
    case CONSULTAS_SQL_PATH:
      return <ConsoleSqlOutlined />;
    case VISOES_DADOS_PATH:
      return <BlockOutlined />;
    case CARDS_PATH:
      return <AppstoreOutlined />;
    case DASHBOARDS_PATH:
      return <DashboardOutlined />;
    case CERTIFICADOS_PATH:
      return <SafetyCertificateOutlined />;
    case EMPRESAS_PATH:
      return <BankOutlined />;
    case CONSULTA_DFE_PATH:
      return <FileSearchOutlined />;
    case CONSULTA_ESTOQUE_MULTI_PATH:
      return <InboxOutlined />;
    case '/':
      return <HomeOutlined />;
    case PAINEIS_PATH:
      return <DashboardOutlined />;
    default:
      return <FileTextOutlined />;
  }
}

function toModuleMenuItem(module: MenuModule): MenuItem {
  return {
    key: moduleMenuKey(module.code),
    icon: moduleIcon(module.code),
    label: module.nome,
    children: module.screens.map((screen) => ({
      key: moduleScreenMenuKey(module.code, screen.code),
      icon: screenIcon(screen.code),
      label: screen.nome,
    })),
  };
}

export function buildMenuItems(modules: MenuModule[] | undefined): MenuItem[] {
  const visible = (modules ?? []).filter((module) => module.screens.length > 0);
  const moduleItems = visible
    .filter((module) => module.code !== 'configuracoes' && module.code !== PRINCIPAL_MODULE_CODE)
    .map(toModuleMenuItem);
  const settingsItems = visible
    .filter((module) => module.code === 'configuracoes')
    .map(toModuleMenuItem);

  return [
    {
      key: '/',
      icon: <HomeOutlined />,
      label: 'Início',
    },
    {
      key: PAINEIS_PATH,
      icon: <DashboardOutlined />,
      label: PAINEIS_LABEL,
    },
    ...moduleItems,
    ...settingsItems,
  ];
}
