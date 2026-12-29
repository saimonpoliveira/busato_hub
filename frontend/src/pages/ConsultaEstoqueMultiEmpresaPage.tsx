import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Alert, App, Input, Pagination, Select, Spin, Typography } from 'antd';
import type { ColDef, RowClassParams, RowStyle } from 'ag-grid-community';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { api } from '../api/client';
import { getApiErrorMessage } from '../api/errors';
import { getPreferences, updatePreferences } from '../api/preferences';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';
import { useGridColumnVisibility } from '../components/grid/useGridColumnVisibility';
import { formatDecimal } from '../utils/formatNumber';

const { Title } = Typography;

const COLUNAS_OCULTAS_PADRAO = ['grupo', 'valor_psga', 'valor_fho', 'valor_total'];
const PREF_FILTROS = 'estoque_consulta_multi_filtros';

interface FiltrosGuardados {
  situacao: SituacaoEstoque;
  grupos: string[];
  subgrupos: string[];
  almoxarifados: string[];
}

function codigosGuardados(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((item): item is string => typeof item === 'string' && item.trim() !== '').map((item) => item.trim());
}

function parseFiltrosGuardados(raw: string | undefined): FiltrosGuardados {
  const padrao: FiltrosGuardados = { situacao: 'ativos', grupos: [], subgrupos: [], almoxarifados: [] };
  if (!raw) return padrao;
  try {
    const parsed = JSON.parse(raw) as Partial<FiltrosGuardados>;
    const situacao = parsed.situacao === 'inativos' || parsed.situacao === 'todos' ? parsed.situacao : 'ativos';
    return {
      situacao,
      grupos: codigosGuardados(parsed.grupos),
      subgrupos: codigosGuardados(parsed.subgrupos),
      almoxarifados: codigosGuardados(parsed.almoxarifados),
    };
  } catch {
    return padrao;
  }
}

type SituacaoEstoque = 'ativos' | 'inativos' | 'todos';

const SITUACAO_OPCOES: { value: SituacaoEstoque; label: string }[] = [
  { value: 'ativos', label: 'Ativos' },
  { value: 'inativos', label: 'Inativos' },
  { value: 'todos', label: 'Todos' },
];

type SaldoEstoque = 'todos' | 'com_saldo' | 'pf' | 'fho';

const SALDO_OPCOES: { value: SaldoEstoque; label: string }[] = [
  { value: 'todos', label: 'Todos' },
  { value: 'com_saldo', label: 'Com saldo' },
  { value: 'pf', label: 'Com saldo na PF' },
  { value: 'fho', label: 'Com saldo em FHO' },
];

interface EstoqueGrupo {
  codigo: string;
  descricao: string;
}

interface EstoqueAlmox {
  codigo: string;
  descricao: string;
}

interface EstoqueSubgrupo {
  grupo: string;
  codigo: string;
  descricao: string;
}

interface EstoqueSaldo {
  cprodutos: string;
  descricao: string;
  grupo: string;
  subgrupo: string;
  unidade: string;
  inativo: boolean;
  amx_codigo: string;
  almox_desc: string;
  saldo_psga: number | null;
  saldo_fho: number | null;
  saldo_total: number | null;
  valor_psga: number | null;
  valor_fho: number | null;
  valor_total: number | null;
}

function formatarNumero(value: unknown): string {
  return value == null ? '—' : formatDecimal(value);
}

function estiloLinhaInativa(params: RowClassParams<EstoqueSaldo>): RowStyle | undefined {
  if (!params.data?.inativo) return undefined;
  return { background: '#FF5255' };
}

