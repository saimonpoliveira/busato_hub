import { MoonOutlined, SunOutlined } from '@ant-design/icons';
import { Button, Tooltip } from 'antd';
import { useTheme } from '../../theme/ThemeProvider';

export function ThemeToggle() {
  const { isDark, toggleMode } = useTheme();

  return (
    <Tooltip title={isDark ? 'Modo claro' : 'Modo escuro'}>
      <Button
        type="text"
        aria-label={isDark ? 'Ativar modo claro' : 'Ativar modo escuro'}
        icon={isDark ? <SunOutlined /> : <MoonOutlined />}
        onClick={toggleMode}
      />
    </Tooltip>
  );
}
