const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? '/api/v1';

export interface RegisterData {
  name: string;
  email: string;
  password: string;
  company_name: string;
  company_cnpj?: string;
  whatsapp_phone: string;
  terms_accepted: boolean;
}

export interface LoginData {
  email: string;
  password: string;
}

export interface UserPayload {
  id: string;
  name: string;
  email?: string;
  whatsapp_phone: string;
  role: string;
  status: string;
}

export interface CompanyPayload {
  id: string;
  name: string;
  cnpj?: string;
  currency: string;
}

export interface AuthResponse {
  token: string;
  user: UserPayload;
  company?: CompanyPayload;
}

export interface ApiError {
  error: string;
  fields?: Record<string, string>;
}

async function handleResponse<T>(res: Response): Promise<T> {
  const data = await res.json();
  if (!res.ok) {
    throw data as ApiError;
  }
  return data as T;
}

export async function register(data: RegisterData): Promise<AuthResponse> {
  const res = await fetch(`${API_BASE}/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  return handleResponse<AuthResponse>(res);
}

export async function login(data: LoginData): Promise<AuthResponse> {
  const res = await fetch(`${API_BASE}/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  return handleResponse<AuthResponse>(res);
}

export async function logout(): Promise<void> {
  await fetch(`${API_BASE}/auth/logout`, { method: 'POST' });
}
