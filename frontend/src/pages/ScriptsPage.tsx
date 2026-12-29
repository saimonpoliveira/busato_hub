import { Typography } from 'antd';
import { CrudPage } from '../components/crud/CrudPage';
import { scriptsConfig } from '../components/scripts/scriptsConfig';

const { Title, Paragraph } = Typography;

export function ScriptsPage() {
  return (
    <div className="page-fill-height">
      <Title level={2} style={{ marginBottom: 4 }}>Scripts</Title>
      <Paragraph type="secondary">
        Cadastre os scripts utilizados pelo Hub. Cada script tem um código único, uma descrição, a
        linguagem (SQL ou Python) e o texto do comando.
      </Paragraph>

      <CrudPage config={scriptsConfig} compact fillHeight />
    </div>
  );
}
