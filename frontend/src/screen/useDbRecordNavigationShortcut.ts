import { useEffect, useRef } from 'react';
import { useMainRecordNavigation } from './useMainRecordNavigation';
import type { DbNavigateDirection } from './types';

export function useDbRecordNavigationShortcut(enabled: boolean): void {
  const { navigationEnabled, directionEnabled, navigate, loading } = useMainRecordNavigation();
  const stateRef = useRef({ navigationEnabled, directionEnabled, navigate, loading });
  stateRef.current = { navigationEnabled, directionEnabled, navigate, loading };

  useEffect(() => {
    if (!enabled) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      const direction: DbNavigateDirection | null =
        event.key === 'F7' ? 'prev' : event.key === 'F8' ? 'next' : null;
      if (!direction) {
        return;
      }

      const current = stateRef.current;
      if (current.loading || !current.navigationEnabled || !current.directionEnabled(direction)) {
        return;
      }

      event.preventDefault();
      void current.navigate(direction);
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [enabled]);
}
