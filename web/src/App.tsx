import React, { useEffect, useState } from 'react';
import {
  api,
  Incident,
  Monitor,
  MonitorAnalytics,
  NotificationChannel,
  Workspace,
} from './api/client';

export default function App() {
  const [token, setToken] = useState<string>(() => localStorage.getItem('uptrix_token') || '');
  const [authMode, setAuthMode] = useState<'login' | 'register'>('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [name, setName] = useState('');
  const [error, setError] = useState('');

  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [activeWs, setActiveWs] = useState<string>('');
  const [newWsName, setNewWsName] = useState('');

  const [monitors, setMonitors] = useState<Monitor[]>([]);
  const [analytics, setAnalytics] = useState<Record<string, MonitorAnalytics>>({});
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [channels, setChannels] = useState<NotificationChannel[]>([]);

  const [monName, setMonName] = useState('');
  const [monUrl, setMonUrl] = useState('');
  const [monInterval, setMonInterval] = useState(60);

  const [chType, setChType] = useState<'email' | 'telegram'>('email');
  const [chName, setChName] = useState('');
  const [chTarget, setChTarget] = useState('');
  const [chToken, setChToken] = useState('');

  useEffect(() => {
    if (!token) return;
    api
      .listWorkspaces(token)
      .then((list) => {
        setWorkspaces(list);
        if (list.length > 0 && !activeWs) {
          setActiveWs(list[0].id);
        }
      })
      .catch((err) => setError(err.message));
  }, [token, activeWs]);

  useEffect(() => {
    if (!token || !activeWs) return;
    refreshWorkspaceData(token, activeWs);
  }, [token, activeWs]);

  async function refreshWorkspaceData(tok: string, wsId: string) {
    try {
      const [mons, incs, chs] = await Promise.all([
        api.listMonitors(tok, wsId),
        api.listIncidents(tok, wsId),
        api.listChannels(tok, wsId),
      ]);
      setMonitors(mons);
      setIncidents(incs);
      setChannels(chs);

      const entries = await Promise.all(
        mons.map(async (m) => [m.id, await api.getAnalytics(tok, wsId, m.id, '24h')] as const)
      );
      setAnalytics(Object.fromEntries(entries));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load workspace data');
    }
  }

  async function handleAuth(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    try {
      const res =
        authMode === 'login'
          ? await api.login(email, password)
          : await api.register(email, password, name);
      localStorage.setItem('uptrix_token', res.access_token);
      setToken(res.access_token);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Authentication failed');
    }
  }

  function logout() {
    localStorage.removeItem('uptrix_token');
    setToken('');
    setWorkspaces([]);
    setActiveWs('');
  }

  async function handleCreateWorkspace(e: React.FormEvent) {
    e.preventDefault();
    if (!newWsName.trim()) return;
    try {
      const ws = await api.createWorkspace(token, newWsName.trim());
      setWorkspaces((prev) => [ws, ...prev]);
      setActiveWs(ws.id);
      setNewWsName('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create workspace');
    }
  }

  async function handleCreateMonitor(e: React.FormEvent) {
    e.preventDefault();
    if (!activeWs) return;
    try {
      await api.createMonitor(token, activeWs, {
        name: monName,
        url: monUrl,
        method: 'GET',
        interval_seconds: Number(monInterval),
      });
      setMonName('');
      setMonUrl('');
      await refreshWorkspaceData(token, activeWs);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create monitor');
    }
  }

  async function handleCreateChannel(e: React.FormEvent) {
    e.preventDefault();
    if (!activeWs) return;
    try {
      const config: Record<string, string> =
        chType === 'email'
          ? { to: chTarget }
          : { bot_token: chToken, chat_id: chTarget };
      await api.createChannel(token, activeWs, { type: chType, name: chName, config });
      setChName('');
      setChTarget('');
      setChToken('');
      await refreshWorkspaceData(token, activeWs);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add notification channel');
    }
  }

  if (!token) {
    return (
      <div className="min-h-screen flex items-center justify-center p-4">
        <div className="w-full max-w-md rounded-xl border border-slate-800 bg-slate-900 p-6 shadow-xl">
          <h1 className="text-2xl font-bold tracking-tight text-emerald-400">Uptrix</h1>
          <p className="text-sm text-slate-400 mb-6">Monitor. Measure. Improve.</p>
          {error && <div className="mb-4 rounded bg-rose-950/60 border border-rose-700 p-2 text-sm text-rose-200">{error}</div>}
          <form onSubmit={handleAuth} className="space-y-4">
            {authMode === 'register' && (
              <input
                type="text"
                placeholder="Full name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
                className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm"
              />
            )}
            <input
              type="email"
              placeholder="Email address"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm"
            />
            <input
              type="password"
              placeholder="Password (min 8 chars)"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm"
            />
            <button
              type="submit"
              className="w-full rounded-lg bg-emerald-500 py-2 text-sm font-semibold text-slate-950 hover:bg-emerald-400"
            >
              {authMode === 'login' ? 'Sign In' : 'Create Account'}
            </button>
          </form>
          <button
            type="button"
            onClick={() => setAuthMode(authMode === 'login' ? 'register' : 'login')}
            className="mt-4 text-xs text-slate-400 hover:text-slate-200"
          >
            {authMode === 'login' ? 'Need an account? Register' : 'Already have an account? Sign In'}
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100">
      <header className="border-b border-slate-800 bg-slate-900/70 px-6 py-4 flex items-center justify-between">
        <div>
          <span className="text-xl font-bold text-emerald-400">Uptrix</span>
          <span className="ml-3 text-xs text-slate-400">API Monitoring &amp; Analytics</span>
        </div>
        <div className="flex items-center gap-3">
          <select
            value={activeWs}
            onChange={(e) => setActiveWs(e.target.value)}
            className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-sm"
          >
            {workspaces.map((ws) => (
              <option key={ws.id} value={ws.id}>
                {ws.name} ({ws.role})
              </option>
            ))}
          </select>
          <form onSubmit={handleCreateWorkspace} className="flex gap-2">
            <input
              type="text"
              placeholder="New workspace"
              value={newWsName}
              onChange={(e) => setNewWsName(e.target.value)}
              className="rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-sm w-36"
            />
            <button type="submit" className="rounded-lg bg-slate-800 px-3 py-1.5 text-xs hover:bg-slate-700">
              + Workspace
            </button>
          </form>
          <button onClick={logout} className="rounded-lg border border-slate-700 px-3 py-1.5 text-xs hover:bg-slate-800">
            Logout
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-6xl p-6 space-y-8">
        {error && <div className="rounded-lg border border-rose-700 bg-rose-950/50 p-3 text-sm text-rose-200">{error}</div>}

        <section className="rounded-xl border border-slate-800 bg-slate-900 p-5">
          <h2 className="text-lg font-semibold mb-4">Monitors</h2>
          <form onSubmit={handleCreateMonitor} className="grid grid-cols-1 md:grid-cols-4 gap-3 mb-5">
            <input
              type="text"
              placeholder="Monitor name"
              value={monName}
              onChange={(e) => setMonName(e.target.value)}
              required
              className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm"
            />
            <input
              type="url"
              placeholder="https://api.example.com/health"
              value={monUrl}
              onChange={(e) => setMonUrl(e.target.value)}
              required
              className="rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm md:col-span-2"
            />
            <div className="flex gap-2">
              <input
                type="number"
                min={10}
                value={monInterval}
                onChange={(e) => setMonInterval(Number(e.target.value))}
                className="w-24 rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm"
              />
              <button type="submit" className="flex-1 rounded-lg bg-emerald-500 px-4 py-2 text-sm font-semibold text-slate-950 hover:bg-emerald-400">
                Add
              </button>
            </div>
          </form>

          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-slate-800 text-slate-400">
                <tr>
                  <th className="py-2">Name</th>
                  <th className="py-2">URL</th>
                  <th className="py-2">Status</th>
                  <th className="py-2">24h Uptime</th>
                  <th className="py-2">Avg Latency</th>
                  <th className="py-2"></th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/70">
                {monitors.map((m) => {
                  const stats = analytics[m.id];
                  return (
                    <tr key={m.id}>
                      <td className="py-2.5 font-medium">{m.name}</td>
                      <td className="py-2.5 text-slate-400">{m.url}</td>
                      <td className="py-2.5">
                        <span
                          className={`rounded-full px-2 py-0.5 text-xs font-medium ${
                            m.last_status === 'up'
                              ? 'bg-emerald-500/20 text-emerald-300'
                              : m.last_status === 'down'
                              ? 'bg-rose-500/20 text-rose-300'
                              : 'bg-slate-700 text-slate-300'
                          }`}
                        >
                          {m.last_status.toUpperCase()}
                        </span>
                      </td>
                      <td className="py-2.5">{stats ? `${stats.uptime_percentage.toFixed(2)}%` : '—'}</td>
                      <td className="py-2.5">{stats ? `${Math.round(stats.avg_response_time_ms)} ms` : '—'}</td>
                      <td className="py-2.5 text-right">
                        <button
                          onClick={() => api.deleteMonitor(token, activeWs, m.id).then(() => refreshWorkspaceData(token, activeWs))}
                          className="text-xs text-rose-400 hover:text-rose-300"
                        >
                          Delete
                        </button>
                      </td>
                    </tr>
                  );
                })}
                {monitors.length === 0 && (
                  <tr>
                    <td colSpan={6} className="py-6 text-center text-slate-500">
                      No monitors configured yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
          <section className="rounded-xl border border-slate-800 bg-slate-900 p-5">
            <h2 className="text-lg font-semibold mb-4">Incidents</h2>
            <div className="space-y-3">
              {incidents.map((inc) => (
                <div key={inc.id} className="rounded-lg border border-slate-800 bg-slate-950 p-3 flex items-center justify-between">
                  <div>
                    <div className="font-medium text-sm">{inc.title}</div>
                    <div className="text-xs text-slate-400">{inc.cause || 'No details'} • {inc.status.toUpperCase()}</div>
                  </div>
                  {inc.status !== 'resolved' && (
                    <div className="flex gap-2">
                      {inc.status === 'open' && (
                        <button
                          onClick={() => api.acknowledgeIncident(token, activeWs, inc.id).then(() => refreshWorkspaceData(token, activeWs))}
                          className="rounded bg-amber-500/20 px-2.5 py-1 text-xs text-amber-300"
                        >
                          Ack
                        </button>
                      )}
                      <button
                        onClick={() => api.resolveIncident(token, activeWs, inc.id).then(() => refreshWorkspaceData(token, activeWs))}
                        className="rounded bg-emerald-500/20 px-2.5 py-1 text-xs text-emerald-300"
                      >
                        Resolve
                      </button>
                    </div>
                  )}
                </div>
              ))}
              {incidents.length === 0 && <p className="text-sm text-slate-500">No incidents recorded.</p>}
            </div>
          </section>

          <section className="rounded-xl border border-slate-800 bg-slate-900 p-5">
            <h2 className="text-lg font-semibold mb-4">Notification Channels</h2>
            <form onSubmit={handleCreateChannel} className="space-y-2 mb-4">
              <div className="flex gap-2">
                <select
                  value={chType}
                  onChange={(e) => setChType(e.target.value as 'email' | 'telegram')}
                  className="rounded-lg border border-slate-700 bg-slate-950 px-2.5 py-1.5 text-sm"
                >
                  <option value="email">Email</option>
                  <option value="telegram">Telegram</option>
                </select>
                <input
                  type="text"
                  placeholder="Channel name"
                  value={chName}
                  onChange={(e) => setChName(e.target.value)}
                  required
                  className="flex-1 rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-sm"
                />
              </div>
              <input
                type="text"
                placeholder={chType === 'email' ? 'alerts@example.com' : 'Telegram Chat ID'}
                value={chTarget}
                onChange={(e) => setChTarget(e.target.value)}
                required
                className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-sm"
              />
              {chType === 'telegram' && (
                <input
                  type="password"
                  placeholder="Telegram Bot Token"
                  value={chToken}
                  onChange={(e) => setChToken(e.target.value)}
                  required
                  className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-sm"
                />
              )}
              <button type="submit" className="w-full rounded-lg bg-slate-800 py-1.5 text-xs font-medium hover:bg-slate-700">
                Add Channel
              </button>
            </form>
            <div className="space-y-2">
              {channels.map((ch) => (
                <div key={ch.id} className="rounded border border-slate-800 bg-slate-950 px-3 py-2 text-sm flex justify-between">
                  <span>{ch.name}</span>
                  <span className="text-xs text-slate-400 uppercase">{ch.type}</span>
                </div>
              ))}
              {channels.length === 0 && <p className="text-sm text-slate-500">No channels configured.</p>}
            </div>
          </section>
        </div>
      </main>
    </div>
  );
}
