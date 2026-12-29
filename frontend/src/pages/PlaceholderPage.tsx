import { Typography } from 'antd';

const { Title, Paragraph } = Typography;

export function PlaceholderPage({ title }: { title: string }) {
  return (
    <div>
      <Title level={2}>{title}</Title>
      <Paragraph type="secondary">Esta seção será implementada em breve.</Paragraph>
    </div>
  );
}
