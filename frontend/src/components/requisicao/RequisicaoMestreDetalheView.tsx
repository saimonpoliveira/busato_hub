import { App, Button, Tabs, Typography } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { usePCadReq, usePIReqParSumValorVinculado } from '../../api/requisicao';
import { loadStagingPIReqPar, stagingPIReqParQueryKey } from '../../api/staging';
import { DbNavigatorHost, useDbNavigator } from '../../screen';
import { CrudPage } from '../crud/CrudPage';
import { RequisicaoCabecalho } from './RequisicaoCabecalho';
import { pitenreqDetailConfig, pireqparAdiantDetailConfig, pireqparDetailConfig } from './requisicaoDetailConfig';
import { requisicaoGridStorageKey } from './requisicaoCabecalhoConfig';
import {
  REQUISICAO_AJUSTE_SCREEN_DEFINITION,
  REQUISICAO_SCREEN_DEFINITION,
  REQUISICAO_SCREEN_RULES,
} from './requisicaoScreenDefinition';
import {
  buildRequisicaoSearchParams,
  clearRequisicaoCod,
  loadRequisicaoNavigation,
  navigationStatesEqual,
  parseRequisicaoTabKey,
  readRequisicaoNavigationFromSearch,
  requisicaoTabToSearchParam,
  saveRequisicaoNavigation,
  type RequisicaoTab,
} from './requisicaoNavigation';
import { ParcelasAjustarPanel } from '../../pages/ParcelasAjustarPage';
import type { PCadReq } from '../../types/requisicao';

const { Title } = Typography;

function roundMoney(value: number): number {
  return Math.round(value * 100) / 100;
}

function podeAjustarParcelas(sumValorVinculado: number | undefined, requisicaoTotal: number | null | undefined): boolean {
  const sum = sumValorVinculado ?? 0;
  if (sum === 0 || requisicaoTotal == null) {
    return false;
  }
  return roundMoney(sum) < roundMoney(requisicaoTotal);
}

function ajustarDisabledReason(
  sumValorVinculado: number | undefined,
  requisicaoTotal: number | null | undefined,
): string | undefined {
  const sum = sumValorVinculado ?? 0;
  if (sum === 0) {
    return 'Disponível apenas quando há valor vinculado nas parcelas';
  }
  if (requisicaoTotal == null) {
    return 'Total da requisição não disponível';
  }
  if (roundMoney(sum) >= roundMoney(requisicaoTotal)) {
    return 'Disponível apenas quando a soma do valor vinculado é inferior ao total da requisição';
  }
  return undefined;
}

export interface RequisicaoMestreDetalheViewProps {
  title: string;
  storageScope: string;
  enableAjuste?: boolean;
  readOnlyGrids?: boolean;
  editableHeader?: boolean;
  showRecordNavigator?: boolean;
}

interface RequisicaoMestreDetalheScreenProps extends RequisicaoMestreDetalheViewProps {
  selected: PCadReq | null;
  setSelected: (record: PCadReq | null) => void;
  registerMainRecordChange: (handler: (record: Record<string, unknown> | null) => void) => void;
}

