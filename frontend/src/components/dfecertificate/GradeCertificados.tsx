import { Select, Table, Typography } from 'antd';

export const DOCUMENTOS_DFE = [
  { value: 'nfe', label: 'NF-e' },
  { value: 'nfse', label: 'NFS-e' },
  { value: 'cte', label: 'CT-e' },
  { value: 'mdfe', label: 'MDF-e' },
] as const;

export const AMBIENTES_DFE = [
  { value: 'homologacao', label: 'Homologação' },
  { value: 'producao', label: 'Produção' },
] as const;

export interface VinculoItem {
  certificado_id: number;
  tipo_dfe: string;
  ambiente: string;
  apelido?: string;
}

export type VinculoSelecao = Record<string, number | undefined>;

export function chaveVinculo(tipo: string, ambiente: string) {
  return `${tipo}|${ambiente}`;
}

export function selecaoParaVinculos(selecao: VinculoSelecao) {
  return Object.entries(selecao).flatMap(([key, certificadoId]) => {
    if (!certificadoId) {
      return [];
    }
    const [tipoDfe, ambiente] = key.split('|');
    return [{ certificado_id: certificadoId, tipo_dfe: tipoDfe, ambiente }];
  });
}

export function vinculosParaSelecao(items: VinculoItem[] | undefined): VinculoSelecao {
  const next: VinculoSelecao = {};
  for (const item of items ?? []) {
    next[chaveVinculo(item.tipo_dfe, item.ambiente)] = item.certificado_id;
  }
  return next;
}

interface GradeCertificadosProps {
  certificados: { id: number; apelido: string }[];
  value: VinculoSelecao;
  onChange: (value: VinculoSelecao) => void;
}

export function GradeCertificados({ certificados, value, onChange }: GradeCertificadosProps) {
  return (
    <div style={{ marginTop: 16 }}>
      <Typography.Title level={5} style={{ marginTop: 0 }}>Certificados por documento e ambiente</Typography.Title>
      {certificados.length === 0 && (
        <Typography.Paragraph type="secondary">Cadastre um certificado antes de associar.</Typography.Paragraph>
      )}
      <Table
        size="small"
        pagination={false}
        rowKey="value"
        dataSource={[...DOCUMENTOS_DFE]}
        columns={[
          { title: 'Documento', dataIndex: 'label', width: 110 },
          ...AMBIENTES_DFE.map((ambiente) => ({
            title: ambiente.label,
            key: ambiente.value,
            render: (_: unknown, documento: { value: string }) => (
              <Select
                allowClear
                placeholder="Nenhum"
                style={{ width: '100%' }}
                value={value[chaveVinculo(documento.value, ambiente.value)]}
                options={certificados.map((item) => ({ value: item.id, label: item.apelido }))}
                onChange={(certificadoId: number | null) => onChange({
                  ...value,
                  [chaveVinculo(documento.value, ambiente.value)]: certificadoId ?? undefined,
                })}
              />
            ),
          })),
        ]}
      />
      <Typography.Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 8 }}>
        Cada documento e ambiente pode ter um certificado diferente. Em branco, nenhum fica associado.
      </Typography.Paragraph>
    </div>
  );
}
