import { PlusOutlined } from '@ant-design/icons';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { App, Button, Form, Input, Modal, Pagination, Radio, Select, Spin, Switch, Table, Typography } from 'antd';
import type { ColDef } from 'ag-grid-community';
import { useMemo, useState } from 'react';
import { api } from '../api/client';
import { getApiErrorMessage } from '../api/errors';
import { useCrudList, useCrudMutations } from '../api/crud';
import {
  GradeCertificados,
  selecaoParaVinculos,
  vinculosParaSelecao,
  type VinculoSelecao,
} from '../components/dfecertificate/GradeCertificados';
import { ActionsCellRenderer, type CrudGridContext } from '../components/crud/ActionsCellRenderer';
import { AgGridContainer } from '../components/grid/AgGridContainer';
import { AgGridThemed } from '../components/grid/AgGridThemed';
import { gridColumnWidth } from '../components/grid/gridColumnUtils';

const { Title, Paragraph } = Typography;

const ENDPOINT = 'dfe-empresas';
const UFS = [
  'AC', 'AL', 'AM', 'AP', 'BA', 'CE', 'DF', 'ES', 'GO', 'MA', 'MG', 'MS',
  'MT', 'PA', 'PB', 'PE', 'PI', 'PR', 'RJ', 'RN', 'RO', 'RR', 'RS', 'SC',
  'SE', 'SP', 'TO',
];

type TipoEmpresa = 'cnpj' | 'condominio';

interface Empresa {
  id: number;
  tipo: TipoEmpresa;
  nome: string;
  nome_fantasia: string;
  cnpj: string;
  uf: string;
  inscricao_estadual: string;
  ativo: boolean;
  datasource_id: number | null;
  datasource_name: string;
}

interface EmpresaForm {
  tipo: TipoEmpresa;
  nome: string;
  nome_fantasia?: string;
  cnpj?: string;
  uf: string;
  inscricao_estadual?: string;
  ativo: boolean;
  datasource_id?: number | null;
}

function formatCNPJ(value: string): string {
  const digits = value.replace(/\D/g, '');
  if (digits.length !== 14) {
    return value;
  }
  return `${digits.slice(0, 2)}.${digits.slice(2, 5)}.${digits.slice(5, 8)}/${digits.slice(8, 12)}-${digits.slice(12)}`;
}

function formatDocumento(value: string): string {
  const digits = value.replace(/\D/g, '');
  if (digits.length === 11) {
    return `${digits.slice(0, 3)}.${digits.slice(3, 6)}.${digits.slice(6, 9)}-${digits.slice(9)}`;
  }
  if (digits.length === 14) {
    return formatCNPJ(digits);
  }
  return value || '—';
}

interface Produtor {
  id: number;
  empresa_id: number;
  nome: string;
  documento: string;
  tipo_documento: string;
  inscricao_estadual: string;
  ativo: boolean;
}

interface ProdutorForm {
  nome: string;
  documento: string;
  inscricao_estadual: string;
  ativo: boolean;
}

function tipoLabel(tipo: string): string {
  return tipo === 'condominio' ? 'Condomínio rural' : 'Empresa';
}

