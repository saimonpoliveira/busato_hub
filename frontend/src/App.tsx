import { App as AntApp, Spin } from 'antd';
import { lazy, Suspense } from 'react';
import { BrowserRouter, Navigate, Route, Routes, useParams } from 'react-router-dom';
import { AuthProvider } from './auth/AuthContext';
import { RequireAuth } from './components/auth/RequireAuth';
import { AppLayout } from './components/layout/AppLayout';
import { REQUISICAO_AJUSTE_FINANCEIRO_PATH } from './components/layout/menuItems';
import { UserPreferencesSync } from './components/preferences/UserPreferencesSync';
import { DbRecordNavigatorPreferencesProvider } from './preferences/DbRecordNavigatorPreferencesProvider';
import { CardsPage } from './pages/CardsPage';
import { CertificadosPage } from './pages/CertificadosPage';
import { ConsultaDfePage } from './pages/ConsultaDfePage';
import { ConsultaEstoqueMultiEmpresaPage } from './pages/ConsultaEstoqueMultiEmpresaPage';
import { EmpresasPage } from './pages/EmpresasPage';
import { FontesDadosPage } from './pages/FontesDadosPage';
import { ConfiguracoesPage } from './pages/ConfiguracoesPage';
import { DashboardViewerPage } from './pages/DashboardViewerPage';
import { DashboardsPage } from './pages/DashboardsPage';
import { UsuariosErpPage } from './pages/UsuariosErpPage';
import { HomePage } from './pages/HomePage';
import { LoginPage } from './pages/LoginPage';
import { PlaceholderPage } from './pages/PlaceholderPage';
import { RequisicaoBetaPage } from './pages/RequisicaoBetaPage';
import { RequisicaoMestreDetalhePage } from './pages/RequisicaoMestreDetalhePage';
import { RequisicaoPage } from './pages/RequisicaoPage';
import { ScriptsPage } from './pages/ScriptsPage';
import { VisoesDadosPage } from './pages/VisoesDadosPage';

// Carregada sob demanda: o editor Monaco fica fora do bundle inicial do Hub.
const ConsultasSqlPage = lazy(() =>
  import('./pages/ConsultasSqlPage').then((module) => ({ default: module.ConsultasSqlPage })),
);

function ParcelasAjustarRedirect() {
  const { pcadreqCod = '' } = useParams();
  const search = new URLSearchParams({
    pcadreq_cod: pcadreqCod,
    tab: 'parcelas',
    ajustar: '1',
  });
  return <Navigate to={`${REQUISICAO_AJUSTE_FINANCEIRO_PATH}?${search.toString()}`} replace />;
}

export function AppRoutes() {
  return (
    <AntApp>
      <AuthProvider>
        <UserPreferencesSync />
        <DbRecordNavigatorPreferencesProvider>
        <BrowserRouter>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route element={<RequireAuth />}>
              <Route element={<AppLayout />}>
                <Route index element={<HomePage />} />
                <Route path="dashboards" element={<DashboardViewerPage />} />
                <Route path="dashboards/:id" element={<DashboardViewerPage />} />
                <Route path="erp/requisicao" element={<RequisicaoPage />} />
                <Route path="erp/requisicao_beta" element={<RequisicaoBetaPage />} />
                <Route path="erp/requisicao_ajuste_financeiro" element={<RequisicaoMestreDetalhePage />} />
                <Route
                  path="erp/requisicao_ajuste_financeiro/:pcadreqCod/parcelas/ajustar"
                  element={<ParcelasAjustarRedirect />}
                />
                <Route path="erp/consultas" element={<PlaceholderPage title="Consultas ERP" />} />
                <Route path="monitor-dfe/empresas" element={<EmpresasPage />} />
                <Route path="monitor-dfe/certificados" element={<CertificadosPage />} />
                <Route path="monitor-dfe/consulta" element={<ConsultaDfePage />} />
                <Route path="estoque/consulta-multi-empresa" element={<ConsultaEstoqueMultiEmpresaPage />} />
                <Route path="configuracoes" element={<ConfiguracoesPage />} />
                <Route path="configuracoes/usuarios-erp" element={<UsuariosErpPage />} />
                <Route path="configuracoes/scripts" element={<ScriptsPage />} />
                <Route path="configuracoes/fontes-dados" element={<FontesDadosPage />} />
                <Route path="configuracoes/visoes-dados" element={<VisoesDadosPage />} />
                <Route path="configuracoes/cards" element={<CardsPage />} />
                <Route path="configuracoes/dashboards" element={<DashboardsPage />} />
                <Route
                  path="configuracoes/consultas-sql"
                  element={
                    <Suspense
                      fallback={
                        <div style={{ display: 'flex', justifyContent: 'center', padding: 48 }}>
                          <Spin size="large" />
                        </div>
                      }
                    >
                      <ConsultasSqlPage />
                    </Suspense>
                  }
                />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Route>
            </Route>
          </Routes>
        </BrowserRouter>
        </DbRecordNavigatorPreferencesProvider>
      </AuthProvider>
    </AntApp>
  );
}
