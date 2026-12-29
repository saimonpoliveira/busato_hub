import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import { getApiErrorMessage } from '../api/errors';
import { api } from '../api/client';
import { GRID_CANNOT_DELETE_MESSAGE } from '../components/grid/gridDeleteKeyboard';
import { validateChildrenDeletable } from './cascadeDelete';
import { fetchChildRecordNeighbor, fetchMainRecordNeighbor, NAVIGABLE_CHILD_KEYS } from './dictionaryNavigation';
import { focusChildGridRecord } from './dbChildGridRegistry';
import { isDbRecordOverlayActive } from './dbRecordOverlayRegistry';
import { evaluateDeleteRule } from './deleteRules';
import { resolveParentFilter } from './parentLink';
import { buildItemUrl, buildRecordKey, getMainRecordKey } from './recordKey';
import {
  DEFAULT_CANNOT_CREATE_MESSAGE,
  DEFAULT_CANNOT_EDIT_MESSAGE,
  evaluateScreenRule,
  type ScreenRuleEvaluation,
} from './screenRules';
import type {
  ActiveContext,
  DbNavigatorDeleteTarget,
  DbNavigatorEvaluateTarget,
  DbNavigatorOperation,
  DbNavigateDirection,
  DbNavigateResult,
  DictionaryDefinition,
  ParentFilter,
  RecordMode,
  ScreenDefinition,
  ScreenRuleResult,
  ScreenRules,
} from './types';

function createMainContext(
  definition: ScreenDefinition,
  recordKey: string | null,
  mode: RecordMode,
): ActiveContext {
  return {
    scope: 'main',
    table: definition.main.table,
    recordKey,
    mode,
  };
}

function createChildContext(
  child: DictionaryDefinition,
  recordKey: string | null,
  mode: RecordMode = 'view',
): ActiveContext {
  return {
    scope: 'child',
    table: child.table,
    childKey: child.childKey,
    recordKey,
    mode,
  };
}

function defaultCanDeleteMain(record: Record<string, unknown> | null, mode: RecordMode): ScreenRuleResult {
  return Boolean(record) && mode !== 'create';
}

function defaultCanDeleteChild(): ScreenRuleResult {
  return true;
}

function defaultCanEditMain(record: Record<string, unknown> | null, _mode: RecordMode): ScreenRuleResult {
  return Boolean(record);
}

function defaultCanCreateChild(_childKey: string, mainRecord: Record<string, unknown> | null): ScreenRuleResult {
  return Boolean(mainRecord);
}

function defaultCanEditChild(): ScreenRuleResult {
  return true;
}

export interface DbNavigator {
  definition: ScreenDefinition;
  mainRecord: Record<string, unknown> | null;
  activeChildRecord: Record<string, unknown> | null;
  /** Contexto de navegação ativo (dicionário, registro e modo). */
  active: ActiveContext;
  /** Dicionário correspondente ao contexto ativo. */
  activeDictionary: DictionaryDefinition;
  isMainActive: boolean;
  isChildActive: boolean;
  activeChildKey: string | null;
  activateMain: (mode: RecordMode, record?: Record<string, unknown> | null) => void;
  activateChild: (childKey: string, record: Record<string, unknown> | null, mode?: RecordMode) => void;
  getChildDefinition: (childKey: string) => DictionaryDefinition | undefined;
  getParentFilter: (childKey: string) => ParentFilter | undefined;
  evaluate: (operation: DbNavigatorOperation, target?: DbNavigatorEvaluateTarget) => ScreenRuleEvaluation;
  navigate: (direction: DbNavigateDirection) => Promise<DbNavigateResult>;
  requestDelete: (target?: DbNavigatorDeleteTarget) => void;
  /** @deprecated Use `active`. */
  activeContext: ActiveContext;
  /** @deprecated Use `activateMain`. */
  setMainActive: (mode: RecordMode, record?: Record<string, unknown> | null) => void;
  /** @deprecated Use `activateChild`. */
  setChildActive: (childKey: string, record: Record<string, unknown> | null, mode?: RecordMode) => void;
  canDeleteMain: (mode: RecordMode) => boolean;
  canDeleteChild: (childKey: string, record: Record<string, unknown>) => boolean;
  canEditMain: (mode: RecordMode) => boolean;
  canCreateChild: (childKey: string) => boolean;
  canEditChild: (childKey: string, record: Record<string, unknown>) => boolean;
  evaluateMainDelete: (mode: RecordMode) => ScreenRuleEvaluation;
  evaluateChildDelete: (childKey: string, record: Record<string, unknown>) => ScreenRuleEvaluation;
  evaluateMainEdit: (mode: RecordMode) => ScreenRuleEvaluation;
  evaluateChildCreate: (childKey: string) => ScreenRuleEvaluation;
  evaluateChildEdit: (childKey: string, record: Record<string, unknown>) => ScreenRuleEvaluation;
  requestDeleteMain: (options?: { mode?: RecordMode; onDeleted?: () => void }) => void;
  requestDeleteChild: (childKey: string, record: Record<string, unknown>) => void;
}

