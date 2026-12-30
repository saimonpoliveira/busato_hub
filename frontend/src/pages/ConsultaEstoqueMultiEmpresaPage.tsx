import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { FilterOutlined } from '@ant-design/icons';
import { Alert, App, Badge, Button, Card, Input, Modal, Pagination, Radio, Select, Spin, Splitter, Typography } from 'antd';
import type { ColDef, GridApi, GridReadyEvent, ICellRendererParams, RowClassParams, RowClickedEvent, RowStyle } from 'ag-grid-community';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { api } from '../api/client';
import { getApiErrorMessage } from '../api/errors';
import { getPreferences, updatePreferences } from '../api/preferences';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';
import {
  hasStoredColumnVisibility,
  loadHiddenColumnKeys,
  saveHiddenColumnKeys,
} from '../components/grid/gridColumnVisibility';
import { loadColumnPinning, saveColumnPinningState } from '../components/grid/gridColumnState';
import { useGridColumnVisibility } from '../components/grid/useGridColumnVisibility';
import { formatDecimal } from '../utils/formatNumber';

const { Title } = Typography;

const COLUNAS_OCULTAS_PADRAO = ['cprodutos', 'descricao', 'grupo', 'subgrupo', 'sessao', 'prateleira', 'saldo_total', 'valor_psga', 'valor_fho', 'valor_total'];
const STORAGE_COLUNAS_ALMOX = 'estoque:consulta-multi-empresa';
const STORAGE_COLUNAS_PRODUTOS = 'estoque:consulta-multi-empresa-produtos';
const STORAGE_COLUNAS_DETALHES = 'estoque:consulta-multi-empresa-detalhes-v2';
const COLUNAS_OCULTAS_NOVO_PADRAO = ['sessao', 'prateleira', 'saldo_total'];

function aplicarPadraoProdutoCompleto(storageKey: string) {
  const flag = `busato-hub-grid-cols-migrated:${storageKey}:produto-completo-padrao`;
  if (localStorage.getItem(flag)) return;
  localStorage.setItem(flag, '1');
  if (hasStoredColumnVisibility(storageKey)) {
    const hidden = loadHiddenColumnKeys(storageKey);
    hidden.add('cprodutos');
    hidden.add('descricao');
    hidden.delete('produto_completo');
    saveHiddenColumnKeys(storageKey, [...hidden]);
  }
  const pinning = loadColumnPinning(storageKey);
  if (!pinning) return;
  const left = (pinning.leftColIds ?? []).filter((key) => key !== 'cprodutos' && key !== 'descricao');
  if (!left.includes('produto_completo')) left.unshift('produto_completo');
  saveColumnPinningState(storageKey, left, pinning.rightColIds ?? []);
}

aplicarPadraoProdutoCompleto(STORAGE_COLUNAS_ALMOX);
aplicarPadraoProdutoCompleto(STORAGE_COLUNAS_PRODUTOS);

function aplicarPadraoColunasOcultas(storageKey: string) {
  const flag = `busato-hub-grid-cols-migrated:${storageKey}:ocultar-saldo-total-sessao-prateleira`;
  if (localStorage.getItem(flag)) return;
  localStorage.setItem(flag, '1');
  if (!hasStoredColumnVisibility(storageKey)) return;
  const hidden = loadHiddenColumnKeys(storageKey);
  for (const key of COLUNAS_OCULTAS_NOVO_PADRAO) hidden.add(key);
  saveHiddenColumnKeys(storageKey, [...hidden]);
}

aplicarPadraoColunasOcultas(STORAGE_COLUNAS_ALMOX);
aplicarPadraoColunasOcultas(STORAGE_COLUNAS_PRODUTOS);
aplicarPadraoColunasOcultas(STORAGE_COLUNAS_DETALHES);

function aplicarPadraoSubgrupoOculto(storageKey: string) {
  const flag = `busato-hub-grid-cols-migrated:${storageKey}:ocultar-subgrupo`;
  if (localStorage.getItem(flag)) return;
  localStorage.setItem(flag, '1');
  if (!hasStoredColumnVisibility(storageKey)) return;
  const hidden = loadHiddenColumnKeys(storageKey);
  hidden.add('subgrupo');
  saveHiddenColumnKeys(storageKey, [...hidden]);
}

aplicarPadraoSubgrupoOculto(STORAGE_COLUNAS_ALMOX);
aplicarPadraoSubgrupoOculto(STORAGE_COLUNAS_PRODUTOS);
const COLUNAS_DETALHE_OCULTAS_PADRAO = ['sessao', 'prateleira', 'saldo_total', 'valor_psga', 'valor_fho', 'valor_total'];
const COLUNAS_SALDO_VALOR = ['saldo_psga', 'saldo_fho', 'saldo_total', 'valor_psga', 'valor_fho', 'valor_total'];
const SEM_COLUNAS_OCULTAS: string[] = [];
const PREF_FILTROS = 'estoque_consulta_multi_filtros';
const PREF_FILTROS_ABERTOS = 'estoque_consulta_multi_filtros_abertos';
const PREF_DETALHES = 'estoque_consulta_multi_detalhes';
const PREF_SEPARADOR = 'estoque_consulta_multi_separador';
const PREF_VISAO = 'estoque_consulta_multi_visao';
const LARGURA_DETALHES_PADRAO = 520;
const LARGURA_DETALHES_MINIMA = 360;
const LARGURA_PAINEL_PRINCIPAL_MINIMA = 420;
const LARGURA_SPLIT_MINIMA = 1100;

