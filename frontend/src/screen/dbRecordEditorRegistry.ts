import { useEffect, useState } from 'react';
import type { DbNavigator } from './DbNavigatorContext';
import { useActiveDbNavigatorOptional } from './dbNavigatorRegistry';
import type { DbRecordEditorCommands } from './types';
const editors = new Map<string, DbRecordEditorCommands>();
const listeners = new Set<() => void>();

export function setDbRecordEditor(key: string, commands: DbRecordEditorCommands | null): void {
  if (commands) {
    editors.set(key, commands);
  } else {
    editors.delete(key);
  }
  for (const listener of listeners) {
    listener();
  }
}

export function resolveDbRecordEditor(navigator: DbNavigator | null): DbRecordEditorCommands | null {
  if (!navigator) {
    return null;
  }
  if (navigator.isMainActive) {
    return editors.get('main') ?? null;
  }
  if (navigator.isChildActive && navigator.activeChildKey) {
    return editors.get(navigator.activeChildKey) ?? null;
  }
  return null;
}

function subscribeDbRecordEditor(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useDbRecordEditorOptional(): DbRecordEditorCommands | null {
  const navigator = useActiveDbNavigatorOptional();  const [version, setVersion] = useState(0);

  useEffect(() => subscribeDbRecordEditor(() => setVersion((value) => value + 1)), []);

  void version;
  return resolveDbRecordEditor(navigator);
}

export function useRegisterDbRecordEditor(
  key: string | null,
  commands: DbRecordEditorCommands | null,
): void {
  useEffect(() => {
    if (!key) {
      return;
    }
    return () => setDbRecordEditor(key, null);
  }, [key]);

  useEffect(() => {
    if (!key) {
      return;
    }
    if (commands) {
      setDbRecordEditor(key, commands);
    } else {
      setDbRecordEditor(key, null);
    }
  });
}
