import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';
import { getPreferences, updatePreferences } from '../api/preferences';
import { useAuth } from '../auth/AuthContext';
import {
  DEFAULT_DB_NAVIGATOR_ICON_POSITION,
  DEFAULT_DB_NAVIGATOR_SHOW_LABELS,
  formatDbNavigatorShowLabels,
  parseDbNavigatorIconPosition,
  parseDbNavigatorShowLabels,
  persistDbNavigatorIconPosition,
  persistDbNavigatorShowLabels,
  PREF_DB_NAVIGATOR_ICON_POSITION,
  PREF_DB_NAVIGATOR_SHOW_LABELS,
  readStoredDbNavigatorIconPosition,
  readStoredDbNavigatorShowLabels,
  type DbNavigatorIconPosition,
} from './dbRecordNavigatorPreferences';

interface DbRecordNavigatorPreferencesValue {
  showLabels: boolean;
  iconPosition: DbNavigatorIconPosition;
  setShowLabels: (value: boolean) => void;
  setIconPosition: (value: DbNavigatorIconPosition) => void;
}

const DbRecordNavigatorPreferencesContext = createContext<DbRecordNavigatorPreferencesValue | null>(null);

export function DbRecordNavigatorPreferencesProvider({ children }: { children: ReactNode }) {
  const { isAuthenticated, isLoading: authLoading } = useAuth();
  const [showLabels, setShowLabelsState] = useState(readStoredDbNavigatorShowLabels);
  const [iconPosition, setIconPositionState] = useState(readStoredDbNavigatorIconPosition);
  const skipSaveRef = useRef(true);
  const readyRef = useRef(false);

  const setShowLabels = useCallback((value: boolean) => {
    setShowLabelsState(value);
    persistDbNavigatorShowLabels(value);
  }, []);

  const setIconPosition = useCallback((value: DbNavigatorIconPosition) => {
    setIconPositionState(value);
    persistDbNavigatorIconPosition(value);
  }, []);

  useEffect(() => {
    if (authLoading) {
      return;
    }

    if (!isAuthenticated) {
      skipSaveRef.current = true;
      readyRef.current = false;
      return;
    }

    let cancelled = false;
    skipSaveRef.current = true;

    getPreferences()
      .then((prefs) => {
        if (cancelled) {
          return;
        }
        const nextShowLabels = parseDbNavigatorShowLabels(prefs[PREF_DB_NAVIGATOR_SHOW_LABELS]);
        const nextIconPosition = parseDbNavigatorIconPosition(prefs[PREF_DB_NAVIGATOR_ICON_POSITION]);
        setShowLabelsState(nextShowLabels);
        setIconPositionState(nextIconPosition);
        persistDbNavigatorShowLabels(nextShowLabels);
        persistDbNavigatorIconPosition(nextIconPosition);
      })
      .catch(() => {})
      .finally(() => {
        if (!cancelled) {
          readyRef.current = true;
          skipSaveRef.current = false;
        }
      });

    return () => {
      cancelled = true;
    };
  }, [authLoading, isAuthenticated]);

  useEffect(() => {
    if (!isAuthenticated || !readyRef.current || skipSaveRef.current) {
      return;
    }

    updatePreferences({
      [PREF_DB_NAVIGATOR_SHOW_LABELS]: formatDbNavigatorShowLabels(showLabels),
      [PREF_DB_NAVIGATOR_ICON_POSITION]: iconPosition,
    }).catch(() => {});
  }, [iconPosition, isAuthenticated, showLabels]);

  const value = useMemo<DbRecordNavigatorPreferencesValue>(
    () => ({
      showLabels,
      iconPosition,
      setShowLabels,
      setIconPosition,
    }),
    [iconPosition, setIconPosition, setShowLabels, showLabels],
  );

  return (
    <DbRecordNavigatorPreferencesContext.Provider value={value}>
      {children}
    </DbRecordNavigatorPreferencesContext.Provider>
  );
}

export function useDbRecordNavigatorPreferences(): DbRecordNavigatorPreferencesValue {
  const context = useContext(DbRecordNavigatorPreferencesContext);
  if (!context) {
    return {
      showLabels: DEFAULT_DB_NAVIGATOR_SHOW_LABELS,
      iconPosition: DEFAULT_DB_NAVIGATOR_ICON_POSITION,
      setShowLabels: () => {},
      setIconPosition: () => {},
    };
  }
  return context;
}