function parseVisaoGuardada(raw: string | undefined): VisaoEstoque {
  return raw === 'produtos' ? 'produtos' : 'almoxarifados';
}

function parseLarguraDetalhes(raw: string | undefined): number {
  const valor = Number(raw);
  if (!Number.isFinite(valor) || valor < LARGURA_DETALHES_MINIMA) return LARGURA_DETALHES_PADRAO;
  return Math.round(valor);
}

interface FiltrosGuardados {
  situacao: SituacaoEstoque;
  saldos: SaldoEstoque[];
  grupos: string[];
  subgrupos: string[];
  almoxarifados: string[];
}

function codigosGuardados(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((item): item is string => typeof item === 'string' && item.trim() !== '').map((item) => item.trim());
}

function saldosGuardados(value: unknown): SaldoEstoque[] {
  const permitidos = new Set<SaldoEstoque>(['com_saldo', 'sem_saldo', 'pf', 'sem_pf', 'fho', 'sem_fho']);
  const saldos = codigosGuardados(value).filter((item): item is SaldoEstoque => permitidos.has(item as SaldoEstoque));
  return saldosSemConflito([], saldos);
}

function parseFiltrosGuardados(raw: string | undefined): FiltrosGuardados {
  const padrao: FiltrosGuardados = { situacao: 'ativos', saldos: [], grupos: [], subgrupos: [], almoxarifados: [] };
  if (!raw) return padrao;
  try {
    const parsed = JSON.parse(raw) as Partial<FiltrosGuardados>;
    const situacao = parsed.situacao === 'inativos' || parsed.situacao === 'todos' ? parsed.situacao : 'ativos';
    return {
      situacao,
      saldos: saldosGuardados(parsed.saldos),
      grupos: codigosGuardados(parsed.grupos),
      subgrupos: codigosGuardados(parsed.subgrupos),
      almoxarifados: codigosGuardados(parsed.almoxarifados),
    };
  } catch {
    return padrao;
  }
}

type VisaoEstoque = 'almoxarifados' | 'produtos';

const VISAO_OPCOES: { value: VisaoEstoque; label: string }[] = [
  { value: 'almoxarifados', label: 'Produtos e Almoxarifados' },
  { value: 'produtos', label: 'Produtos' },
];

type SituacaoEstoque = 'ativos' | 'inativos' | 'todos';

const SITUACAO_OPCOES: { value: SituacaoEstoque; label: string }[] = [
  { value: 'ativos', label: 'Ativos' },
  { value: 'inativos', label: 'Inativos' },
  { value: 'todos', label: 'Todos' },
];

type SaldoEstoque = 'com_saldo' | 'sem_saldo' | 'pf' | 'sem_pf' | 'fho' | 'sem_fho';

const SALDO_OPCOES: { value: SaldoEstoque; label: string }[] = [
  { value: 'com_saldo', label: 'Com saldo' },
  { value: 'sem_saldo', label: 'Sem saldo' },
  { value: 'pf', label: 'Com saldo na PF' },
  { value: 'sem_pf', label: 'Sem saldo em PF' },
  { value: 'fho', label: 'Com saldo em FHO' },
  { value: 'sem_fho', label: 'Sem saldo em FHO' },
];

const SALDO_OPOSTO: Record<SaldoEstoque, SaldoEstoque> = {
  com_saldo: 'sem_saldo',
  sem_saldo: 'com_saldo',
  pf: 'sem_pf',
  sem_pf: 'pf',
  fho: 'sem_fho',
  sem_fho: 'fho',
};

function saldosSemConflito(atuais: SaldoEstoque[], proximos: SaldoEstoque[]): SaldoEstoque[] {
  const adicionados = proximos.filter((valor) => !atuais.includes(valor));
  for (let i = adicionados.length - 1; i >= 0; i -= 1) {
    if (adicionados[i] === 'com_saldo' || adicionados[i] === 'sem_saldo') {
      return [adicionados[i]];
    }
  }

  const resultado = [...proximos];
  for (const valor of adicionados) {
    const oposto = SALDO_OPOSTO[valor];
    const indice = resultado.indexOf(oposto);
    if (indice >= 0) resultado.splice(indice, 1);
  }
  if (adicionados.length === 0) return resultado;
  return resultado.filter((valor) => valor !== 'com_saldo' && valor !== 'sem_saldo');
}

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
  sessao: string;
  prateleira: string;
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

function rotuloProduto(item?: EstoqueSaldo | null): string {
  if (!item) return '';
  const codigo = item.cprodutos?.trim() ?? '';
  const descricao = item.descricao?.trim() ?? '';
  if (codigo && descricao) return `${codigo} ${descricao}`;
  return codigo || descricao;
}

function ProdutoCompletoCellRenderer(params: ICellRendererParams<EstoqueSaldo>) {
  const item = params.data;
  if (!item) return null;
  const codigo = item.cprodutos?.trim() ?? '';
  const descricao = item.descricao?.trim() ?? '';
  return (
    <span className="estoque-produto-celula">
      <span className="estoque-produto-codigo">{codigo}</span>
      <span className="estoque-produto-descricao">{descricao}</span>
    </span>
  );
}

const COLUNA_PRODUTO_COMPLETO: ColDef<EstoqueSaldo> = {
  colId: 'produto_completo',
  headerName: 'Produto (Código + Descrição)',
  headerValueGetter: () => 'Produto',
  valueGetter: (params) => rotuloProduto(params.data),
  cellRenderer: ProdutoCompletoCellRenderer,
  width: gridColumnWidth(2.8, 340),
  minWidth: 240,
  initialPinned: 'left',
};

