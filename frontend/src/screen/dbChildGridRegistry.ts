import { useEffect, useState } from 'react';

export interface ChildGridNavigator {
  focusRecord: (record: Record<string, unknown>) => void | Promise<void>;
}

const navigators = new Map<string, ChildGridNavigator>();
const listeners = new Set<() => void>();

export function setChildGridNavigator(childKey: string, navigator: ChildGridNavigator | null): void {
  if (navigator) {
    navigators.set(childKey, navigator);
  } else {
    navigators.delete(childKey);
  }
  for (const listener of listeners) {
    listener();
  }
}

export function focusChildGridRecord(childKey: string, record: Record<string, unknown>): void {
  const navigator = navigators.get(childKey);
  if (!navigator) {
    return;
  }
  void navigator.focusRecord(record);
}

function subscribeChildGridNavigator(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useRegisterChildGridNavigator(
  childKey: string | null,
  navigator: ChildGridNavigator | null,
): void {
  useEffect(() => {
    if (!childKey) {
      return;
    }
    return () => setChildGridNavigator(childKey, null);
  }, [childKey]);

  useEffect(() => {
    if (!childKey) {
      return;
    }
    if (navigator) {
      setChildGridNavigator(childKey, navigator);
    } else {
      setChildGridNavigator(childKey, null);
    }
  });
}

export function useChildGridNavigatorOptional(childKey: string | null): ChildGridNavigator | null {
  const [version, setVersion] = useState(0);

  useEffect(() => subscribeChildGridNavigator(() => setVersion((value) => value + 1)), []);

  void version;
  if (!childKey) {
    return null;
  }
  return navigators.get(childKey) ?? null;
}
