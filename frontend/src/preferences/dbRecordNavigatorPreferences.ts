export const PREF_DB_NAVIGATOR_SHOW_LABELS = 'db_record_navigator_show_labels';
export const PREF_DB_NAVIGATOR_ICON_POSITION = 'db_record_navigator_icon_position';

export type DbNavigatorIconPosition = 'start' | 'end' | 'top' | 'bottom';
export type DbNavigatorButtonSize = 'small' | 'middle';

export const DB_NAVIGATOR_ICON_POSITION_OPTIONS: Array<{
  value: DbNavigatorIconPosition;
  label: string;
}> = [
  { value: 'start', label: 'Ícone antes do rótulo' },
  { value: 'end', label: 'Ícone depois do rótulo' },
  { value: 'top', label: 'Ícone acima do rótulo' },
  { value: 'bottom', label: 'Ícone abaixo do rótulo' },
];

export const DEFAULT_DB_NAVIGATOR_SHOW_LABELS = true;
export const DEFAULT_DB_NAVIGATOR_ICON_POSITION: DbNavigatorIconPosition = 'top';

const STORAGE_SHOW_LABELS = 'busato-hub-db-navigator-show-labels';
const STORAGE_ICON_POSITION = 'busato-hub-db-navigator-icon-position';

export function parseDbNavigatorShowLabels(value: string | undefined): boolean {
  if (value === 'true') return true;
  if (value === 'false') return false;
  return DEFAULT_DB_NAVIGATOR_SHOW_LABELS;
}

export function parseDbNavigatorIconPosition(value: string | undefined): DbNavigatorIconPosition {
  if (value === 'start' || value === 'end' || value === 'top' || value === 'bottom') {
    return value;
  }
  return DEFAULT_DB_NAVIGATOR_ICON_POSITION;
}

export function readStoredDbNavigatorShowLabels(): boolean {
  return parseDbNavigatorShowLabels(localStorage.getItem(STORAGE_SHOW_LABELS) ?? undefined);
}

export function readStoredDbNavigatorIconPosition(): DbNavigatorIconPosition {
  return parseDbNavigatorIconPosition(localStorage.getItem(STORAGE_ICON_POSITION) ?? undefined);
}

export function persistDbNavigatorShowLabels(value: boolean): void {
  localStorage.setItem(STORAGE_SHOW_LABELS, String(value));
}

export function persistDbNavigatorIconPosition(value: DbNavigatorIconPosition): void {
  localStorage.setItem(STORAGE_ICON_POSITION, value);
}

export function formatDbNavigatorShowLabels(value: boolean): string {
  return value ? 'true' : 'false';
}

export function isDbNavigatorVerticalLayout(
  showLabels: boolean,
  iconPosition: DbNavigatorIconPosition,
): boolean {
  return showLabels && (iconPosition === 'top' || iconPosition === 'bottom');
}

export function resolveDbNavigatorButtonSize(showLabels: boolean): DbNavigatorButtonSize {
  return showLabels ? 'small' : 'middle';
}

export const DB_NAVIGATOR_LABELED_BUTTON_MIN_HEIGHT = {
  small: 42,
  middle: 46,
} as const;

export const APP_HEADER_BASE_HEIGHT = 64;
