import { Result, Spin } from 'antd';
import { Navigate, useLocation } from 'react-router-dom';
import { canAccessScreen, firstAvailableScreenPath, useAppModules, useMyScreenAccess } from '../../api/access';

interface RequireScreenAccessProps {
  children: React.ReactNode;
}

export function RequireScreenAccess({ children }: RequireScreenAccessProps) {
  const location = useLocation();
  const { data, isLoading, isError, isSuccess } = useMyScreenAccess();
  const { data: modules, isLoading: loadingModules } = useAppModules();

  if (isLoading || loadingModules || !isSuccess) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', padding: 48 }}>
        <Spin size="large" />
      </div>
    );
  }

  if (isError || !data) {
    return (
      <Result
        status="403"
        title="Acesso negado"
        subTitle="Não foi possível carregar suas permissões de acesso."
      />
    );
  }

  const allowed = canAccessScreen(location.pathname, data.screen_codes, data.restricted);
  if (!allowed) {
    const fallback = firstAvailableScreenPath(modules, data.screen_codes, data.restricted);
    if (location.pathname === '/' && fallback && fallback !== '/') {
      return <Navigate to={fallback} replace />;
    }

    return (
      <Result
        status="403"
        title="Acesso negado"
        subTitle="Você não possui permissão para acessar esta tela."
      />
    );
  }

  return <>{children}</>;
}
