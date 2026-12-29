import {
  REQUISICAO_BETA_LABEL,
  REQUISICAO_BETA_STORAGE_SCOPE,
} from '../components/layout/menuItems';
import { RequisicaoMestreDetalheView } from '../components/requisicao/RequisicaoMestreDetalheView';

/** Sandbox para DbNavigator, ScreenRules e fluxos completos da requisição. */
export function RequisicaoBetaPage() {
  return (
    <RequisicaoMestreDetalheView
      title={REQUISICAO_BETA_LABEL}
      storageScope={REQUISICAO_BETA_STORAGE_SCOPE}
      editableHeader
      enableAjuste
      showRecordNavigator
    />
  );
}
