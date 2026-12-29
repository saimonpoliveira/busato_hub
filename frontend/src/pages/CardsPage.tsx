import { Typography } from 'antd';
import { useCallback } from 'react';
import { CardChartFormSection } from '../components/card/CardChartFormSection';
import {
  CARD_CHART_FORM_FIELDS,
  CARD_WATCH_FIELDS,
  cardConfig,
  isCardFieldDisabled,
} from '../components/card/cardConfig';
import { CrudPage } from '../components/crud/CrudPage';
import type { CrudFieldDef } from '../types/requisicao';

const { Title, Paragraph } = Typography;

export function CardsPage() {
  const isFieldDisabled = useCallback(
    (field: CrudFieldDef, row: Record<string, unknown> | null, watched: Record<string, unknown>) =>
      isCardFieldDisabled(field, row, watched),
    [],
  );

  return (
    <div className="page-fill-height">
      <Title level={2} style={{ marginBottom: 4 }}>Cards</Title>
      <Paragraph type="secondary">
        Cadastre as visualizações reutilizáveis do Hub. Gráficos pedem colunas e agregação; Pivot
        usa a visão e deixa o usuário montar a tabela dinâmica no painel.
      </Paragraph>

      <CrudPage
        config={cardConfig}
        compact
        fillHeight
        watchFields={CARD_WATCH_FIELDS}
        isFieldDisabled={isFieldDisabled}
        clearDisabledFields
        omitFromForm={CARD_CHART_FORM_FIELDS}
        formExtra={<CardChartFormSection />}
      />
    </div>
  );
}
