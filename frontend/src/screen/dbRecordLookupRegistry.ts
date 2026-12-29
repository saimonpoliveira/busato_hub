import { useCallback, useEffect, useId, useState } from 'react';
export interface DbRecordLookupCommands {
  canOpen: boolean;
  onOpen: () => void;
}

interface ActiveDbRecordLookup extends DbRecordLookupCommands {
  ownerId: string;
}

let activeLookup: ActiveDbRecordLookup | null = null;
const listeners = new Set<() => void>();

function notifyDbRecordLookupListeners(): void {
  for (const listener of listeners) {
    listener();
  }
}

export function setActiveDbRecordLookup(lookup: ActiveDbRecordLookup | null): void {
  activeLookup = lookup;
  notifyDbRecordLookupListeners();
}

export function clearActiveDbRecordLookup(ownerId: string): void {
  if (activeLookup?.ownerId === ownerId) {
    activeLookup = null;
    notifyDbRecordLookupListeners();
  }
}

export function getActiveDbRecordLookup(): DbRecordLookupCommands | null {
  if (!activeLookup?.canOpen) {
    return null;
  }
  return {
    canOpen: activeLookup.canOpen,
    onOpen: activeLookup.onOpen,
  };
}

function subscribeDbRecordLookup(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useDbRecordLookupOptional(): DbRecordLookupCommands | null {
  const [version, setVersion] = useState(0);

  useEffect(() => subscribeDbRecordLookup(() => setVersion((value) => value + 1)), []);

  void version;
  return getActiveDbRecordLookup();
}

export function useLookupFieldRegistration(open: () => void, enabled: boolean) {
  const ownerId = useId();

  const activate = useCallback(() => {
    if (!enabled) {
      return;
    }
    setActiveDbRecordLookup({
      ownerId,
      canOpen: true,
      onOpen: open,
    });
  }, [enabled, open, ownerId]);

  const deactivate = useCallback(() => {
    clearActiveDbRecordLookup(ownerId);
  }, [ownerId]);

  useEffect(() => {
    if (!enabled) {
      clearActiveDbRecordLookup(ownerId);
    }
  }, [enabled, ownerId]);

  return { onFocus: activate, onBlur: deactivate };
}

export function useDbRecordLookupShortcut(enabled: boolean): void {
  useEffect(() => {
    if (!enabled) {
      return;
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'F4') {
        return;
      }

      const lookup = getActiveDbRecordLookup();
      if (!lookup?.canOpen) {
        return;
      }

      event.preventDefault();
      lookup.onOpen();
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [enabled]);
}
