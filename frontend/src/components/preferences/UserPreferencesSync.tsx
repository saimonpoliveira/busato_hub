import { useEffect, useRef } from 'react';
import { getPreferences, PREF_THEME_MODE, updatePreferences } from '../../api/preferences';
import { useAuth } from '../../auth/AuthContext';
import { useTheme, type ThemeMode } from '../../theme/ThemeProvider';

function isThemeMode(value: string | undefined): value is ThemeMode {
  return value === 'light' || value === 'dark';
}

export function UserPreferencesSync() {
  const { isAuthenticated, isLoading: authLoading } = useAuth();
  const { mode, setMode } = useTheme();
  const skipSaveRef = useRef(true);
  const readyRef = useRef(false);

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
        const themeMode = prefs[PREF_THEME_MODE];
        if (isThemeMode(themeMode)) {
          setMode(themeMode);
        }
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
  }, [authLoading, isAuthenticated, setMode]);

  useEffect(() => {
    if (!isAuthenticated || !readyRef.current || skipSaveRef.current) {
      return;
    }

    updatePreferences({ [PREF_THEME_MODE]: mode }).catch(() => {});
  }, [isAuthenticated, mode]);

  return null;
}