function rotuloAlmoxarifado(item?: EstoqueSaldo | null): string {
  if (!item) return '';
  if (item.almox_desc === 'Total' || item.amx_codigo === 'Total') return 'Total';
  const codigo = item.amx_codigo?.trim() ?? '';
  const descricao = item.almox_desc?.trim() ?? '';
  if (codigo && descricao) return `${codigo} ${descricao}`;
  return codigo || descricao;
}

function AlmoxarifadoCellRenderer(params: ICellRendererParams<EstoqueSaldo>) {
  const item = params.data;
  if (!item) return null;
  if (item.almox_desc === 'Total' || item.amx_codigo === 'Total') return 'Total';
  const codigo = item.amx_codigo?.trim() ?? '';
  const descricao = item.almox_desc?.trim() ?? '';
  return (
    <span className="estoque-almoxarifado-celula">
      <span className="estoque-almoxarifado-codigo">{codigo}</span>
      <span className="estoque-almoxarifado-descricao">{descricao}</span>
    </span>
  );
}

const COLUNA_ALMOXARIFADO: ColDef<EstoqueSaldo> = {
  colId: 'almoxarifado',
  headerName: 'Almoxarifado',
  valueGetter: (params) => rotuloAlmoxarifado(params.data),
  cellRenderer: AlmoxarifadoCellRenderer,
  width: gridColumnWidth(2, 240),
  minWidth: 180,
};

async function mensagemErroExportacao(error: unknown): Promise<string> {
  const data = (error as { response?: { data?: unknown } })?.response?.data;
  if (data instanceof Blob) {
    try {
      const parsed = JSON.parse(await data.text()) as { message?: string };
      if (parsed.message?.trim()) return parsed.message.trim();
    } catch {
      return 'Não foi possível exportar a planilha.';
    }
  }
  return getApiErrorMessage(error, 'Não foi possível exportar a planilha.');
}

function baixarPlanilha(conteudo: Blob, nome: string) {
  const url = URL.createObjectURL(conteudo);
  const link = document.createElement('a');
  link.href = url;
  link.download = nome;
  link.click();
  URL.revokeObjectURL(url);
}

