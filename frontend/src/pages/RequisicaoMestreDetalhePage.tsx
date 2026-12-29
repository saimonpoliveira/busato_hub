import {
  REQUISICAO_AJUSTE_FINANCEIRO_LABEL,
  REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE,
} from '../components/layout/menuItems';
import { RequisicaoMestreDetalheView } from '../components/requisicao/RequisicaoMestreDetalheView';

export function RequisicaoMestreDetalhePage() {
  return (
    <RequisicaoMestreDetalheView
      title={REQUISICAO_AJUSTE_FINANCEIRO_LABEL}
      storageScope={REQUISICAO_AJUSTE_FINANCEIRO_STORAGE_SCOPE}
      enableAjuste
      readOnlyGrids
      showRecordNavigator
    />
  );
}
