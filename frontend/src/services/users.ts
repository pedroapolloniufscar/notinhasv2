const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? '/api/v1';

export interface User {
  id: string;
  name: string;
  email?: string;
  whatsapp_phone: string;
  role: string;
  status: string;
}

export interface InviteUserData {
  name: string;
  whatsapp_phone: string;
}

export interface InviteUserResponse {
  user: User;
  whatsapp_sent: boolean;
  whatsapp_warning?: string;
}

export interface ApiError {
  error: string;
  fields?: Record<string, string>;
}

function authHeaders(): Record<string, string> {
  const token = typeof window !== 'undefined' ? sessionStorage.getItem('token') : null;
  return {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };
}

async function handleResponse<T>(res: Response): Promise<T> {
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw data as ApiError;
  return data as T;
}

export async function listUsers(statusFilter?: string): Promise<User[]> {
  const url = new URL(`${API_BASE}/users`, window.location.origin);
  if (statusFilter) url.searchParams.set('status', statusFilter);
  const res = await fetch(url.toString(), { headers: authHeaders() });
  const data = await handleResponse<{ users: User[] }>(res);
  return data.users;
}

export async function inviteUser(data: InviteUserData): Promise<InviteUserResponse> {
  const res = await fetch(`${API_BASE}/users`, {
    method: 'POST',
    headers: authHeaders(),
    body: JSON.stringify(data),
  });
  return handleResponse<InviteUserResponse>(res);
}

export async function updateUserStatus(id: string, status: 'active' | 'inactive'): Promise<User> {
  const res = await fetch(`${API_BASE}/users/${id}`, {
    method: 'PATCH',
    headers: authHeaders(),
    body: JSON.stringify({ status }),
  });
  return handleResponse<User>(res);
}

export async function removeUser(id: string): Promise<void> {
  const res = await fetch(`${API_BASE}/users/${id}`, {
    method: 'DELETE',
    headers: authHeaders(),
  });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    throw data as ApiError;
  }
}
