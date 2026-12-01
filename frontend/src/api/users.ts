import { ApiError, baseUrl, request, UNREACHABLE_MESSAGE } from './client';

export type Status = 'ACTIVE' | 'INACTIVE';

export interface User {
  id: string;
  firstName: string;
  lastName: string;
  email: string;
  phone: string;
  department: string;
  designation: string;
  status: Status;
  createdAt: string;
  updatedAt: string;
}

export type UserInput = Omit<User, 'id' | 'status' | 'createdAt' | 'updatedAt'>;

export interface ListParams {
  search?: string;
  status?: Status | '';
  page?: number;
  pageSize?: number;
}

export interface ListResult {
  items: User[];
  page: number;
  pageSize: number;
  total: number;
}

export interface Stats {
  total: number;
  active: number;
  inactive: number;
}

export function listUsers(p: ListParams = {}): Promise<ListResult> {
  const qs = new URLSearchParams();
  if (p.search) qs.set('search', p.search);
  if (p.status) qs.set('status', p.status);
  qs.set('page', String(p.page ?? 1));
  if (p.pageSize) qs.set('pageSize', String(p.pageSize));
  return request(`/api/v1/users?${qs}`);
}

export const getStats = () => request<Stats>('/api/v1/users/stats');
export const getUser = (id: string) => request<User>(`/api/v1/users/${id}`);
export const createUser = (u: UserInput) =>
  request<User>('/api/v1/users', { method: 'POST', body: JSON.stringify(u) });
export const updateUser = (id: string, u: UserInput) =>
  request<User>(`/api/v1/users/${id}`, { method: 'PUT', body: JSON.stringify(u) });
export const setUserStatus = (id: string, status: Status) =>
  request<User>(`/api/v1/users/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status }) });
export const deleteUser = (id: string) =>
  request<{ deleted: boolean }>(`/api/v1/users/${id}`, { method: 'DELETE' });

export async function exportUsersCsv(p: { search?: string; status?: Status | '' } = {}): Promise<Blob> {
  const qs = new URLSearchParams();
  if (p.search) qs.set('search', p.search);
  if (p.status) qs.set('status', p.status);
  let res: Response;
  try {
    res = await fetch(`${baseUrl}/api/v1/users/export?${qs}`);
  } catch {
    throw new ApiError(UNREACHABLE_MESSAGE, 0);
  }
  if (!res.ok) {
    let body: any = null;
    try {
      body = await res.json();
    } catch {
      /* non-JSON body */
    }
    throw new ApiError(body?.error?.message ?? 'Something went wrong.', res.status, body?.error?.fields ?? {});
  }
  return res.blob();
}