function RequisicaoMestreDetalheScreen({
  title,
  storageScope,
  enableAjuste = false,
  readOnlyGrids = false,
  editableHeader = false,
  showRecordNavigator = true,
  selected,
  setSelected,
  registerMainRecordChange,
}: RequisicaoMestreDetalheScreenProps) {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const navigator = useDbNavigator();
  const [searchParams, setSearchParams] = useSearchParams();
  const codFromUrl = searchParams.get('pcadreq_cod') ?? '';
  const tabFromUrl = readRequisicaoNavigationFromSearch(searchParams.toString(), { enableAjuste }).tab;
  const ajustandoParcelas = enableAjuste && searchParams.get('ajustar') === '1';

  const persistNavigation = (patch: Partial<{
    pcadreq_cod: string | undefined;
    tab: RequisicaoTab;
    ajustar: boolean;
  }>) => {
    const current = loadRequisicaoNavigation(storageScope);
    saveRequisicaoNavigation(storageScope, {
      pcadreq_cod: patch.pcadreq_cod !== undefined ? patch.pcadreq_cod : current.pcadreq_cod,
      tab: patch.tab ?? current.tab,
      ajustar: patch.ajustar !== undefined ? patch.ajustar : current.ajustar,
    });
  };

  const [activeTab, setActiveTab] = useState(tabFromUrl);
  const [loadingAjustar, setLoadingAjustar] = useState(false);

  const { data: pcadreqFromUrl } = usePCadReq(codFromUrl);
  const { data: sumValorVinculado, isLoading: loadingSumValorVinculado } = usePIReqParSumValorVinculado(
    enableAjuste ? selected?.pcadreq_cod : undefined,
  );

  const habilitaAjustarParcelas = podeAjustarParcelas(sumValorVinculado, selected?.total);
  const motivoAjustarDesabilitado = ajustarDisabledReason(sumValorVinculado, selected?.total);

  useEffect(() => {
    setActiveTab(tabFromUrl);
  }, [tabFromUrl]);

  useEffect(() => {
    const stored = loadRequisicaoNavigation(storageScope);
    const fromUrl = readRequisicaoNavigationFromSearch(searchParams.toString(), { enableAjuste });

    if (navigationStatesEqual(fromUrl, stored, { enableAjuste })) {
      return;
    }

    setSearchParams(buildRequisicaoSearchParams(stored, { enableAjuste }), { replace: true });
  }, [enableAjuste, setSearchParams, storageScope]);

  useEffect(() => {
    if (!enableAjuste || !ajustandoParcelas || searchParams.get('tab') === 'parcelas') {
      return;
    }
    const next = new URLSearchParams(searchParams);
    next.set('tab', 'parcelas');
    setSearchParams(next, { replace: true });
  }, [ajustandoParcelas, enableAjuste, searchParams, setSearchParams]);

  useEffect(() => {
    if (!codFromUrl.trim()) {
      setSelected(null);
      return;
    }
    if (pcadreqFromUrl) {
      setSelected(pcadreqFromUrl);
    }
  }, [codFromUrl, pcadreqFromUrl, setSelected]);

  const handleSelect = useCallback((record: PCadReq | null) => {
    setSelected(record);
    const next = new URLSearchParams(searchParams);
    if (record?.pcadreq_cod) {
      const cod = record.pcadreq_cod.trim();
      next.set('pcadreq_cod', cod);
      persistNavigation({
        pcadreq_cod: cod,
        ajustar: enableAjuste ? false : undefined,
      });
    } else {
      next.delete('pcadreq_cod');
      clearRequisicaoCod(storageScope);
    }
    if (enableAjuste) {
      next.delete('ajustar');
    }
    setSearchParams(next, { replace: true });
  }, [enableAjuste, searchParams, setSearchParams, setSelected, storageScope]);

  useEffect(() => {
    registerMainRecordChange((record) => {
      handleSelect(record as PCadReq | null);
    });
  }, [handleSelect, registerMainRecordChange]);

  const handleTabChange = (key: string) => {
    const tab = parseRequisicaoTabKey(key);
    const current = loadRequisicaoNavigation(storageScope, { allowAdiantamentos: enableAjuste });
    setActiveTab(tab);
    navigator.activateChild(tab, null);
    persistNavigation({
      tab,
      ajustar: tab === 'parcelas' ? current.ajustar : false,
    });

    const next = new URLSearchParams(searchParams);
    const tabParam = requisicaoTabToSearchParam(tab);
    if (tabParam) {
      next.set('tab', tabParam);
    } else {
      next.delete('tab');
    }
    if (tab !== 'parcelas' && enableAjuste) {
      next.delete('ajustar');
    }
    setSearchParams(next, { replace: true });
  };

  const handleCloseAjustar = () => {
    persistNavigation({ ajustar: false });
    const next = new URLSearchParams(searchParams);
    next.delete('ajustar');
    setSearchParams(next, { replace: true });
  };

  const pitenreqGridStorageKey = requisicaoGridStorageKey(storageScope, pitenreqDetailConfig.endpoint);
  const pireqparGridStorageKey = requisicaoGridStorageKey(storageScope, pireqparDetailConfig.endpoint);
  const pireqparAdiantGridStorageKey = requisicaoGridStorageKey(storageScope, pireqparAdiantDetailConfig.endpoint);

  const handleAjustar = async () => {
    if (!selected?.pcadreq_cod || !habilitaAjustarParcelas) return;

    setLoadingAjustar(true);
    try {
      await loadStagingPIReqPar(selected.pcadreq_cod);
      await queryClient.refetchQueries({
        queryKey: stagingPIReqParQueryKey(selected.pcadreq_cod),
      });
      const next = new URLSearchParams(searchParams);
      next.set('pcadreq_cod', selected.pcadreq_cod);
      next.set('tab', 'parcelas');
      next.set('ajustar', '1');
      persistNavigation({
        pcadreq_cod: selected.pcadreq_cod,
        tab: 'parcelas',
        ajustar: true,
      });
      setSearchParams(next, { replace: true });
      setActiveTab('parcelas');
      navigator.activateChild('parcelas', null);
    } catch {
      message.error('Erro ao carregar staging das parcelas');
    } finally {
      setLoadingAjustar(false);
    }
  };

  const parcelasHeaderActions =
    enableAjuste && !ajustandoParcelas ? (
      <Button
        size="small"
        onClick={handleAjustar}
        disabled={!selected?.pcadreq_cod || !habilitaAjustarParcelas || loadingSumValorVinculado}
        loading={loadingAjustar}
        title={
          selected?.pcadreq_cod && !loadingSumValorVinculado && !habilitaAjustarParcelas
            ? motivoAjustarDesabilitado
            : undefined
        }
      >
        Ajustar
      </Button>
    ) : undefined;

  const parcelasTabContent =
    ajustandoParcelas && selected?.pcadreq_cod ? (
      <ParcelasAjustarPanel
        pcadreqCod={selected.pcadreq_cod}
        requisicaoTotal={selected.total}
        onClose={handleCloseAjustar}
      />
    ) : (
      <CrudPage
        config={pireqparDetailConfig}
        compact
        fillHeight
        omitFromGrid={['pcadreq_cod']}
        readOnly={readOnlyGrids}
        headerActions={parcelasHeaderActions}
        gridStorageKey={pireqparGridStorageKey}
        childKey="parcelas"
        suppressHeaderCreate={showRecordNavigator}
      />
    );

  const tabItems = [
    {
      key: 'itens',
      label: 'Itens',
      forceRender: true,
      children: (
        <CrudPage
          config={pitenreqDetailConfig}
          compact
          fillHeight
          omitFromGrid={['pcadreq_cod']}
          readOnly={readOnlyGrids}
          gridStorageKey={pitenreqGridStorageKey}
          childKey="itens"
          suppressHeaderCreate={showRecordNavigator}
        />
      ),
    },
    {
      key: 'parcelas',
      label: 'Parcelas',
      forceRender: true,
      children: parcelasTabContent,
    },
    ...(enableAjuste
      ? [
          {
            key: 'adiantamentos',
            label: 'Adiantamentos x Parcelas',
            forceRender: true,
            children: (
              <CrudPage
                config={pireqparAdiantDetailConfig}
                compact
                fillHeight
                omitFromGrid={['pcadreq_cod']}
                readOnly={false}
                gridStorageKey={pireqparAdiantGridStorageKey}
                childKey="adiantamentos"
                suppressHeaderCreate={showRecordNavigator}
              />
            ),
          },
        ]
      : []),
  ];

  return (
    <div className="page-fill-height">
      <Title level={3} style={{ flexShrink: 0, marginBottom: 16 }}>{title}</Title>

      <RequisicaoCabecalho
          selected={selected}
          onSelect={handleSelect}
          storageScope={storageScope}
          editable={editableHeader}
          showRecordNavigator={showRecordNavigator}
      />

      <Tabs
        className="tabs-fill-height"
        activeKey={activeTab}
        onChange={handleTabChange}
        items={tabItems}
        destroyInactiveTabPane={false}
      />
    </div>
  );
}

