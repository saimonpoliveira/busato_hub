import { useQuery } from '@tanstack/react-query';
import { Alert, Input, Pagination, Select, Spin, Typography } from 'antd';
import type { ColDef } from 'ag-grid-community';
import dayjs from 'dayjs';
import { useEffect, useMemo, useState } from 'react';
import { api } from '../api/client';
import { getApiErrorMessage } from '../api/errors';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';
import { formatDecimal } from '../utils/formatNumber';

const { Title, Paragraph } = Typography;

interface EmpresaConsulta {
  id: number;
  nome: string;
  datasource_id: number | null;
  datasource_name: string;
}

interface NotaDfe {
  chave: string;
  numero: string;
  serie: string;
  emissao: string | null;
  cnpj_emitente: string;
  emitente: string;
  documento_destinatario: string;
  destinatario: string;
  uf: string;
  valor: number | null;
  situacao: string;
  protocolo: string;
  recebimento: string | null;
}

function formatarData(value: unknown): string {
  if (!value) {
    return '—';
  }
  const data = dayjs(String(value));
  return data.isValid() ? data.format('DD/MM/YYYY HH:mm') : '—';
}

export function ConsultaDfePage() {
  const [empresaId, setEmpresaId] = useState<number | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState('');
  const [draft, setDraft] = useState('');
  const pageSize = 50;

  const empresas = useQuery({
    queryKey: ['dfe-empresas', 'consulta'],
    queryFn: async () => {
      const { data } = await api.get<{ items: EmpresaConsulta[] }>('/dfe-empresas', {
        params: { page: 1, page_size: 200 },
      });
      return data.items;
    },
  });

  const comBase = useMemo(
    () => (empresas.data ?? []).filter((item) => item.datasource_id),
    [empresas.data],
  );

  useEffect(() => {
    if (empresaId == null && comBase.length === 1) {
      setEmpresaId(comBase[0].id);
    }
  }, [comBase, empresaId]);

  const notas = useQuery({
    queryKey: ['dfe-consulta', empresaId, page, search],
    enabled: empresaId != null,
    retry: false,
    queryFn: async () => {
      const { data } = await api.get<{ items: NotaDfe[]; total: number }>('/dfe-consulta', {
        params: { empresa_id: empresaId, page, page_size: pageSize, search },
      });
      return data;
    },
  });

  const columnDefs = useMemo<ColDef<NotaDfe>[]>(
    () => [
      { field: 'chave', headerName: 'Chave', width: gridColumnWidth(3.2, 360), minWidth: 280 },
      { field: 'numero', headerName: 'Número', width: gridColumnWidth(0.8, 110), minWidth: 90 },
      { field: 'serie', headerName: 'Série', width: gridColumnWidth(0.6, 80), minWidth: 70 },
      {
        field: 'emissao',
        headerName: 'Emissão',
        width: gridColumnWidth(1.3, 160),
        minWidth: 140,
        valueFormatter: (params) => formatarData(params.value),
      },
      { field: 'emitente', headerName: 'Emitente', width: gridColumnWidth(2, 220), minWidth: 180 },
      { field: 'cnpj_emitente', headerName: 'CNPJ emitente', width: gridColumnWidth(1.3, 160), minWidth: 140 },
      { field: 'destinatario', headerName: 'Destinatário', width: gridColumnWidth(2, 220), minWidth: 180 },
      { field: 'uf', headerName: 'UF', width: gridColumnWidth(0.5, 70), minWidth: 60 },
      {
        field: 'valor',
        headerName: 'Valor',
        width: gridColumnWidth(1, 130),
        minWidth: 110,
        valueFormatter: (params) => (params.value == null ? '—' : formatDecimal(params.value)),
      },
      { field: 'situacao', headerName: 'Situação', width: gridColumnWidth(1.4, 170), minWidth: 140 },
      { field: 'protocolo', headerName: 'Protocolo', width: gridColumnWidth(1.3, 160), minWidth: 140 },
      {
        field: 'recebimento',
        headerName: 'Recebimento',
        width: gridColumnWidth(1.3, 160),
        minWidth: 140,
        valueFormatter: (params) => formatarData(params.value),
      },
    ],
    [],
  );

  const erro = notas.error ? getApiErrorMessage(notas.error, 'Erro ao consultar a CIMPNFE') : '';

  return (
    <div className="page-fill-height">
      <div>
        <Title level={2} style={{ marginBottom: 4 }}>Consulta DF-e</Title>
        <Paragraph type="secondary">Notas gravadas na CIMPNFE da base definida na empresa.</Paragraph>
      </div>

      <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
        <Select
          style={{ minWidth: 280 }}
          placeholder="Empresa"
          loading={empresas.isLoading}
          value={empresaId ?? undefined}
          options={comBase.map((item) => ({
            value: item.id,
            label: item.datasource_name ? `${item.nome} — ${item.datasource_name}` : item.nome,
          }))}
          onChange={(value) => {
            setEmpresaId(value);
            setPage(1);
          }}
          showSearch
          optionFilterProp="label"
        />
        <Input.Search
          allowClear
          style={{ width: 320 }}
          placeholder="Chave, CNPJ ou nome"
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          onSearch={(value) => {
            setSearch(value.trim());
            setPage(1);
          }}
        />
      </div>

      {empresaId == null && !empresas.isLoading && (
        <Alert type="info" showIcon message="Selecione uma empresa com base DF-e para listar as notas." />
      )}
      {erro && <Alert type="warning" showIcon message={erro} />}

      <div className="crud-grid-fill" style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={notas.isFetching}>
          <AgGridContainer height="100%" style={{ flex: 1, minHeight: 0 }}>
            <AgGridThemed<NotaDfe>
              rowData={notas.data?.items ?? []}
              columnDefs={columnDefs}
              getRowId={(params) => params.data.chave || `${params.data.numero}-${params.data.serie}`}
              defaultColDef={{ sortable: true, filter: true, resizable: true }}
            />
          </AgGridContainer>
        </Spin>
      </div>
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <Pagination
          current={page}
          pageSize={pageSize}
          total={notas.data?.total ?? 0}
          showSizeChanger={false}
          onChange={setPage}
        />
      </div>
    </div>
  );
}
