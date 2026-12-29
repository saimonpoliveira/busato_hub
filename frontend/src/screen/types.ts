export type RecordMode = 'view' | 'create' | 'edit';

export type ActiveScope = 'main' | 'child';

export interface ParentLink {
  childField: string;
  mainField: string;
}

export interface DictionaryDefinition {
  table: string;
  endpoint: string;
  idFields: string[];
  queryKey: string[];
  parentLink?: ParentLink;
  childKey?: string;
}

export interface ScreenDefinition {
  main: DictionaryDefinition;
  children: DictionaryDefinition[];
  deleteOrder?: string[];
}

export interface ActiveContext {
  scope: ActiveScope;
  table: string;
  childKey?: string;
  recordKey: string | null;
  mode: RecordMode;
}

export type ScreenRuleResult = boolean | { allowed: false; message?: string };

/** @deprecated Use ScreenRuleResult */
export type DeleteRuleResult = ScreenRuleResult;

export interface ScreenRules {
  canDeleteMain?: (record: Record<string, unknown> | null, mode: RecordMode) => ScreenRuleResult;
  canDeleteChild?: (
    childKey: string,
    record: Record<string, unknown>,
    mainRecord: Record<string, unknown> | null,
  ) => ScreenRuleResult;
  canEditMain?: (record: Record<string, unknown> | null, mode: RecordMode) => ScreenRuleResult;
  canCreateChild?: (childKey: string, mainRecord: Record<string, unknown> | null) => ScreenRuleResult;
  canEditChild?: (
    childKey: string,
    record: Record<string, unknown>,
    mainRecord: Record<string, unknown> | null,
  ) => ScreenRuleResult;
}

export interface ParentFilter {
  field: string;
  value: string;
}

export type DbNavigatorOperation = 'delete' | 'edit' | 'create';

export type DbNavigateDirection = 'first' | 'prev' | 'next' | 'last';

/** Resultado da navegação entre registros do mestre. */
export type DbNavigateResult = 'moved' | 'unchanged' | 'unavailable';

export interface DbRecordEditorCommands {
  canCreate?: boolean;
  createMessage?: string;
  onCreate?: () => void;
  canEdit?: boolean;
  editMessage?: string;
  onEdit?: () => void;
  /** Edição ativa — oculta Novo/Editar e bloqueia navegação. */
  isEditing?: boolean;
  /** Exibe Salvar/Cancelar no DbRecordNavigator da aplicação (edição inline). */
  showNavigatorSaveCancel?: boolean;
  saving?: boolean;
  onSave?: () => void | Promise<void>;
  onCancel?: () => void;
}

export type DbNavigatorEvaluateTarget =
  | { scope: 'main'; mode?: RecordMode }
  | { scope: 'child'; childKey: string; record: Record<string, unknown> };

export type DbNavigatorDeleteTarget =
  | { scope: 'main'; mode?: RecordMode; onDeleted?: () => void }
  | { scope: 'child'; childKey: string; record: Record<string, unknown> };
