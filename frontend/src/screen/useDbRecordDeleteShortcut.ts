import { useEffect, useRef } from 'react';
import { isGridDeleteShortcut, isBlockingModalOpen } from '../components/grid/gridDeleteKeyboard';
import { useMainRecordNavigation } from './useMainRecordNavigation';

export function useDbRecordDeleteShortcut(enabled: boolean): void {
  const { handleDelete, browsingBlocked, loading, navigator } = useMainRecordNavigation();
  const stateRef = useRef({ handleDelete, browsingBlocked, loading, navigator });
  stateRef.current = { handleDelete, browsingBlocked, loading, navigator };

  useEffect(() => {
    if (!enabled) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (!isGridDeleteShortcut(event) || isBlockingModalOpen()) {
        return;
      }

      const current = stateRef.current;
      if (!current.navigator || current.loading || current.browsingBlocked) {
        return;
      }

      event.preventDefault();
      current.handleDelete();
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [enabled]);
}
