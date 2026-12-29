import {
  CloseOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  SaveOutlined,
  SearchOutlined,
  StepBackwardOutlined,
  StepForwardOutlined,
  VerticalLeftOutlined,
  VerticalRightOutlined,
} from '@ant-design/icons';
import { Space, Tag } from 'antd';
import { useDbRecordNavigatorPreferences } from '../preferences/DbRecordNavigatorPreferencesProvider';
import { isDbNavigatorVerticalLayout, resolveDbNavigatorButtonSize } from '../preferences/dbRecordNavigatorPreferences';
import { NavigatorActionButton } from './NavigatorActionButton';
import type { DbNavigateDirection } from './types';
import { useDbRecordEditorOptional } from './dbRecordEditorRegistry';
import { useDbRecordLookupOptional } from './dbRecordLookupRegistry';
import { useMainRecordNavigation } from './useMainRecordNavigation';

const DIRECTION_LABELS: Record<DbNavigateDirection, string> = {
  first: 'Primeiro',
  prev: 'Anterior',
  next: 'Próximo',
  last: 'Último',
};

const DIRECTION_ICONS: Record<DbNavigateDirection, typeof StepBackwardOutlined> = {
  first: VerticalRightOutlined,
  prev: StepBackwardOutlined,
  next: StepForwardOutlined,
  last: VerticalLeftOutlined,
};

const DIRECTION_SHORTCUTS: Partial<Record<DbNavigateDirection, string>> = {
  prev: 'F7',
  next: 'F8',
};

const DIRECTIONS: DbNavigateDirection[] = ['first', 'prev', 'next', 'last'];

const PREVIEW_TOOLTIP_SUFFIX = ' (pré-visualização)';

function directionTooltip(
  direction: DbNavigateDirection,
  navigationTooltip: string | undefined,
  preview = false,
): string {
  if (navigationTooltip) {
    return navigationTooltip;
  }
  const shortcut = DIRECTION_SHORTCUTS[direction];
  const label = DIRECTION_LABELS[direction];
  const base = shortcut ? `${label} (${shortcut})` : label;
  return preview ? `${base}${PREVIEW_TOOLTIP_SUFFIX}` : base;
}

function appendPreviewTooltip(tooltip: string, preview: boolean): string {
  return preview ? `${tooltip}${PREVIEW_TOOLTIP_SUFFIX}` : tooltip;
}

interface DbRecordNavigatorButtonsProps {
  size: 'small' | 'middle';
  showLabels: boolean;
  iconPosition: ReturnType<typeof useDbRecordNavigatorPreferences>['iconPosition'];
  preview?: boolean;
  navigationTooltip?: string;
  navigationEnabled?: boolean;
  directionEnabled?: (direction: DbNavigateDirection) => boolean;
  loading?: boolean;
  editorBusy?: boolean;
  browsingBlocked?: boolean;
  onNavigate?: (direction: DbNavigateDirection) => void;
  lookupCanOpen?: boolean;
  onLookupOpen?: () => void;
  showCreate?: boolean;
  createDisabled?: boolean;
  createTooltip?: string;
  onCreate?: () => void;
  showEdit?: boolean;
  editDisabled?: boolean;
  editTooltip?: string;
  onEdit?: () => void;
  showEditActions?: boolean;
  onSave?: () => void;
  onCancel?: () => void;
  canDelete?: boolean;
  deleteTooltip?: string;
  onDelete?: () => void;
}

