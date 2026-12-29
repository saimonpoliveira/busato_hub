import { colorSchemeDark, themeQuartz, type Theme } from 'ag-grid-community';
import { theme as antTheme, ConfigProvider } from 'antd';
import ptBR from 'antd/locale/pt_BR';
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import { syncWebDataRocksTheme } from '../components/dashboard/webDataRocksTheme';

export type ThemeMode = 'light' | 'dark';

const STORAGE_KEY = 'busato-hub-theme';

function readStoredMode(): ThemeMode {
  const stored = localStorage.getItem(STORAGE_KEY);
  if (stored === 'light' || stored === 'dark') {
    return stored;
  }
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function getInitialMode(): ThemeMode {
  return readStoredMode();
}

if (typeof document !== 'undefined') {
  const initial = readStoredMode();
  document.documentElement.setAttribute('data-theme', initial);
  syncWebDataRocksTheme(initial);
}

const agGridLightTheme = themeQuartz;
const agGridDarkTheme = themeQuartz.withPart(colorSchemeDark);

interface ThemeContextValue {
  mode: ThemeMode;
  isDark: boolean;
  agGridTheme: Theme;
  toggleMode: () => void;
  setMode: (mode: ThemeMode) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<ThemeMode>(getInitialMode);

  const setMode = useCallback((next: ThemeMode) => {
    setModeState(next);
  }, []);

  const toggleMode = useCallback(() => {
    setModeState((current) => (current === 'light' ? 'dark' : 'light'));
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', mode);
    localStorage.setItem(STORAGE_KEY, mode);
    syncWebDataRocksTheme(mode);
  }, [mode]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      mode,
      isDark: mode === 'dark',
      agGridTheme: mode === 'dark' ? agGridDarkTheme : agGridLightTheme,
      toggleMode,
      setMode,
    }),
    [mode, toggleMode, setMode],
  );

  const antdTheme = useMemo(
    () => ({
      algorithm: mode === 'dark' ? antTheme.darkAlgorithm : antTheme.defaultAlgorithm,
      token: {
        colorPrimary: '#1677ff',
      },
    }),
    [mode],
  );

  return (
    <ThemeContext.Provider value={value}>
      <ConfigProvider locale={ptBR} theme={antdTheme}>
        {children}
      </ConfigProvider>
    </ThemeContext.Provider>
  );
}

export function useTheme() {
  const context = useContext(ThemeContext);
  if (!context) {
    throw new Error('useTheme deve ser usado dentro de ThemeProvider');
  }
  return context;
}