function RequisicaoMestreDetalheBody(props: RequisicaoMestreDetalheViewProps) {
  const [selected, setSelected] = useState<PCadReq | null>(null);
  const mainRecordChangeRef = useRef<(record: Record<string, unknown> | null) => void>((record) => {
    setSelected(record as PCadReq | null);
  });
  const registerMainRecordChange = useCallback((handler: (record: Record<string, unknown> | null) => void) => {
    mainRecordChangeRef.current = handler;
  }, []);
  const screenDefinition = props.enableAjuste
    ? REQUISICAO_AJUSTE_SCREEN_DEFINITION
    : REQUISICAO_SCREEN_DEFINITION;

  return (
    <DbNavigatorHost
      definition={screenDefinition}
      rules={REQUISICAO_SCREEN_RULES}
      mainRecord={selected as Record<string, unknown> | null}
      onMainRecordChange={(record) => mainRecordChangeRef.current(record)}
    >
      <RequisicaoMestreDetalheScreen
        {...props}
        selected={selected}
        setSelected={setSelected}
        registerMainRecordChange={registerMainRecordChange}
      />
    </DbNavigatorHost>
  );
}

export function RequisicaoMestreDetalheView(props: RequisicaoMestreDetalheViewProps) {
  return <RequisicaoMestreDetalheBody {...props} />;
}
