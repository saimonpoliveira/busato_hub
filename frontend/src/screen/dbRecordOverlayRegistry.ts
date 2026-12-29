import { useEffect, useState } from 'react';

let overlayCount = 0;
const listeners = new Set<() => void>();

function notifyDbRecordOverlayListeners(): void {
  for (const listener of listeners) {
    listener();
  }
}

export function isDbRecordOverlayActive(): boolean {
  return overlayCount > 0;
}

function subscribeDbRecordOverlay(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useDbRecordOverlayActive(): boolean {
  const [active, setActive] = useState(isDbRecordOverlayActive);

  useEffect(() => subscribeDbRecordOverlay(() => setActive(isDbRecordOverlayActive())), []);

  return active;
}

/** Suspende o DbRecordNavigator da tela enquanto lookup ou diálogo de edição estiver aberto. */
export function useRegisterDbRecordOverlay(active: boolean): void {
  useEffect(() => {
    if (!active) {
      return;
    }

    overlayCount += 1;
    notifyDbRecordOverlayListeners();

    return () => {
      overlayCount = Math.max(0, overlayCount - 1);
      notifyDbRecordOverlayListeners();
    };
  }, [active]);
}
