import { REQUISICAO_LABEL, REQUISICAO_STORAGE_SCOPE } from '../components/layout/menuItems';
import { RequisicaoMestreDetalheView } from '../components/requisicao/RequisicaoMestreDetalheView';

export function RequisicaoPage() {
  return (
    <RequisicaoMestreDetalheView
      title={REQUISICAO_LABEL}
      storageScope={REQUISICAO_STORAGE_SCOPE}
      editableHeader
      showRecordNavigator
    />
  );
}