function IconeExcel() {
  return (
    <span role="img" aria-label="Excel" className="anticon">
      <svg viewBox="0 0 24 24" width="1em" height="1em" aria-hidden="true">
        <rect x="1.5" y="1.5" width="21" height="21" rx="2.5" fill="#217346" />
        <path
          d="M7.1 6.6h2.5l2.4 4.2 2.4-4.2h2.5L13.5 12l3.5 5.4h-2.6L12 13.1l-2.4 4.3H7l3.5-5.4-3.4-5.4z"
          fill="#fff"
        />
      </svg>
    </span>
  );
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
  const [saldosSelecionados, setSaldosSelecionados] = useState<SaldoEstoque[]>([]);
  const [grupos, setGrupos] = useState<string[]>([]);
  const [subgrupos, setSubgrupos] = useState<string[]>([]);
  const [almoxarifados, setAlmoxarifados] = useState<string[]>([]);
  const [filtrosProntos, setFiltrosProntos] = useState(false);
  const [filtrosAbertos, setFiltrosAbertos] = useState(false);
  const [exportando, setExportando] = useState(false);
  const [dialogoAlmoxExportacao, setDialogoAlmoxExportacao] = useState(false);
  const [almoxExportacao, setAlmoxExportacao] = useState<string>();
  const [almoxarifadosDialogo, setAlmoxarifadosDialogo] = useState<EstoqueAlmox[]>([]);
  const [carregandoAlmoxDialogo, setCarregandoAlmoxDialogo] = useState(false);
  const [visao, setVisao] = useState<VisaoEstoque>('almoxarifados');
  const [produtoSelecionado, setProdutoSelecionado] = useState<EstoqueSaldo | null>(null);
  const [detalhesAberto, setDetalhesAberto] = useState(false);
  const detalhesGridApiRef = useRef<GridApi<EstoqueSaldo> | null>(null);
  const principalGridApiRef = useRef<GridApi<EstoqueSaldo> | null>(null);
  const [larguraDetalhes, setLarguraDetalhes] = useState(LARGURA_DETALHES_PADRAO);
  const [layoutEstreito, setLayoutEstreito] = useState(() => window.innerWidth < LARGURA_SPLIT_MINIMA + 120);
  const areaConsultaRef = useRef<HTMLDivElement | null>(null);
  const skipSaveRef = useRef(false);
  const pageSize = 50;

  useEffect(() => {
    const area = areaConsultaRef.current;
    if (!area) return;
    const atualizar = () => setLayoutEstreito(area.clientWidth < LARGURA_SPLIT_MINIMA);
    atualizar();
    const observer = new ResizeObserver(atualizar);
    observer.observe(area);
    return () => observer.disconnect();
  }, []);

  const preferencesQuery = useQuery({
    queryKey: ['preferences'],
    queryFn: getPreferences,
    staleTime: 5 * 60_000,
  });

  useEffect(() => {
    if (!preferencesQuery.isFetched || filtrosProntos) return;
    const stored = parseFiltrosGuardados(preferencesQuery.data?.[PREF_FILTROS]);
    setSituacao(stored.situacao);
    setSaldosSelecionados(stored.saldos);
    setGrupos(stored.grupos);
    setSubgrupos(stored.subgrupos);
    setAlmoxarifados(stored.almoxarifados);
    setFiltrosAbertos(preferencesQuery.data?.[PREF_FILTROS_ABERTOS] === 'true');
    setDetalhesAberto(preferencesQuery.data?.[PREF_DETALHES] === 'true');
    setLarguraDetalhes(parseLarguraDetalhes(preferencesQuery.data?.[PREF_SEPARADOR]));
    setVisao(parseVisaoGuardada(preferencesQuery.data?.[PREF_VISAO]));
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

  const { mutate: salvarFiltrosAbertos } = useMutation({
    mutationFn: (value: boolean) => updatePreferences({ [PREF_FILTROS_ABERTOS]: String(value) }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
    onError: () => message.warning('Não foi possível guardar o estado dos filtros.'),
  });

  const { mutate: salvarDetalhes } = useMutation({
    mutationFn: (value: boolean) => updatePreferences({ [PREF_DETALHES]: String(value) }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
    onError: () => message.warning('Não foi possível guardar o estado dos detalhes.'),
  });

  const { mutate: salvarSeparador } = useMutation({
    mutationFn: (value: number) => updatePreferences({ [PREF_SEPARADOR]: String(value) }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
    onError: () => message.warning('Não foi possível guardar a posição do separador.'),
  });

  const { mutate: salvarVisao } = useMutation({
    mutationFn: (value: VisaoEstoque) => updatePreferences({ [PREF_VISAO]: value }),
    onSuccess: (all) => {
      queryClient.setQueryData(['preferences'], all);
    },
    onError: () => message.warning('Não foi possível guardar a visão.'),
  });

  useEffect(() => {
    if (!filtrosProntos) return;
    if (skipSaveRef.current) {
      skipSaveRef.current = false;
      return;
    }
    const timer = window.setTimeout(() => {
      salvarFiltros(JSON.stringify({ situacao, saldos: saldosSelecionados, grupos, subgrupos, almoxarifados }));
    }, 400);
    return () => window.clearTimeout(timer);
  }, [almoxarifados, filtrosProntos, grupos, saldosSelecionados, salvarFiltros, situacao, subgrupos]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(draft.trim());
      setPage(1);
    }, 350);
    return () => window.clearTimeout(timer);
  }, [draft]);

  const filtrosCombos = {
    search,
    situacao,
    saldos: saldosSelecionados.join(','),
    subgrupos: subgrupos.join(','),
  };

  const gruposQuery = useQuery({
    queryKey: ['estoque-consulta-multi-grupos', { ...filtrosCombos, almoxarifados: almoxarifados.join(',') }],
    enabled: filtrosProntos,
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueGrupo[] }>('/estoque-consulta-multi/grupos', {
        params: { relacionados: '1', ...filtrosCombos, almoxarifados: almoxarifados.join(',') },
      });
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

  const almoxarifadosPermitidosQuery = useQuery({
    queryKey: ['estoque-consulta-multi-almoxarifados'],
    enabled: filtrosProntos,
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueAlmox[] }>('/estoque-consulta-multi/almoxarifados');
      return data.items;
    },
  });

  const almoxarifadosRelacionadosQuery = useQuery({
    queryKey: ['estoque-consulta-multi-almoxarifados-relacionados', { ...filtrosCombos, grupos: grupos.join(',') }],
    enabled: filtrosProntos,
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueAlmox[] }>('/estoque-consulta-multi/almoxarifados', {
        params: { relacionados: '1', ...filtrosCombos, grupos: grupos.join(',') },
      });
      return data.items;
    },
  });

  const almoxarifadosCombo = almoxarifadosRelacionadosQuery.data ?? [];
  const almoxarifadosComboCarregando = almoxarifadosRelacionadosQuery.isLoading;

  useEffect(() => {
    const permitidos = new Set((almoxarifadosPermitidosQuery.data ?? []).map((item) => item.codigo));
    if (permitidos.size === 0) return;
    setAlmoxarifados((atuais) => {
      const filtrados = atuais.filter((codigo) => permitidos.has(codigo));
      return filtrados.length === atuais.length ? atuais : filtrados;
    });
  }, [almoxarifadosPermitidosQuery.data]);

  const saldos = useQuery({
    queryKey: ['estoque-consulta-multi', visao, page, search, situacao, saldosSelecionados, grupos, subgrupos, almoxarifados],
    enabled: filtrosProntos,
    retry: false,
    placeholderData: (previousData, previousQuery) =>
      previousQuery?.queryKey[1] === visao ? previousData : undefined,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueSaldo[]; total: number }>('/estoque-consulta-multi', {
        params: {
          page,
          page_size: pageSize,
          search,
          situacao,
          saldos: saldosSelecionados.join(','),
          grupos: grupos.join(','),
          subgrupos: subgrupos.join(','),
          almoxarifados: almoxarifados.join(','),
          visao,
        },
      });
      return data;
    },
  });

  const colunasNumericas = useMemo<ColDef<EstoqueSaldo>[]>(
    () => [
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

  const columnDefsAlmox = useMemo<ColDef<EstoqueSaldo>[]>(
    () => [
      COLUNA_PRODUTO_COMPLETO,
      { field: 'cprodutos', headerName: 'Produto', width: gridColumnWidth(1, 130), minWidth: 110 },
      { field: 'descricao', headerName: 'Descrição', width: gridColumnWidth(2.4, 280), minWidth: 220 },
      { field: 'grupo', headerName: 'Grupo', width: gridColumnWidth(1.6, 200), minWidth: 150 },
      { field: 'subgrupo', headerName: 'Sub-Grupo', width: gridColumnWidth(1.6, 200), minWidth: 150 },
      { field: 'unidade', headerName: 'Un.', width: gridColumnWidth(0.5, 70), minWidth: 60 },
      COLUNA_ALMOXARIFADO,
      { field: 'sessao', headerName: 'Sessão', width: gridColumnWidth(0.8, 110), minWidth: 90 },
      { field: 'prateleira', headerName: 'Prateleira', width: gridColumnWidth(0.8, 120), minWidth: 100 },
      ...colunasNumericas,
    ],
    [colunasNumericas],
  );

  const columnDefsProdutos = useMemo<ColDef<EstoqueSaldo>[]>(
    () => [
      COLUNA_PRODUTO_COMPLETO,
      { field: 'cprodutos', headerName: 'Produto', width: gridColumnWidth(1, 130), minWidth: 110 },
      { field: 'descricao', headerName: 'Descrição', width: gridColumnWidth(2.4, 280), minWidth: 220 },
      { field: 'grupo', headerName: 'Grupo', width: gridColumnWidth(1.6, 200), minWidth: 150 },
      { field: 'subgrupo', headerName: 'Sub-Grupo', width: gridColumnWidth(1.6, 200), minWidth: 150 },
      { field: 'unidade', headerName: 'Un.', width: gridColumnWidth(0.5, 70), minWidth: 60 },
    ],
    [],
  );

  const visaoAlmox = useGridColumnVisibility({
    storageKey: STORAGE_COLUNAS_ALMOX,
    columns: columnDefsAlmox,
    defaultHiddenKeys: COLUNAS_OCULTAS_PADRAO,
    forcedHiddenKeys: detalhesAberto ? COLUNAS_SALDO_VALOR : SEM_COLUNAS_OCULTAS,
  });
  const visaoProdutos = useGridColumnVisibility({
    storageKey: STORAGE_COLUNAS_PRODUTOS,
    columns: columnDefsProdutos,
    defaultHiddenKeys: COLUNAS_OCULTAS_PADRAO,
  });
  const {
    visibleColumnDefs,
    visibleKeys,
    columnChooserButton,
    columnChooserDialog,
    gridPersistenceProps,
  } = visao === 'produtos' ? visaoProdutos : visaoAlmox;

  const listaConsultaChave = [
    visao,
    page,
    search,
    situacao,
    saldosSelecionados.join(','),
    grupos.join(','),
    subgrupos.join(','),
    almoxarifados.join(','),
  ].join('|');
  const listaAplicadaRef = useRef<string | null>(null);

  useEffect(() => {
    if (!filtrosProntos || !saldos.isSuccess || saldos.isPlaceholderData) return;
    if (listaAplicadaRef.current === listaConsultaChave) return;
    listaAplicadaRef.current = listaConsultaChave;
    const primeiro = saldos.data?.items[0] ?? null;
    setProdutoSelecionado(primeiro);
  }, [almoxarifados, filtrosProntos, grupos, listaConsultaChave, page, saldos.data, saldos.isPlaceholderData, saldos.isSuccess, saldosSelecionados, search, situacao, subgrupos, visao]);

  const detalhesQuery = useQuery({
    queryKey: ['estoque-consulta-multi-detalhes', produtoSelecionado?.cprodutos],
    enabled: detalhesAberto && Boolean(produtoSelecionado?.cprodutos),
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: EstoqueSaldo[] }>('/estoque-consulta-multi/detalhes', {
        params: { produto: produtoSelecionado?.cprodutos },
      });
      return data.items;
    },
  });

  const colunasDetalhe = useMemo<ColDef<EstoqueSaldo>[]>(
    () => [
      { ...COLUNA_ALMOXARIFADO, flex: 1 },
      { field: 'sessao', headerName: 'Sessão', width: gridColumnWidth(0.8, 110), minWidth: 90 },
      { field: 'prateleira', headerName: 'Prateleira', width: gridColumnWidth(0.8, 120), minWidth: 100 },
      ...colunasNumericas,
    ],
    [colunasNumericas],
  );

  const {
    visibleColumnDefs: colunasDetalheVisiveis,
    columnChooserButton: botaoColunasDetalhe,
    columnChooserDialog: dialogoColunasDetalhe,
    gridPersistenceProps: persistenciaDetalhe,
  } = useGridColumnVisibility({
    storageKey: STORAGE_COLUNAS_DETALHES,
    columns: colunasDetalhe,
    defaultHiddenKeys: COLUNAS_DETALHE_OCULTAS_PADRAO,
  });

  const totaisDetalhe = useMemo<EstoqueSaldo[]>(() => {
    const items = detalhesQuery.data ?? [];
    if (items.length === 0) return [];
    const soma = (campo: 'saldo_psga' | 'saldo_fho' | 'saldo_total' | 'valor_psga' | 'valor_fho' | 'valor_total') =>
      items.reduce((total, item) => total + (item[campo] ?? 0), 0);
    return [{
      cprodutos: '',
      descricao: '',
      grupo: '',
      subgrupo: '',
      unidade: '',
      inativo: false,
      amx_codigo: '',
      almox_desc: 'Total',
      sessao: '',
      prateleira: '',
      saldo_psga: soma('saldo_psga'),
      saldo_fho: soma('saldo_fho'),
      saldo_total: soma('saldo_total'),
      valor_psga: soma('valor_psga'),
      valor_fho: soma('valor_fho'),
      valor_total: soma('valor_total'),
    }];
  }, [detalhesQuery.data]);

  const getRowStyle = useCallback((params: RowClassParams<EstoqueSaldo>) => {
    if (params.node.rowPinned) return { fontWeight: 600 };
    return estiloLinhaInativa(params);
  }, []);

  const selecionarProduto = useCallback((event: RowClickedEvent<EstoqueSaldo>) => {
    if (event.data) setProdutoSelecionado(event.data);
  }, []);

  const linhaPrincipalSelecionada = useCallback((item?: EstoqueSaldo | null) => {
    if (!item || !produtoSelecionado) return false;
    if (item.cprodutos !== produtoSelecionado.cprodutos) return false;
    if (visao === 'produtos') return true;
    return item.amx_codigo === produtoSelecionado.amx_codigo;
  }, [produtoSelecionado, visao]);

  const classeLinhaPrincipal = useCallback((params: RowClassParams<EstoqueSaldo>) => {
    const classes: string[] = [];
    if (params.data?.inativo) classes.push('estoque-linha-inativa');
    if (linhaPrincipalSelecionada(params.data)) classes.push('estoque-linha-selecionada');
    return classes.length > 0 ? classes.join(' ') : undefined;
  }, [linhaPrincipalSelecionada]);

  const onPrincipalGridReady = useCallback((event: GridReadyEvent<EstoqueSaldo>) => {
    gridPersistenceProps.onGridReady(event);
    principalGridApiRef.current = event.api;
  }, [gridPersistenceProps]);

  const destacarAlmoxarifadoDetalhe = useCallback((params: RowClassParams<EstoqueSaldo>) => {
    const classes: string[] = [];
    if (params.data?.inativo) classes.push('estoque-linha-inativa');
    if (
      detalhesAberto
      && visao === 'almoxarifados'
      && produtoSelecionado
      && params.data
      && params.data.almox_desc !== 'Total'
      && params.data.cprodutos === produtoSelecionado.cprodutos
      && params.data.amx_codigo === produtoSelecionado.amx_codigo
    ) {
      classes.push('estoque-linha-almox-selecionado');
    }
    return classes.length > 0 ? classes.join(' ') : undefined;
  }, [detalhesAberto, produtoSelecionado, visao]);

  const onDetalhesGridReady = useCallback((event: GridReadyEvent<EstoqueSaldo>) => {
    persistenciaDetalhe.onGridReady(event);
    detalhesGridApiRef.current = event.api;
  }, [persistenciaDetalhe]);

  useEffect(() => {
    const api = principalGridApiRef.current;
    if (!api) return;
    api.redrawRows();
    if (!produtoSelecionado) return;
    const rowId = visao === 'produtos'
      ? produtoSelecionado.cprodutos
      : `${produtoSelecionado.cprodutos}|${produtoSelecionado.amx_codigo}`;
    const node = api.getRowNode(rowId);
    if (node) api.ensureNodeVisible(node, 'middle');
  }, [produtoSelecionado, saldos.data, visao]);

  useEffect(() => {
    const api = detalhesGridApiRef.current;
    if (!api || !detalhesAberto) return;
    api.redrawRows();
    if (visao !== 'almoxarifados' || !produtoSelecionado?.amx_codigo) return;
    const node = api.getRowNode(`${produtoSelecionado.cprodutos}|${produtoSelecionado.amx_codigo}`);
    if (node) api.ensureNodeVisible(node, 'middle');
  }, [detalhesAberto, detalhesQuery.data, produtoSelecionado, visao]);

  const erro = saldos.error ? getApiErrorMessage(saldos.error, 'Erro ao consultar o estoque') : '';
  const filtrosAtivos =
    (situacao !== 'ativos' ? 1 : 0)
    + (saldosSelecionados.length > 0 ? 1 : 0)
    + (grupos.length > 0 ? 1 : 0)
    + (subgrupos.length > 0 ? 1 : 0)
    + (almoxarifados.length > 0 ? 1 : 0);

  const limparFiltros = () => {
    setSituacao('ativos');
    setSaldosSelecionados([]);
    setGrupos([]);
    setSubgrupos([]);
    setAlmoxarifados([]);
    setPage(1);
  };

  const exportarPlanilha = async (almoxarifadosExportacao = almoxarifados) => {
    setExportando(true);
    try {
      const { data } = await api.get<Blob>('/estoque-consulta-multi/exportar', {
        params: {
          search,
          situacao,
          saldos: saldosSelecionados.join(','),
          grupos: grupos.join(','),
          subgrupos: subgrupos.join(','),
          almoxarifados: almoxarifadosExportacao.join(','),
          visao,
          colunas: visibleKeys.join(','),
        },
        responseType: 'blob',
      });
      baixarPlanilha(data, visao === 'produtos' ? 'estoque-produtos.xlsx' : 'estoque-multi-empresa.xlsx');
    } catch (error) {
      message.error(await mensagemErroExportacao(error));
    } finally {
      setExportando(false);
    }
  };

  const iniciarExportacao = async () => {
    if (visao !== 'produtos' || almoxarifados.length === 1) {
      void exportarPlanilha();
      return;
    }
    setCarregandoAlmoxDialogo(true);
    try {
      const { data } = await api.get<{ items: EstoqueAlmox[] }>('/estoque-consulta-multi/almoxarifados', {
        params: {
          relacionados: '1',
          search,
          situacao,
          saldos: saldosSelecionados.join(','),
          grupos: grupos.join(','),
          subgrupos: subgrupos.join(','),
          almoxarifados: almoxarifados.join(','),
        },
      });
      const items = data.items ?? [];
      if (items.length === 0) {
        message.error('Não há almoxarifado disponível para exportar.');
        return;
      }
      setAlmoxarifadosDialogo(items);
      setAlmoxExportacao(items.length === 1 ? items[0].codigo : undefined);
      setDialogoAlmoxExportacao(true);
    } catch (error) {
      message.error(getApiErrorMessage(error, 'Não foi possível carregar os almoxarifados.'));
    } finally {
      setCarregandoAlmoxDialogo(false);
    }
  };

  const confirmarExportacaoProdutos = () => {
    if (!almoxExportacao) {
      message.error('Escolha o almoxarifado para exportar.');
      return;
    }
    setDialogoAlmoxExportacao(false);
    void exportarPlanilha([almoxExportacao]);
  };

  const cardPrincipal = (
    <Card
      size="small"
      style={{ height: '100%', minWidth: 0, minHeight: 0, display: 'flex', flexDirection: 'column' }}
      styles={{ body: { flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', padding: 12 } }}
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, marginBottom: 8, flexWrap: 'wrap' }}>
        <Radio.Group
          optionType="button"
          buttonStyle="solid"
          value={visao}
          options={VISAO_OPCOES}
          onChange={(event) => {
            const proxima = event.target.value as VisaoEstoque;
            setVisao(proxima);
            setPage(1);
            salvarVisao(proxima);
          }}
        />
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          <Button
            size="small"
            icon={<IconeExcel />}
            loading={exportando || carregandoAlmoxDialogo}
            disabled={!filtrosProntos}
            onClick={() => void iniciarExportacao()}
          >
            Exportar
          </Button>
          {columnChooserButton}
          <Button
            size="small"
            type={detalhesAberto ? 'primary' : 'default'}
            onClick={() => {
              setDetalhesAberto((aberto) => {
                const proximo = !aberto;
                salvarDetalhes(proximo);
                return proximo;
              });
            }}
          >
            Detalhes
          </Button>
        </div>
      </div>
      <div className="crud-grid-fill" style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={!filtrosProntos || saldos.isLoading}>
          <AgGridContainer className="estoque-grid" height="100%" style={{ flex: 1, minHeight: 0 }}>
            <AgGridThemed<EstoqueSaldo>
              key={visao}
              animateRows={false}
              {...gridPersistenceProps}
              onGridReady={onPrincipalGridReady}
              rowData={saldos.data?.items ?? []}
              columnDefs={visibleColumnDefs}
              getRowId={(params) => (visao === 'produtos' ? params.data.cprodutos : `${params.data.cprodutos}|${params.data.amx_codigo}`)}
              getRowStyle={getRowStyle}
              getRowClass={classeLinhaPrincipal}
              defaultColDef={{ sortable: true, filter: true, resizable: true }}
              rowSelection={{ mode: 'singleRow', checkboxes: false, enableClickSelection: true }}
              onRowClicked={selecionarProduto}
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
    </Card>
  );

  const cardDetalhes = (
    <Card
      size="small"
      title="Detalhes"
      extra={botaoColunasDetalhe}
      style={{ height: '100%', width: '100%', minHeight: 0, display: 'flex', flexDirection: 'column' }}
      styles={{ body: { flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', padding: 12 } }}
    >
      <div style={{ marginBottom: 8 }}>
        {produtoSelecionado
          ? `${produtoSelecionado.cprodutos} ${produtoSelecionado.descricao}`
          : 'Selecione um produto no grid.'}
      </div>
      {detalhesQuery.error && (
        <Alert
          type="warning"
          showIcon
          message={getApiErrorMessage(detalhesQuery.error, 'Erro ao consultar os almoxarifados do produto')}
          style={{ marginBottom: 8 }}
        />
      )}
      <div className="crud-grid-fill" style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={detalhesQuery.isFetching}>
          <AgGridContainer className="estoque-grid" height="100%" style={{ flex: 1, minHeight: 0 }}>
            <AgGridThemed<EstoqueSaldo>
              animateRows={false}
              {...persistenciaDetalhe}
              onGridReady={onDetalhesGridReady}
              rowData={produtoSelecionado ? (detalhesQuery.data ?? []) : []}
              pinnedBottomRowData={produtoSelecionado ? totaisDetalhe : []}
              columnDefs={colunasDetalheVisiveis}
              getRowId={(params) => (params.data.almox_desc === 'Total' ? 'total-detalhe' : `${params.data.cprodutos}|${params.data.amx_codigo}`)}
              getRowStyle={getRowStyle}
              getRowClass={destacarAlmoxarifadoDetalhe}
              defaultColDef={{ sortable: true, filter: true, resizable: true }}
            />
          </AgGridContainer>
        </Spin>
      </div>
    </Card>
  );

  return (
    <div className="page-fill-height">
      <div>
        <Title level={2} style={{ marginBottom: 4 }}>Estoque multi-empresa</Title>
      </div>

      <div style={{ display: 'flex', alignItems: 'flex-end', gap: 8, flexWrap: 'wrap' }}>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4, width: 378, maxWidth: '100%' }}>
          Busca
          <Input.Search
            allowClear
            placeholder="Buscar por código ou descrição"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            style={{ width: '100%' }}
          />
        </label>
        <Badge count={filtrosAtivos} size="small" offset={[-4, 4]}>
          <Button
            icon={<FilterOutlined />}
            type={filtrosAbertos || filtrosAtivos > 0 ? 'primary' : 'default'}
            onClick={() => {
              setFiltrosAbertos((aberto) => {
                const proximo = !aberto;
                salvarFiltrosAbertos(proximo);
                return proximo;
              });
            }}
          >
            Filtros
          </Button>
        </Badge>
      </div>

      {filtrosAbertos && (
        <Card size="small" style={{ marginTop: 8 }} styles={{ body: { padding: 12 } }}>
          <div style={{ display: 'flex', alignItems: 'flex-end', gap: 16, flexWrap: 'wrap' }}>
            <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
              Situação
              <Select<SituacaoEstoque>
                value={situacao}
                options={SITUACAO_OPCOES}
                style={{ width: 101 }}
                onChange={(value) => {
                  setSituacao(value);
                  setPage(1);
                }}
              />
            </label>
            <label style={{ display: 'flex', flexDirection: 'column', gap: 4, flex: '1 1 160px', maxWidth: 220, minWidth: 0 }}>
              Saldos
              <Select
                mode="multiple"
                allowClear
                maxTagCount="responsive"
                placeholder="Todos"
                value={saldosSelecionados}
                options={SALDO_OPCOES}
                style={{ width: '100%' }}
                onChange={(values: SaldoEstoque[]) => {
                  setSaldosSelecionados((atuais) => saldosSemConflito(atuais, values));
                  setPage(1);
                }}
              />
            </label>
            <label style={{ display: 'flex', flexDirection: 'column', gap: 4, flex: '1 1 180px', maxWidth: 280, minWidth: 0 }}>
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
                style={{ width: '100%' }}
                onChange={(values) => {
                  setGrupos(values);
                  setSubgrupos((atuais) => atuais.filter((codigo) =>
                    (subgruposQuery.data ?? []).some((item) => item.codigo === codigo && (values.length === 0 || values.includes(item.grupo))),
                  ));
                  setPage(1);
                }}
              />
            </label>
            <label style={{ display: 'flex', flexDirection: 'column', gap: 4, flex: '1 1 180px', maxWidth: 280, minWidth: 0 }}>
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
                style={{ width: '100%' }}
                onChange={(values) => {
                  setSubgrupos(values);
                  setPage(1);
                }}
              />
            </label>
            <label style={{ display: 'flex', flexDirection: 'column', gap: 4, flex: '1 1 180px', maxWidth: 280, minWidth: 0 }}>
              Almoxarifado
              <Select
                mode="multiple"
                allowClear
                showSearch
                maxTagCount="responsive"
                placeholder="Todos"
                loading={almoxarifadosComboCarregando}
                value={almoxarifados}
                options={almoxarifadosCombo.map((item) => ({
                  value: item.codigo,
                  label: item.descricao ? `${item.codigo} ${item.descricao}` : item.codigo,
                }))}
                optionFilterProp="label"
                style={{ width: '100%' }}
                onChange={(values) => {
                  setAlmoxarifados(values);
                  setPage(1);
                }}
              />
            </label>
            {filtrosAtivos > 0 && (
              <Button onClick={limparFiltros}>Limpar filtros</Button>
            )}
          </div>
        </Card>
      )}

      {erro && <Alert type="warning" showIcon message={erro} />}

      <div ref={areaConsultaRef} style={{ flex: 1, minHeight: 0, marginTop: 8 }}>
        {layoutEstreito ? (
          <div className="estoque-consulta-empilhada">
            <div className="estoque-consulta-empilhada-principal">
              {cardPrincipal}
            </div>
            {detalhesAberto && (
              <div className="estoque-consulta-empilhada-detalhes">
                {cardDetalhes}
              </div>
            )}
          </div>
        ) : (
        <Splitter
          style={{ height: '100%' }}
          onResize={(sizes) => {
            if (sizes[1] != null) setLarguraDetalhes(Math.round(sizes[1]));
          }}
          onResizeEnd={(sizes) => {
            const largura = Math.round(sizes[1] ?? larguraDetalhes);
            if (largura < LARGURA_DETALHES_MINIMA) return;
            setLarguraDetalhes(largura);
            if (filtrosProntos) salvarSeparador(largura);
          }}
        >
        <Splitter.Panel min={LARGURA_PAINEL_PRINCIPAL_MINIMA}>
        {cardPrincipal}
        </Splitter.Panel>
        {detalhesAberto && (
        <Splitter.Panel size={larguraDetalhes} min={LARGURA_DETALHES_MINIMA}>
          {cardDetalhes}
        </Splitter.Panel>
        )}
        </Splitter>
        )}
      </div>

      {columnChooserDialog}
      {dialogoColunasDetalhe}
      <Modal
        title="Escolher almoxarifado"
        open={dialogoAlmoxExportacao}
        onCancel={() => setDialogoAlmoxExportacao(false)}
        onOk={confirmarExportacaoProdutos}
        okText="Exportar"
        cancelText="Cancelar"
        confirmLoading={exportando}
        destroyOnClose
      >
        <Select
          showSearch
          placeholder="Almoxarifado"
          value={almoxExportacao}
          options={almoxarifadosDialogo.map((item) => ({
            value: item.codigo,
            label: item.descricao ? `${item.codigo} ${item.descricao}` : item.codigo,
          }))}
          optionFilterProp="label"
          style={{ width: '100%' }}
          onChange={setAlmoxExportacao}
        />
      </Modal>
    </div>
  );
}
