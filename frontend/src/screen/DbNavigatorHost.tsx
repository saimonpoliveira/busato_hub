import { useEffect, type ReactNode } from 'react';
import {
  DbNavigatorProvider,
  type DbNavigatorProviderProps,
  useDbNavigator,
} from './DbNavigatorContext';
import { useDbRecordLookupShortcut } from './dbRecordLookupRegistry';
import { useDbRecordCreateShortcut } from './useDbRecordCreateShortcut';
import { useDbRecordDeleteShortcut } from './useDbRecordDeleteShortcut';
import { useDbRecordNavigationShortcut } from './useDbRecordNavigationShortcut';
import { setActiveDbNavigator } from './dbNavigatorRegistry';

export type DbNavigatorHostProps = DbNavigatorProviderProps;

function DbNavigatorRegistrySync() {
  const navigator = useDbNavigator();

  useEffect(() => {
    setActiveDbNavigator(navigator);
    return () => setActiveDbNavigator(null);
  }, [navigator]);

  return null;
}

function DbNavigatorLookupShortcut() {
  useDbRecordLookupShortcut(true);
  return null;
}

function DbNavigatorNavigationShortcut() {
  useDbRecordNavigationShortcut(true);
  return null;
}

function DbNavigatorDeleteShortcut() {
  useDbRecordDeleteShortcut(true);
  return null;
}

function DbNavigatorCreateShortcut() {
  useDbRecordCreateShortcut(true);
  return null;
}

export function DbNavigatorHost({
  children,
  ...providerProps
}: DbNavigatorHostProps & { children: ReactNode }) {
  return (
    <DbNavigatorProvider {...providerProps}>
      <DbNavigatorRegistrySync />
      <DbNavigatorLookupShortcut />
      <DbNavigatorNavigationShortcut />
      <DbNavigatorCreateShortcut />
      <DbNavigatorDeleteShortcut />
      {children}
    </DbNavigatorProvider>
  );
}