const DbNavigatorContext = createContext<DbNavigator | null>(null);

export interface DbNavigatorProviderProps {
  definition: ScreenDefinition;
  rules?: ScreenRules;
  mainRecord: Record<string, unknown> | null;
  onMainRecordChange: (record: Record<string, unknown> | null) => void;
  children: ReactNode;
}

export function DbNavigatorProvider({
  definition,
  rules,
  mainRecord,
  onMainRecordChange,
  children,
}: DbNavigatorProviderProps) {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const [activeContext, setActiveContext] = useState<ActiveContext>(() =>
    createMainContext(definition, getMainRecordKey(mainRecord, definition.main.idFields), 'view'),
  );
  const [mainMode, setMainMode] = useState<RecordMode>('view');
  const [activeChildRecord, setActiveChildRecord] = useState<Record<string, unknown> | null>(null);

  const childByKey = useMemo(() => {
    const map = new Map<string, DictionaryDefinition>();
    for (const child of definition.children) {
      if (child.childKey) {
        map.set(child.childKey, child);
      }
    }
    return map;
  }, [definition.children]);

  useEffect(() => {
    if (activeContext.scope !== 'main') {
      return;
    }

    const recordKey = getMainRecordKey(mainRecord, definition.main.idFields);
    setActiveContext((current) => {
      if (current.recordKey === recordKey) {
        return current;
      }
      return { ...current, recordKey };
    });
  }, [activeContext.scope, definition.main.idFields, mainRecord]);

  const getChildDefinition = useCallback(
    (childKey: string) => childByKey.get(childKey),
    [childByKey],
  );

  const getParentFilter = useCallback(
    (childKey: string): ParentFilter | undefined => {
      const child = childByKey.get(childKey);
      if (!child?.parentLink) {
        return undefined;
      }

      if (mainMode === 'create') {
        return {
          field: child.parentLink.childField,
          value: '',
        };
      }

      return resolveParentFilter(child, mainRecord);
    },
    [childByKey, mainMode, mainRecord],
  );

  const evaluateMainDelete = useCallback(
    (mode: RecordMode) =>
      evaluateDeleteRule((rules?.canDeleteMain ?? defaultCanDeleteMain)(mainRecord, mode)),
    [mainRecord, rules],
  );

  const evaluateChildDelete = useCallback(
    (childKey: string, record: Record<string, unknown>) =>
      evaluateDeleteRule(
        (rules?.canDeleteChild ?? defaultCanDeleteChild)(childKey, record, mainRecord),
      ),
    [mainRecord, rules],
  );

  const evaluateMainEdit = useCallback(
    (mode: RecordMode) =>
      evaluateScreenRule(
        (rules?.canEditMain ?? defaultCanEditMain)(mainRecord, mode),
        DEFAULT_CANNOT_EDIT_MESSAGE,
      ),
    [mainRecord, rules],
  );

  const evaluateChildCreate = useCallback(
    (childKey: string) =>
      evaluateScreenRule(
        (rules?.canCreateChild ?? defaultCanCreateChild)(childKey, mainRecord),
        DEFAULT_CANNOT_CREATE_MESSAGE,
      ),
    [mainRecord, rules],
  );

  const evaluateChildEdit = useCallback(
    (childKey: string, record: Record<string, unknown>) =>
      evaluateScreenRule(
        (rules?.canEditChild ?? defaultCanEditChild)(childKey, record, mainRecord),
        DEFAULT_CANNOT_EDIT_MESSAGE,
      ),
    [mainRecord, rules],
  );

  const canDeleteMain = useCallback(
    (mode: RecordMode) => evaluateMainDelete(mode).allowed,
    [evaluateMainDelete],
  );

  const canDeleteChild = useCallback(
    (childKey: string, record: Record<string, unknown>) =>
      evaluateChildDelete(childKey, record).allowed,
    [evaluateChildDelete],
  );

  const canEditMain = useCallback(
    (mode: RecordMode) => evaluateMainEdit(mode).allowed,
    [evaluateMainEdit],
  );

  const canCreateChild = useCallback(
    (childKey: string) => evaluateChildCreate(childKey).allowed,
    [evaluateChildCreate],
  );

  const canEditChild = useCallback(
    (childKey: string, record: Record<string, unknown>) =>
      evaluateChildEdit(childKey, record).allowed,
    [evaluateChildEdit],
  );

  const activateMain = useCallback(
    (mode: RecordMode, record: Record<string, unknown> | null = mainRecord) => {
      setActiveChildRecord(null);
      setMainMode(mode);
      setActiveContext(createMainContext(definition, getMainRecordKey(record, definition.main.idFields), mode));
    },
    [definition, mainRecord],
  );

  const activateChild = useCallback(
    (childKey: string, record: Record<string, unknown> | null, mode: RecordMode = 'view') => {
      const child = childByKey.get(childKey);
      if (!child) {
        return;
      }

      setActiveChildRecord(record);
      const recordKey = record ? getMainRecordKey(record, child.idFields) : null;
      setActiveContext(createChildContext(child, recordKey, mode));
    },
    [childByKey],
  );

  const navigate = useCallback(
    async (direction: DbNavigateDirection): Promise<DbNavigateResult> => {
      if (mainMode !== 'view' || activeContext.mode !== 'view' || isDbRecordOverlayActive()) {
        return 'unchanged';
      }

      if (
        activeContext.scope === 'child' &&
        activeContext.childKey &&
        NAVIGABLE_CHILD_KEYS.has(activeContext.childKey)
      ) {
        const childKey = activeContext.childKey;
        const child = childByKey.get(childKey);
        if (!child) {
          return 'unavailable';
        }

        const parentFilter = getParentFilter(childKey);
        if (!parentFilter?.value) {
          return 'unavailable';
        }

        const neighbor = await fetchChildRecordNeighbor(
          child,
          direction,
          activeChildRecord,
          parentFilter,
        );
        if (!neighbor) {
          return 'unavailable';
        }

        const currentKey = activeChildRecord
          ? buildRecordKey(activeChildRecord, child.idFields)
          : null;
        const neighborKey = buildRecordKey(neighbor, child.idFields);
        if (currentKey && currentKey === neighborKey) {
          if (direction === 'first' || direction === 'last') {
            return 'unchanged';
          }
          return 'unavailable';
        }

        activateChild(childKey, neighbor, 'view');
        focusChildGridRecord(childKey, neighbor);
        return 'moved';
      }

      const neighbor = await fetchMainRecordNeighbor(definition.main, direction, mainRecord);
      if (!neighbor) {
        return 'unavailable';
      }

      const currentKey = getMainRecordKey(mainRecord, definition.main.idFields);
      const neighborKey = getMainRecordKey(neighbor, definition.main.idFields);
      if (currentKey && neighborKey && currentKey === neighborKey) {
        if (direction === 'first' || direction === 'last') {
          return 'unchanged';
        }
        return 'unavailable';
      }

      activateMain('view', neighbor);
      onMainRecordChange(neighbor);
      return 'moved';
    },
    [
      activateChild,
      activateMain,
      activeChildRecord,
      activeContext.childKey,
      activeContext.mode,
      activeContext.scope,
      childByKey,
      definition.main,
      getParentFilter,
      mainMode,
      mainRecord,
      onMainRecordChange,
    ],
  );

  const evaluate = useCallback(
    (operation: DbNavigatorOperation, target?: DbNavigatorEvaluateTarget): ScreenRuleEvaluation => {
      if (operation === 'create') {
        if (target?.scope === 'child') {
          return evaluateChildCreate(target.childKey);
        }
        const childKey = activeContext.childKey;
        if (!childKey) {
          return { allowed: false, message: DEFAULT_CANNOT_CREATE_MESSAGE };
        }
        return evaluateChildCreate(childKey);
      }

      if (operation === 'delete') {
        if (target?.scope === 'child') {
          return evaluateChildDelete(target.childKey, target.record);
        }
        const mode = target?.scope === 'main' ? (target.mode ?? mainMode) : activeContext.mode;
        return evaluateMainDelete(mode);
      }

      if (target?.scope === 'child') {
        return evaluateChildEdit(target.childKey, target.record);
      }
      const mode = target?.scope === 'main' ? (target.mode ?? mainMode) : activeContext.mode;
      return evaluateMainEdit(mode);
    },
    [activeContext.childKey, activeContext.mode, evaluateChildCreate, evaluateChildDelete, evaluateChildEdit, evaluateMainDelete, evaluateMainEdit, mainMode],
  );

  const invalidateDictionary = useCallback(
    async (dictionary: DictionaryDefinition) => {
      await queryClient.invalidateQueries({ queryKey: dictionary.queryKey });
    },
    [queryClient],
  );

  const invalidateAllDictionaries = useCallback(async () => {
    await invalidateDictionary(definition.main);
    for (const child of definition.children) {
      await invalidateDictionary(child);
    }
  }, [definition.children, definition.main, invalidateDictionary]);

  const requestDeleteMain = useCallback(
    (options?: { mode?: RecordMode; onDeleted?: () => void }) => {
      const mode = options?.mode ?? mainMode;
      const mainDeleteCheck = evaluateMainDelete(mode);
      if (!mainDeleteCheck.allowed) {
        message.warning(mainDeleteCheck.message);
        return;
      }

      if (!mainRecord) {
        message.warning(GRID_CANNOT_DELETE_MESSAGE);
        return;
      }

      void (async () => {
        const childrenBlockMessage = await validateChildrenDeletable(definition, mainRecord, rules);
        if (childrenBlockMessage) {
          message.warning(childrenBlockMessage);
          return;
        }

        modal.confirm({
          title: 'Confirmar exclusão',
          content: 'Deseja excluir este registro e seus detalhes?',
          okText: 'Excluir',
          okType: 'danger',
          cancelText: 'Cancelar',
          onOk: async () => {
            try {
              const mainUrl = buildItemUrl(definition.main.endpoint, mainRecord, definition.main.idFields);
              await api.delete(`${mainUrl}/cascade`);
              await invalidateAllDictionaries();
              message.success('Registro excluído');
              activateMain('view', null);
              onMainRecordChange(null);
              options?.onDeleted?.();
            } catch (error: unknown) {
              const status = (error as { response?: { status?: number } })?.response?.status;
              if (status === 409) {
                message.warning(getApiErrorMessage(error, GRID_CANNOT_DELETE_MESSAGE));
                return;
              }
              message.error('Erro ao excluir registro');
            }
          },
        });
      })();
    },
    [
      activateMain,
      activeContext.mode,
      definition,
      evaluateMainDelete,
      invalidateAllDictionaries,
      mainMode,
      mainRecord,
      message,
      modal,
      onMainRecordChange,
      rules,
    ],
  );

  const requestDeleteChild = useCallback(
    (childKey: string, record: Record<string, unknown>) => {
      const child = childByKey.get(childKey);
      if (!child) {
        return;
      }

      if (!canDeleteChild(childKey, record)) {
        message.warning(evaluateChildDelete(childKey, record).message);
        return;
      }

      modal.confirm({
        title: 'Confirmar exclusão',
        content: 'Deseja excluir este registro?',
        okText: 'Excluir',
        okType: 'danger',
        cancelText: 'Cancelar',
        onOk: async () => {
          try {
            await api.delete(buildItemUrl(child.endpoint, record, child.idFields));
            await invalidateDictionary(child);
            message.success('Registro excluído');
          } catch (error: unknown) {
            const status = (error as { response?: { status?: number } })?.response?.status;
            if (status === 409) {
              message.warning(getApiErrorMessage(error, GRID_CANNOT_DELETE_MESSAGE));
              return;
            }
            message.error('Erro ao excluir registro');
          }
        },
      });
    },
    [canDeleteChild, childByKey, evaluateChildDelete, invalidateDictionary, message, modal],
  );

  const requestDelete = useCallback(
    (target?: DbNavigatorDeleteTarget) => {
      if (target?.scope === 'child') {
        requestDeleteChild(target.childKey, target.record);
        return;
      }

      requestDeleteMain({
        mode: target?.scope === 'main' ? target.mode : undefined,
        onDeleted: target?.scope === 'main' ? target.onDeleted : undefined,
      });
    },
    [requestDeleteChild, requestDeleteMain],
  );

  const activeDictionary = useMemo(() => {
    if (activeContext.scope === 'main') {
      return definition.main;
    }
    if (activeContext.childKey) {
      return childByKey.get(activeContext.childKey) ?? definition.main;
    }
    return definition.main;
  }, [activeContext.childKey, activeContext.scope, childByKey, definition.main]);

  const value = useMemo<DbNavigator>(
    () => ({
      definition,
      mainRecord,
      activeChildRecord,
      active: activeContext,
      activeContext,
      activeDictionary,
      isMainActive: activeContext.scope === 'main',
      isChildActive: activeContext.scope === 'child',
      activeChildKey: activeContext.childKey ?? null,
      activateMain,
      activateChild,
      setMainActive: activateMain,
      setChildActive: activateChild,
      getChildDefinition,
      getParentFilter,
      evaluate,
      navigate,
      requestDelete,
      canDeleteMain,
      canDeleteChild,
      canEditMain,
      canCreateChild,
      canEditChild,
      evaluateMainDelete,
      evaluateChildDelete,
      evaluateMainEdit,
      evaluateChildCreate,
      evaluateChildEdit,
      requestDeleteMain,
      requestDeleteChild,
    }),
    [
      activateChild,
      activateMain,
      activeChildRecord,
      activeContext,
      activeDictionary,
      canCreateChild,
      canDeleteChild,
      canDeleteMain,
      canEditChild,
      canEditMain,
      definition,
      evaluate,
      evaluateChildCreate,
      evaluateChildDelete,
      evaluateChildEdit,
      evaluateMainDelete,
      evaluateMainEdit,
      getChildDefinition,
      getParentFilter,
      mainRecord,
      navigate,
      requestDelete,
      requestDeleteChild,
      requestDeleteMain,
    ],
  );

  return <DbNavigatorContext.Provider value={value}>{children}</DbNavigatorContext.Provider>;
}

export function useDbNavigator(): DbNavigator {
  const context = useContext(DbNavigatorContext);
  if (!context) {
    throw new Error('useDbNavigator deve ser usado dentro de DbNavigatorProvider ou DbNavigatorHost');
  }
  return context;
}

export function useDbNavigatorOptional(): DbNavigator | null {
  return useContext(DbNavigatorContext);
}

/** @deprecated Use `DbNavigator`. */
export type ScreenRuntimeValue = DbNavigator;

/** @deprecated Use `DbNavigatorProviderProps`. */
export type ScreenRuntimeProviderProps = DbNavigatorProviderProps;

/** @deprecated Use `DbNavigatorProvider`. */
export const ScreenRuntimeProvider = DbNavigatorProvider;

/** @deprecated Use `useDbNavigator`. */
export const useScreenRuntime = useDbNavigator;

/** @deprecated Use `useDbNavigatorOptional`. */
export const useScreenRuntimeOptional = useDbNavigatorOptional;
