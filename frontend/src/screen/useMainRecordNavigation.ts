import { App } from 'antd';
import { useCallback, useMemo, useRef, useState } from 'react';
import { useDbRecordEditorOptional } from './dbRecordEditorRegistry';
import { useActiveDbNavigatorOptional } from './dbNavigatorRegistry';
import { useDbRecordOverlayActive } from './dbRecordOverlayRegistry';
import { NAVIGABLE_CHILD_KEYS } from './dictionaryNavigation';
import type { DbNavigateDirection } from './types';

const NAVIGATE_UNAVAILABLE_MESSAGE_KEY = 'db-record-navigate-unavailable';

export function useMainRecordNavigation() {
  const { message } = App.useApp();
  const navigator = useActiveDbNavigatorOptional();
  const editor = useDbRecordEditorOptional();
  const overlayActive = useDbRecordOverlayActive();
  const [loading, setLoading] = useState(false);
  const navigatingRef = useRef(false);

  const browsingBlocked = overlayActive || Boolean(editor?.isEditing);

  const usesChildNavigation = Boolean(
    navigator?.isChildActive &&
      navigator.activeChildKey &&
      NAVIGABLE_CHILD_KEYS.has(navigator.activeChildKey),
  );
  const usesMainNavigation = Boolean(navigator?.isMainActive);

  const navigationEnabled = Boolean(
    navigator &&
      navigator.active.mode === 'view' &&
      !browsingBlocked &&
      (usesMainNavigation || usesChildNavigation),
  );

  const directionEnabled = useCallback(
    (_direction: DbNavigateDirection) => {
      if (!navigationEnabled || !navigator) {
        return false;
      }

      if (usesChildNavigation) {
        if (!navigator.mainRecord) {
          return false;
        }
        return true;
      }

      return true;
    },
    [navigationEnabled, navigator, usesChildNavigation],
  );

  const navigate = useCallback(
    async (direction: DbNavigateDirection) => {
      if (!navigator || !navigationEnabled || navigatingRef.current) {
        return false;
      }

      navigatingRef.current = true;
      setLoading(true);
      try {
        const result = await navigator.navigate(direction);
        if (result === 'unavailable') {
          message.info({
            key: NAVIGATE_UNAVAILABLE_MESSAGE_KEY,
            content: 'Não há mais registros nessa direção.',
          });
        }
        return result === 'moved';
      } catch {
        message.error('Erro ao navegar entre registros.');
        return false;
      } finally {
        navigatingRef.current = false;
        setLoading(false);
      }
    },
    [message, navigationEnabled, navigator],
  );

  const canDelete = useMemo(() => {
    if (browsingBlocked || !navigator) {
      return false;
    }
    if (navigator.isMainActive) {
      return navigator.canDeleteMain(navigator.active.mode);
    }
    if (navigator.isChildActive && navigator.activeChildKey && navigator.activeChildRecord) {
      return navigator.canDeleteChild(navigator.activeChildKey, navigator.activeChildRecord);
    }
    return false;
  }, [browsingBlocked, navigator]);

  const deleteMessage = useMemo(() => {
    if (!navigator) {
      return '';
    }
    if (navigator.isMainActive) {
      return navigator.evaluateMainDelete(navigator.active.mode).message;
    }
    if (navigator.isChildActive && navigator.activeChildKey && navigator.activeChildRecord) {
      return navigator.evaluateChildDelete(navigator.activeChildKey, navigator.activeChildRecord).message;
    }
    return '';
  }, [navigator]);

  const handleDelete = useCallback(() => {
    if (!navigator) {
      return;
    }

    if (navigator.isChildActive && navigator.activeChildKey && navigator.activeChildRecord) {
      navigator.requestDelete({
        scope: 'child',
        childKey: navigator.activeChildKey,
        record: navigator.activeChildRecord,
      });
      return;
    }

    navigator.requestDelete({ scope: 'main' });
  }, [navigator]);

  const contextLabel = useMemo(() => {
    if (!navigator) {
      return '';
    }
    if (navigator.isChildActive && navigator.activeChildKey) {
      return navigator.activeDictionary.table;
    }
    return navigator.definition.main.table;
  }, [navigator]);

  return {
    navigator,
    navigationEnabled,
    browsingBlocked,
    loading,
    directionEnabled,
    navigate,
    canDelete,
    deleteMessage,
    handleDelete,
    contextLabel,
  };
}
