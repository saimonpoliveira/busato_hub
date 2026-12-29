import { api } from './client';

export type UserPreferences = Record<string, string>;

export const PREF_THEME_MODE = 'theme_mode';
export const PREF_SIDEBAR_COLLAPSED = 'sidebar_collapsed';

export async function getPreferences(): Promise<UserPreferences> {
  const { data } = await api.get<UserPreferences>('/preferences');
  return data;
}

export async function updatePreferences(prefs: UserPreferences): Promise<UserPreferences> {
  const { data } = await api.put<UserPreferences>('/preferences', prefs);
  return data;
}