export function ConsultaEstoqueMultiEmpresaPage() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [draft, setDraft] = useState('');
  const [situacao, setSituacao] = useState<SituacaoEstoque>('ativos');
  const [saldo, setSaldo] = useState<SaldoEstoque>('todos');
  const [grupos, setGrupos] = useState<string[]>([]);
  const [subgrupos, setSubgrupos] = useState<string[]>([]);
  const [almoxarifados, setAlmoxarifados] = useState<string[]>([]);
  const [filtrosProntos, setFiltrosProntos] = useState(false);
  const skipSaveRef = useRef(false);
  const pageSize = 50;

  const preferencesQuery = useQuery({
    queryKey: ['preferences'],
    queryFn: getPreferences,
    staleTime: 5 * 60_000,
  });

  useEffect(() => {
    if (!preferencesQuery.isFetched || filtrosProntos) return;
    const stored = parseFiltrosGuardados(preferencesQuery.data?.[PREF_FILTROS]);
    setSituacao(stored.situacao);
    setGrupos(stored.grupos);
    setSubgrupos(stored.subgrupos);
    setAlmoxarifados(stored.almoxarifados);
    skipSaveRef.current = true;
    setFiltrosProntos(true);
  }, [filtrosProntos, preferencesQuery.data, preferencesQuery.isFetched]);

  const { mutate: salvarFiltros } = useMutation({
    mutationFn: (value: string) => updatePreferences({ [PREF_FILTROS]: value }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
    onError: () => message.warning('Não foi possível guardar os filtros.'),
  });

  useEffect(() => {
    if (!filtrosProntos) return;
    if (skipSaveRef.current) {
      skipSaveRef.current = false;
      return;
    }
    const timer = window.setTimeout(() => {
      salvarFiltros(JSON.stringify({ situacao, grupos, subgrupos, almoxarifados }));
    }, 400);
    return () => window.clearTimeout(timer);
  }, [almoxarifados, filtrosProntos, grupos, salvarFiltros, situacao, subgrupos]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(draft.trim());
      setPage(1);
    }, 350);
    return () => window.clearTimeout(timer);
  }, [draft]);

  const gruposQuery = useQuery({
    queryKey: ['estoque-consulta-multi-grupos'],
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueGrupo[] }>('/estoque-consulta-multi/grupos');
      return data.items;
    },
  });

  const subgruposQuery = useQuery({
    queryKey: ['estoque-consulta-multi-subgrupos', grupos],
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueSubgrupo[] }>('/estoque-consulta-multi/subgrupos', {
        params: { grupos: grupos.join(',') },
      });
      return data.items;
    },
  });

  const almoxarifadosQuery = useQuery({
    queryKey: ['estoque-consulta-multi-almoxarifados'],
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueAlmox[] }>('/estoque-consulta-multi/almoxarifados');
      return data.items;
    },
  });

  useEffect(() => {
    const permitidos = new Set((almoxarifadosQuery.data ?? []).map((item) => item.codigo));
    if (permitidos.size === 0) return;
    setAlmoxarifados((atuais) => {
      const filtrados = atuais.filter((codigo) => permitidos.has(codigo));
      return filtrados.length === atuais.length ? atuais : filtrados;
    });
  }, [almoxarifadosQuery.data]);

  const saldos = useQuery({
    queryKey: ['estoque-consulta-multi', page, search, situacao, saldo, grupos, subgrupos, almoxarifados],
    enabled: filtrosProntos,
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueSaldo[]; total: number }>('/estoque-consulta-multi', {
        params: {
          page,
          page_size: pageSize,
          search,
          situacao,
          saldo,
          grupos: grupos.join(','),
          subgrupos: subgrupos.join(','),
          almoxarifados: almoxarifados.join(','),
        },
      });
      return data;
    },
  });

  const columnDefs = useMemo<ColDef<EstoqueSaldo>[]>(
    () => [
      { field: 'cprodutos', headerName: 'Produto', width: gridColumnWidth(1, 130), minWidth: 110, pinned: 'left' },
      { field: 'descricao', headerName: 'Descrição', width: gridColumnWidth(2.4, 280), minWidth: 220 },
      { field: 'grupo', headerName: 'Grupo', width: gridColumnWidth(1.6, 200), minWidth: 150 },
      { field: 'subgrupo', headerName: 'Sub-Grupo', width: gridColumnWidth(1.6, 200), minWidth: 150 },
      { field: 'unidade', headerName: 'Un.', width: gridColumnWidth(0.5, 70), minWidth: 60 },
      { field: 'amx_codigo', headerName: 'Almox.', width: gridColumnWidth(0.8, 100), minWidth: 90 },
      { field: 'almox_desc', headerName: 'Almoxarifado', width: gridColumnWidth(1.6, 200), minWidth: 160 },
      {
        field: 'saldo_psga',
        headerName: 'Saldo PF',
        type: 'rightAligned',
        width: gridColumnWidth(1, 120),
        minWidth: 100,
        valueFormatter: (params) => formatarNumero(params.value),
      },
      {
        field: 'saldo_fho',
        headerName: 'Saldo FHO',
        type: 'rightAligned',
        width: gridColumnWidth(1, 120),
        minWidth: 100,
        valueFormatter: (params) => formatarNumero(params.value),
      },
      {
        field: 'saldo_total',
        headerName: 'Saldo total',
        type: 'rightAligned',
        width: gridColumnWidth(1.1, 130),
        minWidth: 110,
        valueFormatter: (params) => formatarNumero(params.value),
      },
      {
        field: 'valor_psga',
        headerName: 'Valor PF',
        type: 'rightAligned',
        width: gridColumnWidth(1.1, 130),
        minWidth: 110,
        valueFormatter: (params) => formatarNumero(params.value),
      },
      {
        field: 'valor_fho',
        headerName: 'Valor FHO',
        type: 'rightAligned',
        width: gridColumnWidth(1.1, 130),
        minWidth: 110,
        valueFormatter: (params) => formatarNumero(params.value),
      },
      {
        field: 'valor_total',
        headerName: 'Valor total',
        type: 'rightAligned',
        width: gridColumnWidth(1.2, 140),
        minWidth: 120,
        valueFormatter: (params) => formatarNumero(params.value),
      },
    ],
    [],
  );

  const {
    visibleColumnDefs,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
  } = useGridColumnVisibility({
    storageKey: 'estoque:consulta-multi-empresa',
    columns: columnDefs,
    defaultHiddenKeys: COLUNAS_OCULTAS_PADRAO,
  });

  const getRowStyle = useCallback((params: RowClassParams<EstoqueSaldo>) => estiloLinhaInativa(params), []);

  const erro = saldos.error ? getApiErrorMessage(saldos.error, 'Erro ao consultar o estoque') : '';

  return (
    <div className="page-fill-height">
      <div>
        <Title level={2} style={{ marginBottom: 4 }}>Consulta estoque multi-empresa</Title>
      </div>

      <div style={{ display: 'flex', alignItems: 'flex-end', gap: 16, flexWrap: 'wrap' }}>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          Busca
          <Input.Search
            allowClear
            placeholder="Buscar por produto ou descrição"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            style={{ width: 420, maxWidth: '100%' }}
          />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          Situação
          <Select<SituacaoEstoque>
            value={situacao}
            options={SITUACAO_OPCOES}
            style={{ width: 140 }}
            onChange={(value) => {
              setSituacao(value);
              setPage(1);
            }}
          />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          Saldos
          <Select<SaldoEstoque>
            value={saldo}
            options={SALDO_OPCOES}
            style={{ width: 190 }}
            onChange={(value) => {
              setSaldo(value);
              setPage(1);
            }}
          />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          Grupo
          <Select
            mode="multiple"
            allowClear
            showSearch
            maxTagCount="responsive"
            placeholder="Todos"
            loading={gruposQuery.isLoading}
            value={grupos}
            options={(gruposQuery.data ?? []).map((item) => ({
              value: item.codigo,
              label: item.descricao ? `${item.codigo} ${item.descricao}` : item.codigo,
            }))}
            optionFilterProp="label"
            style={{ minWidth: 240 }}
            onChange={(values) => {
              setGrupos(values);
              setSubgrupos((atuais) => atuais.filter((codigo) =>
                (subgruposQuery.data ?? []).some((item) => item.codigo === codigo && (values.length === 0 || values.includes(item.grupo))),
              ));
              setPage(1);
            }}
          />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          Sub-Grupo
          <Select
            mode="multiple"
            allowClear
            showSearch
            maxTagCount="responsive"
            placeholder="Todos"
            loading={subgruposQuery.isLoading}
            value={subgrupos}
            options={(subgruposQuery.data ?? []).map((item) => ({
              value: item.codigo,
              label: item.descricao ? `${item.codigo} ${item.descricao}` : item.codigo,
            }))}
            optionFilterProp="label"
            style={{ minWidth: 240 }}
            onChange={(values) => {
              setSubgrupos(values);
              setPage(1);
            }}
          />
        </label>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          Almoxarifado
          <Select
            mode="multiple"
            allowClear
            showSearch
            maxTagCount="responsive"
            placeholder="Todos"
            loading={almoxarifadosQuery.isLoading}
            value={almoxarifados}
            options={(almoxarifadosQuery.data ?? []).map((item) => ({
              value: item.codigo,
              label: item.descricao ? `${item.codigo} ${item.descricao}` : item.codigo,
            }))}
            optionFilterProp="label"
            style={{ minWidth: 240 }}
            onChange={(values) => {
              setAlmoxarifados(values);
              setPage(1);
            }}
          />
        </label>
      </div>

      {erro && <Alert type="warning" showIcon message={erro} />}

      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 8, marginBottom: 8 }}>
        {columnChooserButton}
      </div>

      <div className="crud-grid-fill" style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={!filtrosProntos || saldos.isFetching}>
          <AgGridContainer height="100%" style={{ flex: 1, minHeight: 0 }}>
            <AgGridThemed<EstoqueSaldo>
              {...gridPersistenceProps}
              rowData={saldos.data?.items ?? []}
              columnDefs={visibleColumnDefs}
              getRowId={(params) => `${params.data.cprodutos}|${params.data.amx_codigo}`}
              getRowStyle={getRowStyle}
              getRowClass={(params) => (params.data?.inativo ? 'estoque-linha-inativa' : undefined)}
              defaultColDef={{ sortable: true, filter: true, resizable: true }}
            />
          </AgGridContainer>
        </Spin>
      </div>

      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <Pagination
          current={page}
          pageSize={pageSize}
          total={saldos.data?.total ?? 0}
          showSizeChanger={false}
          onChange={setPage}
        />
      </div>

      {columnChooserDialog}
    </div>
  );
}
