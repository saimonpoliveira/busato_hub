import { api } from './client';

export interface LoginRequest {
  id: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user_id: string;
}

export interface AuthUser {
  user_id: string;
}

export async function login(payload: LoginRequest): Promise<LoginResponse> {
  const { data } = await api.post<LoginResponse>('/auth/login', payload);
  return data;
}

export async function getCurrentUser(): Promise<AuthUser> {
  const { data } = await api.get<AuthUser>('/auth/me');
  return data;
}
