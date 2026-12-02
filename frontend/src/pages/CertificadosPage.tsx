import { Typography } from 'antd';
import { certificadosConfig } from '../components/dfecertificate/certificadosConfig';
import { CrudPage } from '../components/crud/CrudPage';

const { Title, Paragraph } = Typography;

export function CertificadosPage() {
  return (
    <div className="page-fill-height">
      <Title level={2} style={{ marginBottom: 4 }}>Certificado</Title>
      <Paragraph type="secondary">
        Cadastre os certificados digitais usados pelo Monitor DF-e. Informe o apelido, o arquivo e a senha.
      </Paragraph>

      <CrudPage config={certificadosConfig} compact fillHeight />
    </div>
  );
}
