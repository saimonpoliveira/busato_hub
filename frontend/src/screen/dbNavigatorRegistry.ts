import { useEffect, useState } from 'react';
import type { DbNavigator } from './DbNavigatorContext';

let activeDbNavigator: DbNavigator | null = null;
const listeners = new Set<() => void>();

export function setActiveDbNavigator(navigator: DbNavigator | null): void {
  if (activeDbNavigator === navigator) {
    return;
  }
  activeDbNavigator = navigator;
  for (const listener of listeners) {
    listener();
  }
}

export function getActiveDbNavigator(): DbNavigator | null {
  return activeDbNavigator;
}

export function subscribeActiveDbNavigator(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useActiveDbNavigatorOptional(): DbNavigator | null {
  const [navigator, setNavigator] = useState(() => getActiveDbNavigator());

  useEffect(() => subscribeActiveDbNavigator(() => setNavigator(getActiveDbNavigator())), []);

  return navigator;
}
