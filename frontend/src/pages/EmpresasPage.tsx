import { PlusOutlined } from '@ant-design/icons';
import { App, Button, Form, Input, Modal, Pagination, Radio, Select, Spin, Switch, Typography } from 'antd';
import type { ColDef } from 'ag-grid-community';
import { useMemo, useState } from 'react';
import { getApiErrorMessage } from '../api/errors';
import { useCrudList, useCrudMutations } from '../api/crud';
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
}

interface EmpresaForm {
  tipo: TipoEmpresa;
  nome: string;
  nome_fantasia?: string;
  cnpj?: string;
  uf: string;
  inscricao_estadual?: string;
  ativo: boolean;
}

function formatCNPJ(value: string): string {
  const digits = value.replace(/\D/g, '');
  if (digits.length !== 14) {
    return value;
  }
  return `${digits.slice(0, 2)}.${digits.slice(2, 5)}.${digits.slice(5, 8)}/${digits.slice(8, 12)}-${digits.slice(12)}`;
}

function tipoLabel(tipo: string): string {
  return tipo === 'condominio' ? 'Condomínio rural' : 'Empresa';
}

export function EmpresasPage() {
  const { message, modal } = App.useApp();
  const [form] = Form.useForm<EmpresaForm>();
  const [page, setPage] = useState(1);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Empresa | null>(null);
  const pageSize = 50;
  const tipo = Form.useWatch('tipo', form) ?? 'cnpj';
  const condominio = tipo === 'condominio';

  const { data, isLoading } = useCrudList<Empresa>(ENDPOINT, page, pageSize);
  const { create, update, remove } = useCrudMutations(ENDPOINT);

  const openCreate = () => {
    setEditing(null);
    form.setFieldsValue({
      tipo: 'cnpj',
      nome: '',
      nome_fantasia: '',
      cnpj: '',
      uf: undefined,
      inscricao_estadual: '',
      ativo: true,
    });
    setOpen(true);
  };

  const openEdit = (row: Empresa) => {
    setEditing(row);
    form.setFieldsValue({
      tipo: row.tipo,
      nome: row.nome,
      nome_fantasia: row.nome_fantasia,
      cnpj: row.cnpj ? formatCNPJ(row.cnpj) : '',
      uf: row.uf,
      inscricao_estadual: row.inscricao_estadual,
      ativo: row.ativo,
    });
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
    };
    try {
      if (editing) {
        await update.mutateAsync({ url: `/${ENDPOINT}/${editing.id}`, payload });
        message.success('Empresa atualizada');
      } else {
        await create.mutateAsync(payload);
        message.success('Empresa criada');
        setPage(1);
      }
      setOpen(false);
    } catch (error) {
      message.warning(getApiErrorMessage(error, 'Erro ao salvar empresa'));
    }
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
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>Nova empresa</Button>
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
        confirmLoading={create.isPending || update.isPending}
        destroyOnClose
        width={560}
      >
        <Form form={form} layout="vertical" requiredMark={false}>
          {editing ? (
            <>
              <Form.Item name="tipo" hidden>
                <Input />
              </Form.Item>
              <Paragraph type="secondary">
                {condominio
                  ? 'Condomínio rural, sem CNPJ. O tipo não muda depois do cadastro.'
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
          <Form.Item name="ativo" label="Ativo" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