export function EmpresasPage() {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const [form] = Form.useForm<EmpresaForm>();
  const [produtorForm] = Form.useForm<ProdutorForm>();
  const [page, setPage] = useState(1);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Empresa | null>(null);
  const [saving, setSaving] = useState(false);
  const [produtorOpen, setProdutorOpen] = useState(false);
  const [produtorEditing, setProdutorEditing] = useState<Produtor | null>(null);
  const [produtorSaving, setProdutorSaving] = useState(false);
  const [empresaVinculos, setEmpresaVinculos] = useState<VinculoSelecao>({});
  const [produtorVinculos, setProdutorVinculos] = useState<VinculoSelecao>({});
  const pageSize = 50;
  const tipo = Form.useWatch('tipo', form) ?? 'cnpj';
  const condominio = tipo === 'condominio';

  const { data, isLoading } = useCrudList<Empresa>(ENDPOINT, page, pageSize);
  const { update, remove } = useCrudMutations(ENDPOINT);
  const fontes = useQuery({
    queryKey: ['datasources', 'sqlserver'],
    enabled: open,
    queryFn: async () => {
      const { data: response } = await api.get<{ items: { id: number; name: string; type: string }[] }>('/datasources', {
        params: { page: 1, page_size: 200 },
      });
      return response.items
        .filter((item) => item.type === 'sqlserver')
        .map((item) => ({ value: item.id, label: item.name }));
    },
  });
  const certificados = useQuery({
    queryKey: ['dfe-certificates', 'opcoes'],
    enabled: open,
    queryFn: async () => {
      const { data: response } = await api.get<{ items: { id: number; apelido: string }[] }>('/dfe-certificates', {
        params: { page: 1, page_size: 200 },
      });
      return response.items;
    },
  });
  const produtores = useQuery({
    queryKey: [ENDPOINT, editing?.id, 'produtores'],
    enabled: open && editing?.tipo === 'condominio',
    queryFn: async () => {
      const { data: response } = await api.get<{ items: Produtor[] }>(`/${ENDPOINT}/${editing!.id}/produtores`);
      return response.items;
    },
  });

  const openCreate = () => {
    setEditing(null);
    setEmpresaVinculos({});
    form.setFieldsValue({
      tipo: 'cnpj',
      nome: '',
      nome_fantasia: '',
      cnpj: '',
      uf: undefined,
      inscricao_estadual: '',
      ativo: true,
      datasource_id: undefined,
    });
    setOpen(true);
  };

  const openEdit = async (row: Empresa) => {
    setEditing(row);
    form.setFieldsValue({
      tipo: row.tipo,
      nome: row.nome,
      nome_fantasia: row.nome_fantasia,
      cnpj: row.cnpj ? formatCNPJ(row.cnpj) : '',
      uf: row.uf,
      inscricao_estadual: row.inscricao_estadual,
      ativo: row.ativo,
      datasource_id: row.datasource_id ?? undefined,
    });
    if (row.tipo === 'cnpj') {
      try {
        const { data: response } = await api.get<{ items: { certificado_id: number; tipo_dfe: string; ambiente: string }[] }>(
          `/${ENDPOINT}/${row.id}/certificados`,
        );
        setEmpresaVinculos(vinculosParaSelecao(response.items));
      } catch {
        setEmpresaVinculos({});
      }
    } else {
      setEmpresaVinculos({});
    }
    setOpen(true);
  };

  const columnDefs = useMemo<ColDef<Empresa>[]>(
    () => [
      { field: 'nome', headerName: 'Nome', width: gridColumnWidth(2, 220), minWidth: 180 },
      {
        field: 'tipo',
        headerName: 'Tipo',
        width: gridColumnWidth(1.2, 150),
        minWidth: 140,
        valueFormatter: (params) => tipoLabel(String(params.value ?? '')),
      },
      {
        field: 'cnpj',
        headerName: 'Documento',
        width: gridColumnWidth(1.4, 170),
        minWidth: 150,
        valueFormatter: (params) => (params.value ? formatCNPJ(String(params.value)) : '—'),
      },
      { field: 'uf', headerName: 'UF', width: gridColumnWidth(0.6, 80), minWidth: 70 },
      {
        field: 'datasource_name',
        headerName: 'Base DF-e',
        width: gridColumnWidth(1.4, 170),
        minWidth: 140,
        valueFormatter: (params) => (params.value ? String(params.value) : '—'),
      },
      {
        field: 'ativo',
        headerName: 'Situação',
        width: gridColumnWidth(0.8, 110),
        minWidth: 100,
        valueFormatter: (params) => (params.value ? 'Ativa' : 'Inativa'),
      },
      {
        colId: 'actions',
        headerName: 'Ações',
        width: 110,
        pinned: 'right',
        sortable: false,
        filter: false,
        cellRenderer: ActionsCellRenderer,
      },
    ],
    [],
  );

  const gridContext = useMemo<CrudGridContext>(
    () => ({
      onEdit: (row) => openEdit(row as unknown as Empresa),
      onDelete: (row) => {
        const empresa = row as unknown as Empresa;
        modal.confirm({
          title: 'Excluir este cadastro?',
          okText: 'Excluir',
          okButtonProps: { danger: true },
          cancelText: 'Cancelar',
          onOk: async () => {
            try {
              await remove.mutateAsync(`/${ENDPOINT}/${empresa.id}`);
              message.success('Empresa excluída');
            } catch (error) {
              message.error(getApiErrorMessage(error, 'Erro ao excluir empresa'));
            }
          },
        });
      },
      canDeleteRow: () => true,
      getDeleteBlockMessage: () => '',
      canEditRow: () => true,
      getEditBlockMessage: () => '',
    }),
    [message, modal, remove],
  );

  const openProdutorCreate = () => {
    setProdutorEditing(null);
    setProdutorVinculos({});
    produtorForm.setFieldsValue({ nome: '', documento: '', inscricao_estadual: '', ativo: true });
    setProdutorOpen(true);
  };

  const openProdutorEdit = async (row: Produtor) => {
    if (!editing) {
      return;
    }
    setProdutorEditing(row);
    produtorForm.setFieldsValue({
      nome: row.nome,
      documento: formatDocumento(row.documento),
      inscricao_estadual: row.inscricao_estadual,
      ativo: row.ativo,
    });
    try {
      const { data: response } = await api.get<{ items: { certificado_id: number; tipo_dfe: string; ambiente: string }[] }>(
        `/${ENDPOINT}/${editing.id}/produtores/${row.id}/certificados`,
      );
      setProdutorVinculos(vinculosParaSelecao(response.items));
    } catch {
      setProdutorVinculos({});
    }
    setProdutorOpen(true);
  };

  const handleSave = async () => {
    const values = await form.validateFields();
    const payload = {
      tipo: values.tipo,
      nome: values.nome,
      nome_fantasia: values.tipo === 'condominio' ? '' : values.nome_fantasia ?? '',
      cnpj: values.tipo === 'condominio' ? '' : values.cnpj ?? '',
      uf: values.uf,
      inscricao_estadual: values.tipo === 'condominio' ? '' : values.inscricao_estadual ?? '',
      ativo: values.ativo,
      datasource_id: values.datasource_id ?? null,
    };
    setSaving(true);
    const wasEditing = Boolean(editing);
    try {
      let saved = editing;
      if (editing) {
        await update.mutateAsync({ url: `/${ENDPOINT}/${editing.id}`, payload });
        saved = { ...editing, nome: values.nome, uf: values.uf, ativo: values.ativo, tipo: values.tipo };
        setEditing(saved);
      } else {
        const { data: created } = await api.post<Empresa>(`/${ENDPOINT}`, payload);
        await queryClient.invalidateQueries({ queryKey: [ENDPOINT] });
        saved = created;
        setEditing(created);
        setPage(1);
      }
      if (values.tipo === 'cnpj' && saved) {
        await api.put(`/${ENDPOINT}/${saved.id}/certificados`, { vinculos: selecaoParaVinculos(empresaVinculos) });
      }
      message.success(wasEditing ? 'Empresa atualizada' : 'Empresa criada');
      if (values.tipo !== 'condominio') {
        setOpen(false);
      }
    } catch (error) {
      message.warning(getApiErrorMessage(error, 'Erro ao salvar empresa'));
    } finally {
      setSaving(false);
    }
  };

  const handleSaveProdutor = async () => {
    if (!editing) {
      return;
    }
    const values = await produtorForm.validateFields();
    const payload = {
      nome: values.nome,
      documento: values.documento,
      inscricao_estadual: values.inscricao_estadual,
      ativo: values.ativo,
    };
    setProdutorSaving(true);
    const wasEditing = Boolean(produtorEditing);
    try {
      let saved = produtorEditing;
      if (produtorEditing) {
        await api.put(`/${ENDPOINT}/${editing.id}/produtores/${produtorEditing.id}`, payload);
      } else {
        const { data: created } = await api.post<Produtor>(`/${ENDPOINT}/${editing.id}/produtores`, payload);
        saved = created;
        setProdutorEditing(created);
      }
      if (!saved) {
        return;
      }
      await api.put(`/${ENDPOINT}/${editing.id}/produtores/${saved.id}/certificados`, {
        vinculos: selecaoParaVinculos(produtorVinculos),
      });
      await queryClient.invalidateQueries({ queryKey: [ENDPOINT, editing.id, 'produtores'] });
      message.success(wasEditing ? 'Produtor atualizado' : 'Produtor criado');
      setProdutorOpen(false);
    } catch (error) {
      message.warning(getApiErrorMessage(error, 'Erro ao salvar produtor'));
    } finally {
      setProdutorSaving(false);
    }
  };

  const handleDeleteProdutor = () => {
    if (!editing || !produtorEditing) {
      return;
    }
    const produtor = produtorEditing;
    modal.confirm({
      title: 'Excluir este produtor?',
      okText: 'Excluir',
      okButtonProps: { danger: true },
      cancelText: 'Cancelar',
      onOk: async () => {
        try {
          await api.delete(`/${ENDPOINT}/${editing.id}/produtores/${produtor.id}`);
          await queryClient.invalidateQueries({ queryKey: [ENDPOINT, editing.id, 'produtores'] });
          message.success('Produtor excluído');
          setProdutorOpen(false);
        } catch (error) {
          message.error(getApiErrorMessage(error, 'Erro ao excluir produtor'));
        }
      },
    });
  };

  return (
    <div className="page-fill-height">
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 16 }}>
        <div>
          <Title level={2} style={{ marginBottom: 4 }}>Empresas</Title>
          <Paragraph type="secondary">
            Cadastre empresas com CNPJ ou condomínios rurais. O tipo não muda depois do cadastro.
          </Paragraph>
        </div>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate} style={{ marginTop: 12 }}>Nova empresa</Button>
      </div>

      <div className="crud-grid-fill" style={{ flex: 1, minHeight: 0 }}>
        <Spin spinning={isLoading}>
          <AgGridContainer height="100%" style={{ flex: 1, minHeight: 0 }}>
            <AgGridThemed<Empresa>
              rowData={data?.items ?? []}
              columnDefs={columnDefs}
              context={gridContext}
              getRowId={(params) => String(params.data.id)}
              defaultColDef={{ sortable: true, filter: true, resizable: true }}
            />
          </AgGridContainer>
        </Spin>
      </div>
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginTop: 12 }}>
        <Pagination
          current={page}
          pageSize={pageSize}
          total={data?.total ?? 0}
          showSizeChanger={false}
          onChange={setPage}
        />
      </div>

      <Modal
        title={editing ? editing.nome : 'Nova empresa'}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={handleSave}
        okText="Salvar"
        cancelText="Voltar"
        confirmLoading={saving || update.isPending}
        destroyOnClose
        width={!condominio || (editing && condominio) ? 780 : 560}
      >
        <Form form={form} layout="vertical" requiredMark={false}>
          {editing ? (
            <>
              <Form.Item name="tipo" hidden>
                <Input />
              </Form.Item>
              <Paragraph type="secondary">
                {condominio
                  ? 'Condomínio rural, sem CNPJ. Os certificados ficam em cada produtor.'
                  : 'Empresa. O tipo não muda depois do cadastro.'}
              </Paragraph>
            </>
          ) : (
            <Form.Item name="tipo" label="Tipo">
              <Radio.Group>
                <Radio value="cnpj">Empresa</Radio>
                <Radio value="condominio">Condomínio rural</Radio>
              </Radio.Group>
            </Form.Item>
          )}

          <Form.Item
            name="nome"
            label={condominio ? 'Nome do condomínio' : 'Razão social'}
            rules={[{ required: true, message: 'Informe o nome' }]}
          >
            <Input maxLength={200} />
          </Form.Item>

          {!condominio && (
            <>
              <Form.Item name="nome_fantasia" label="Nome fantasia">
                <Input maxLength={200} />
              </Form.Item>
              <Form.Item name="cnpj" label="CNPJ" rules={[{ required: true, message: 'Informe o CNPJ' }]}>
                <Input inputMode="numeric" maxLength={18} />
              </Form.Item>
              <Form.Item name="inscricao_estadual" label="Inscrição estadual">
                <Input maxLength={30} />
              </Form.Item>
            </>
          )}

          <Form.Item name="uf" label="UF" rules={[{ required: true, message: 'Selecione a UF' }]}>
            <Select options={UFS.map((uf) => ({ value: uf, label: uf }))} placeholder="Selecione" showSearch />
          </Form.Item>
          <Form.Item name="datasource_id" label="Base DF-e">
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder="Fonte SQL Server"
              loading={fontes.isLoading}
              options={fontes.data ?? []}
            />
          </Form.Item>
          <Form.Item name="ativo" label="Ativo" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>

        {!condominio && (
          <GradeCertificados
            certificados={certificados.data ?? []}
            value={empresaVinculos}
            onChange={setEmpresaVinculos}
          />
        )}

        {editing && condominio && (
          <div style={{ marginTop: 8 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
              <Typography.Title level={4} style={{ margin: 0 }}>Produtores</Typography.Title>
              <Button type="primary" icon={<PlusOutlined />} onClick={openProdutorCreate}>Novo produtor</Button>
            </div>
            <Table<Produtor>
              size="small"
              rowKey="id"
              loading={produtores.isLoading}
              dataSource={produtores.data ?? []}
              pagination={false}
              locale={{ emptyText: 'Nenhum produtor cadastrado.' }}
              columns={[
                {
                  title: 'Nome',
                  dataIndex: 'nome',
                  render: (nome: string, row) => (
                    <Button type="link" style={{ padding: 0 }} onClick={() => openProdutorEdit(row)}>{nome}</Button>
                  ),
                },
                {
                  title: 'Documento',
                  dataIndex: 'documento',
                  render: (value: string) => formatDocumento(value),
                },
                { title: 'Inscrição estadual', dataIndex: 'inscricao_estadual' },
                {
                  title: 'Situação',
                  dataIndex: 'ativo',
                  width: 100,
                  render: (ativo: boolean) => (ativo ? 'Ativo' : 'Inativo'),
                },
              ]}
            />
          </div>
        )}
      </Modal>

      <Modal
        title={produtorEditing ? produtorEditing.nome : 'Novo produtor'}
        open={produtorOpen}
        onCancel={() => setProdutorOpen(false)}
        onOk={handleSaveProdutor}
        okText="Salvar"
        cancelText="Voltar ao condomínio"
        confirmLoading={produtorSaving}
        destroyOnClose
        width={720}
        footer={(_, { OkBtn, CancelBtn }) => (
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <div>
              {produtorEditing && (
                <Button danger onClick={handleDeleteProdutor}>Excluir produtor</Button>
              )}
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <CancelBtn />
              <OkBtn />
            </div>
          </div>
        )}
      >
        <Form form={produtorForm} layout="vertical" requiredMark={false}>
          <Form.Item name="nome" label="Nome" rules={[{ required: true, message: 'Informe o nome do produtor' }]}>
            <Input maxLength={200} />
          </Form.Item>
          <Form.Item
            name="documento"
            label="CPF ou CNPJ"
            rules={[{ required: true, message: 'Informe o CPF ou CNPJ' }]}
          >
            <Input inputMode="numeric" maxLength={18} />
          </Form.Item>
          <Form.Item
            name="inscricao_estadual"
            label="Inscrição estadual"
            rules={[{ required: true, message: 'Informe a inscrição estadual' }]}
          >
            <Input maxLength={30} />
          </Form.Item>
          <Form.Item name="ativo" label="Ativo" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
        <GradeCertificados
          certificados={certificados.data ?? []}
          value={produtorVinculos}
          onChange={setProdutorVinculos}
        />
      </Modal>
    </div>
  );
}
