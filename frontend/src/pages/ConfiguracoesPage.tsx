import { Card, Radio, Space, Switch, Typography } from 'antd';
import { DB_NAVIGATOR_ICON_POSITION_OPTIONS } from '../preferences/dbRecordNavigatorPreferences';
import { useDbRecordNavigatorPreferences } from '../preferences/DbRecordNavigatorPreferencesProvider';

const { Title, Paragraph, Text } = Typography;

export function ConfiguracoesPage() {
  const { showLabels, iconPosition, setShowLabels, setIconPosition } = useDbRecordNavigatorPreferences();

  return (
    <div>
      <Title level={2}>Configurações</Title>
      <Paragraph type="secondary">
        Personalize a interface do sistema. As alterações são salvas automaticamente na sua conta.
      </Paragraph>

      <Card title="Navegador de registros" style={{ maxWidth: 640 }}>
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <div>
            <Text strong>Exibir rótulos nos botões</Text>
            <Paragraph type="secondary" style={{ marginBottom: 8 }}>
              Quando ativado, os botões do navegador mostram o texto da ação além do ícone.
            </Paragraph>
            <Switch
              checked={showLabels}
              onChange={setShowLabels}
              checkedChildren="Sim"
              unCheckedChildren="Não"
            />
          </div>

          <div>
            <Text strong>Posição do ícone em relação ao rótulo</Text>
            <Paragraph type="secondary" style={{ marginBottom: 8 }}>
              Define como o ícone e o texto são dispostos quando os rótulos estão visíveis.
              A pré-visualização do navegador aparece na barra superior enquanto você ajusta estas opções.
            </Paragraph>
            <Radio.Group
              value={iconPosition}
              onChange={(event) => setIconPosition(event.target.value)}
              disabled={!showLabels}
              optionType="button"
              buttonStyle="solid"
              options={DB_NAVIGATOR_ICON_POSITION_OPTIONS}
            />
          </div>
        </Space>
      </Card>
    </div>
  );
}
