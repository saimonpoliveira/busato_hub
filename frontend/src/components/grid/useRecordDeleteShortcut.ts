import { useEffect, type RefObject } from 'react';
import { handleRecordDeleteShortcut, isBlockingModalOpen, isGridDeleteShortcut } from './gridDeleteKeyboard';

export interface UseRecordDeleteShortcutOptions {
  enabled?: boolean;
  containerRef: RefObject<HTMLElement | null>;
  canDelete?: () => boolean;
  onDelete: () => void;
  onCannotDelete?: () => void;
}

export function useRecordDeleteShortcut({
  enabled = true,
  containerRef,
  canDelete,
  onDelete,
  onCannotDelete,
}: UseRecordDeleteShortcutOptions) {
  useEffect(() => {
    if (!enabled) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (!isGridDeleteShortcut(event) || isBlockingModalOpen()) {
        return;
      }

      const container = containerRef.current;
      if (!container?.contains(document.activeElement)) {
        return;
      }

      handleRecordDeleteShortcut(event, {
        canDelete,
        onDelete,
        onCannotDelete,
      });
    };

    document.addEventListener('keydown', handleKeyDown);
    return () => document.removeEventListener('keydown', handleKeyDown);
  }, [canDelete, containerRef, enabled, onCannotDelete, onDelete]);
}