function DbRecordNavigatorButtons({
  size,
  showLabels,
  iconPosition,
  preview = false,
  navigationTooltip,
  navigationEnabled = true,
  directionEnabled = () => true,
  loading = false,
  editorBusy = false,
  browsingBlocked = false,
  onNavigate,
  lookupCanOpen = true,
  onLookupOpen,
  showCreate = true,
  createDisabled = false,
  createTooltip = 'Novo',
  onCreate,
  showEdit = true,
  editDisabled = false,
  editTooltip = 'Editar',
  onEdit,
  showEditActions = true,
  onSave,
  onCancel,
  canDelete = true,
  deleteTooltip = 'Excluir',
  onDelete,
}: DbRecordNavigatorButtonsProps) {
  const verticalLayout = isDbNavigatorVerticalLayout(showLabels, iconPosition);
  const compactClassName = [
    showLabels ? 'db-record-navigator__compact' : undefined,
    preview ? 'db-record-navigator__compact--preview' : undefined,
  ]
    .filter(Boolean)
    .join(' ') || undefined;

  const navigatorClassName = [
    'db-record-navigator',
    showLabels ? 'db-record-navigator--labeled' : undefined,
    verticalLayout ? 'db-record-navigator--vertical' : undefined,
    preview ? 'db-record-navigator--preview' : undefined,
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <Space size={8} className={navigatorClassName}>
      {preview && (
        <Tag color="processing" className="db-record-navigator__preview-tag">
          Modo
          <br />
          teste
        </Tag>
      )}
      <Space.Compact className={compactClassName}>
        {DIRECTIONS.map((direction) => {
          const Icon = DIRECTION_ICONS[direction];
          const enabled = preview || (navigationEnabled && directionEnabled(direction));
          return (
            <NavigatorActionButton
              key={direction}
              label={DIRECTION_LABELS[direction]}
              tooltip={directionTooltip(direction, navigationTooltip, preview)}
              icon={<Icon />}
              showLabels={showLabels}
              iconPosition={iconPosition}
              size={size}
              disabled={!enabled || loading || editorBusy}
              onClick={preview ? undefined : () => void onNavigate?.(direction)}
            />
          );
        })}
        <NavigatorActionButton
          label="Pesquisa"
          tooltip={appendPreviewTooltip(
            browsingBlocked ? 'Indisponível durante pesquisa ou edição' : 'Abrir pesquisa (F4)',
            preview,
          )}
          icon={<SearchOutlined />}
          showLabels={showLabels}
          iconPosition={iconPosition}
          size={size}
          disabled={preview ? false : !lookupCanOpen || loading || editorBusy || browsingBlocked}
          onMouseDown={preview ? undefined : (event) => event.preventDefault()}
          onClick={preview ? undefined : onLookupOpen}
        />
        {showCreate && (
          <NavigatorActionButton
            label="Novo"
            tooltip={appendPreviewTooltip(createTooltip, preview)}
            icon={<PlusOutlined />}
            showLabels={showLabels}
            iconPosition={iconPosition}
            size={size}
            disabled={preview ? false : createDisabled}
            onClick={preview ? undefined : onCreate}
          />
        )}
        {showEdit && (
          <NavigatorActionButton
            label="Editar"
            tooltip={appendPreviewTooltip(editTooltip, preview)}
            icon={<EditOutlined />}
            showLabels={showLabels}
            iconPosition={iconPosition}
            size={size}
            disabled={preview ? false : editDisabled}
            onClick={preview ? undefined : onEdit}
          />
        )}
        {showEditActions && (
          <>
            <NavigatorActionButton
              label="Salvar"
              tooltip={appendPreviewTooltip('Salvar', preview)}
              icon={<SaveOutlined />}
              showLabels={showLabels}
              iconPosition={iconPosition}
              size={size}
              type="primary"
              loading={preview ? false : editorBusy}
              onClick={preview ? undefined : () => void onSave?.()}
            />
            <NavigatorActionButton
              label="Cancelar"
              tooltip={appendPreviewTooltip('Cancelar', preview)}
              icon={<CloseOutlined />}
              showLabels={showLabels}
              iconPosition={iconPosition}
              size={size}
              disabled={preview ? false : editorBusy}
              onClick={preview ? undefined : onCancel}
            />
          </>
        )}
        <NavigatorActionButton
          label="Excluir"
          tooltip={appendPreviewTooltip(deleteTooltip, preview)}
          icon={<DeleteOutlined />}
          showLabels={showLabels}
          iconPosition={iconPosition}
          size={size}
          danger
          disabled={preview ? false : !canDelete || loading || editorBusy || browsingBlocked}
          onClick={preview ? undefined : onDelete}
        />
      </Space.Compact>
    </Space>
  );
}

interface DbRecordNavigatorProps {
  preview?: boolean;
}

export function DbRecordNavigator({ preview = false }: DbRecordNavigatorProps) {
  const { showLabels, iconPosition } = useDbRecordNavigatorPreferences();
  const buttonSize = resolveDbNavigatorButtonSize(showLabels);
  const {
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
  } = useMainRecordNavigation();
  const editor = useDbRecordEditorOptional();
  const lookup = useDbRecordLookupOptional();

  if (preview) {
    return (
      <DbRecordNavigatorButtons
        preview
        size={buttonSize}
        showLabels={showLabels}
        iconPosition={iconPosition}
        deleteTooltip="Excluir (requisição)"
      />
    );
  }

  if (!navigator) {
    return null;
  }

  const editorBusy = Boolean(editor?.saving);
  const showCreate = Boolean(editor?.onCreate);
  const showEdit = Boolean(editor?.onEdit);
  const showEditActions = Boolean(editor?.showNavigatorSaveCancel);
  const createDisabled = !editor?.canCreate || loading || editorBusy || browsingBlocked || Boolean(editor?.isEditing);
  const editDisabled = !editor?.canEdit || loading || editorBusy || browsingBlocked || Boolean(editor?.isEditing);
  const createTooltip = editor?.isEditing
    ? 'Indisponível durante edição'
    : editor?.canCreate
      ? 'Novo (F2)'
      : editor?.createMessage || 'Novo';
  const editTooltip = editor?.isEditing
    ? 'Indisponível durante edição'
    : editor?.canEdit
      ? 'Editar'
      : editor?.editMessage || 'Editar';
  const navigationTooltip = browsingBlocked
    ? 'Indisponível durante pesquisa ou edição'
    : navigationEnabled
      ? undefined
      : 'Navegação disponível em modo visualização';
  const deleteTooltip = canDelete
    ? `Excluir (${contextLabel}) (Ctrl+Delete)`
    : deleteMessage || 'Excluir';

  return (
    <DbRecordNavigatorButtons
      size={buttonSize}
      showLabels={showLabels}
      iconPosition={iconPosition}
      navigationTooltip={navigationTooltip}
      navigationEnabled={navigationEnabled}
      directionEnabled={directionEnabled}
      loading={loading}
      editorBusy={editorBusy}
      browsingBlocked={browsingBlocked}
      onNavigate={navigate}
      lookupCanOpen={lookup?.canOpen}
      onLookupOpen={lookup?.onOpen}
      showCreate={showCreate}
      createDisabled={createDisabled}
      createTooltip={createTooltip}
      onCreate={editor?.onCreate}
      showEdit={showEdit}
      editDisabled={editDisabled}
      editTooltip={editTooltip}
      onEdit={editor?.onEdit}
      showEditActions={showEditActions}
      onSave={editor?.onSave}
      onCancel={editor?.onCancel}
      canDelete={canDelete}
      deleteTooltip={deleteTooltip}
      onDelete={handleDelete}
    />
  );
}
