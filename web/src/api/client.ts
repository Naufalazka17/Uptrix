export interface ApiResponse<T> {
  success: boolean;
  message: string;
  data?: T;
}

export interface User {
  id: string;
  email: string;
  name: string;
}

export interface Workspace {
  id: string;
  name: string;
  slug: string;
  role?: string;
}

export interface Monitor {
  id: string;
  workspace_id: string;
  name: string;
  url: string;
  method: string;
  interval_seconds: number;
  timeout_ms: number;
  expected_status: number;
  is_active: boolean;
  last_status: 'unknown' | 'up' | 'down';
  last_checked_at?: string;
}

export interface MonitorAnalytics {
  monitor_id: string;
  window: string;
  total_checks: number;
  up_checks: number;
  down_checks: number;
  uptime_percentage: number;
  avg_response_time_ms: number;
  min_response_time_ms: number;
  max_response_time_ms: number;
}

export interface Incident {
  id: string;
  monitor_id: string;
  status: 'open' | 'acknowledged' | 'resolved';
  title: string;
  cause: string;
  started_at: string;
  resolved_at?: string;
}

export interface NotificationChannel {
  id: string;
  type: 'email' | 'telegram';
  name: string;
  is_active: boolean;
}

const API_BASE = import.meta.env.VITE_API_BASE ?? '';

async function request<T>(path: string, options: RequestInit = {}, token?: string): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> | undefined),
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const body = (await res.json()) as ApiResponse<T>;
  if (!res.ok || !body.success) {
    throw new Error(body.message || `Request failed (${res.status})`);
  }
  return body.data as T;
}

export const api = {
  register: (email: string, password: string, name: string) =>
    request<{ access_token: string; user: User }>('/api/v1/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password, name }),
    }),
  login: (email: string, password: string) =>
    request<{ access_token: string; user: User }>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  listWorkspaces: (token: string) => request<Workspace[]>('/api/v1/workspaces', {}, token),
  createWorkspace: (token: string, name: string) =>
    request<Workspace>('/api/v1/workspaces', { method: 'POST', body: JSON.stringify({ name }) }, token),
  listMonitors: (token: string, wsId: string) =>
    request<Monitor[]>(`/api/v1/workspaces/${wsId}/monitors`, {}, token),
  createMonitor: (token: string, wsId: string, payload: { name: string; url: string; method: string; interval_seconds: number }) =>
    request<Monitor>(`/api/v1/workspaces/${wsId}/monitors`, { method: 'POST', body: JSON.stringify(payload) }, token),
  deleteMonitor: (token: string, wsId: string, monitorId: string) =>
    request<void>(`/api/v1/workspaces/${wsId}/monitors/${monitorId}`, { method: 'DELETE' }, token),
  getAnalytics: (token: string, wsId: string, monitorId: string, window = '24h') =>
    request<MonitorAnalytics>(`/api/v1/workspaces/${wsId}/monitors/${monitorId}/analytics?window=${window}`, {}, token),
  listIncidents: (token: string, wsId: string) =>
    request<Incident[]>(`/api/v1/workspaces/${wsId}/incidents`, {}, token),
  acknowledgeIncident: (token: string, wsId: string, incidentId: string) =>
    request<Incident>(`/api/v1/workspaces/${wsId}/incidents/${incidentId}/acknowledge`, { method: 'POST' }, token),
  resolveIncident: (token: string, wsId: string, incidentId: string) =>
    request<Incident>(`/api/v1/workspaces/${wsId}/incidents/${incidentId}/resolve`, { method: 'POST' }, token),
  listChannels: (token: string, wsId: string) =>
    request<NotificationChannel[]>(`/api/v1/workspaces/${wsId}/notifications/channels`, {}, token),
  createChannel: (token: string, wsId: string, payload: { type: 'email' | 'telegram'; name: string; config: Record<string, string> }) =>
    request<NotificationChannel>(`/api/v1/workspaces/${wsId}/notifications/channels`, { method: 'POST', body: JSON.stringify(payload) }, token),
};
