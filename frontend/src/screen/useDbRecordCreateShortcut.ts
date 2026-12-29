import { useEffect, useRef } from 'react';
import { isBlockingModalOpen } from '../components/grid/gridDeleteKeyboard';
import { useDbRecordEditorOptional } from './dbRecordEditorRegistry';
import { useDbRecordOverlayActive } from './dbRecordOverlayRegistry';
import { useMainRecordNavigation } from './useMainRecordNavigation';

export function useDbRecordCreateShortcut(enabled: boolean): void {
  const editor = useDbRecordEditorOptional();
  const overlayActive = useDbRecordOverlayActive();
  const { loading, navigator } = useMainRecordNavigation();
  const stateRef = useRef({ editor, overlayActive, loading, navigator });
  stateRef.current = { editor, overlayActive, loading, navigator };

  useEffect(() => {
    if (!enabled) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'F2' || isBlockingModalOpen()) {
        return;
      }

      const current = stateRef.current;
      if (
        !current.navigator ||
        current.loading ||
        current.overlayActive ||
        current.editor?.isEditing ||
        current.editor?.saving
      ) {
        return;
      }

      if (!current.editor?.onCreate || !current.editor.canCreate) {
        return;
      }

      event.preventDefault();
      current.editor.onCreate();
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [enabled]);
}
