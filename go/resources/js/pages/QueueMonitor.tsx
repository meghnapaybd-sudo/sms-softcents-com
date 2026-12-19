import { useEffect, useState } from 'react';
import Layout, { cardClass } from '../components/Layout';
import { taka } from '../types';

interface QueueMessage {
    id: number;
    campaign_id: number;
    recipient: string;
    body: string;
    status: string;
    cost_paisa: number;
    created_at: string;
}

interface QueuePayload {
    counts: Record<string, number>;
    messages: QueueMessage[];
    timestamp?: string;
    jobs?: { pending: number; reserved: number; failed: number };
}

const KPI: [string, string, string][] = [
    ['queued', 'Pending (Queued)', 'text-amber-700'],
    ['sent', 'Sent', 'text-sky-700'],
    ['delivered', 'Delivered', 'text-emerald-700'],
    ['failed', 'Failed', 'text-red-700'],
    ['undelivered', 'Undelivered', 'text-orange-700'],
    ['cancelled', 'Cancelled', 'text-slate-600'],
];

export default function QueueMonitor({ queue: initial }: { queue: QueuePayload }) {
    const [queue, setQueue] = useState<QueuePayload>(initial);
    const [live, setLive] = useState(true);
    const [updatedAt, setUpdatedAt] = useState<string>('');

    // Live polling (PHP queue-monitor/data), paused when toggled off.
    useEffect(() => {
        if (!live) return;
        let cancelled = false;
        const poll = async () => {
            try {
                const res = await fetch('/queue-monitor/data', { headers: { Accept: 'application/json' } });
                if (!res.ok || cancelled) return;
                const data = (await res.json()) as QueuePayload;
                if (!cancelled && data.counts) {
                    setQueue(data);
                    setUpdatedAt(data.timestamp ?? new Date().toLocaleTimeString());
                }
            } catch {
                // keep last good payload; next tick retries
            }
        };
        const timer = setInterval(poll, 5000);
        return () => {
            cancelled = true;
            clearInterval(timer);
        };
    }, [live]);

    const refresh = async () => {
        try {
            const res = await fetch('/queue-monitor/data', { headers: { Accept: 'application/json' } });
            if (res.ok) {
                const data = (await res.json()) as QueuePayload;
                if (data.counts) setQueue(data);
            }
        } catch {
            // polling will catch up
        }
    };

    // Cancel/retry endpoints answer JSON (PHP queue-monitor actions).
    const act = async (url: string, confirmText?: string) => {
        if (confirmText && !confirm(confirmText)) return;
        const token = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]*)/)?.[1] ?? '';
        try {
            await fetch(url, {
                method: 'POST',
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': decodeURIComponent(token) },
            });
        } finally {
            void refresh();
        }
    };

    return (
        <Layout title="Live SMS Monitoring">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <span className="inline-flex items-center gap-2 rounded-full bg-red-600 px-3 py-1 text-sm font-semibold text-white">
                    <span className={`h-2 w-2 rounded-full bg-white ${live ? 'animate-pulse' : 'opacity-40'}`} />
                    LIVE
                </span>
                <button type="button" onClick={() => setLive((v) => !v)} className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                    {live ? 'Polling Close' : 'Polling Activate'}
                </button>
                {updatedAt && <span className="text-sm text-slate-500">Last updated: {updatedAt} (every 5 seconds)</span>}
                <span className="ml-auto flex flex-wrap gap-3 text-sm">
                    <button
                        type="button"
                        onClick={() => act('/queue-monitor/cancel-pending', 'Cancel all pending SMS?')}
                        className="inline-flex items-center gap-1 rounded-full border border-amber-300 px-2.5 py-1 text-xs font-medium text-amber-700 hover:bg-amber-50"
                    >
                        ✕ Cancel All Pending
                    </button>
                    <button
                        type="button"
                        onClick={() => act('/queue-monitor/retry-failed', 'Retry all failed SMS?')}
                        className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50"
                    >
                        ↻ Retry All Failed
                    </button>
                </span>
            </div>

            <div className="mb-8 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                {KPI.map(([key, label, color]) => (
                    <div key={key} className={cardClass}>
                        <p className="text-sm text-slate-500">{label}</p>
                        <p className={`mt-1 text-3xl font-bold ${color}`}>{queue.counts[key] ?? 0}</p>
                    </div>
                ))}
            </div>
            {queue.jobs && (
                <p className="mb-4 text-sm text-slate-600">
                    Jobs — pending: {queue.jobs.pending}, reserved: {queue.jobs.reserved},
                    failed: {queue.jobs.failed}
                </p>
            )}
            <h2 className="mb-3 text-lg font-bold">Pending / Failed SMS</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Number</th>
                            <th className="px-4 py-2">Message</th>
                            <th className="px-4 py-2">Campaign</th>
                            <th className="px-4 py-2">Cost</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Time</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {queue.messages.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">{m.recipient}</td>
                                <td className="max-w-xs truncate px-4 py-2">{m.body}</td>
                                <td className="px-4 py-2">#{m.campaign_id}</td>
                                <td className="px-4 py-2">{taka(m.cost_paisa)}</td>
                                <td className="px-4 py-2">
                                    <span className={`rounded-full px-2 py-0.5 text-xs ${m.status === 'queued' ? 'bg-amber-100 text-amber-800' : 'bg-red-100 text-red-800'}`}>
                                        {m.status}
                                    </span>
                                </td>
                                <td className="px-4 py-2">{new Date(m.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-wrap gap-3">
                                        {m.status === 'queued' && (
                                            <>
                                                <button type="button" onClick={() => act(`/queue-monitor/cancel-sms/${m.id}`)} className="inline-flex items-center gap-1 rounded-full border border-amber-300 px-2.5 py-1 text-xs font-medium text-amber-700 hover:bg-amber-50">
                                                    ✕ Cancel
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => act(`/queue-monitor/cancel-campaign/${m.campaign_id}`, `Cancel all pending SMS of campaign #${m.campaign_id}?`)}
                                                    className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50"
                                                >
                                                    ✕ Cancel Campaign
                                                </button>
                                            </>
                                        )}
                                        {(m.status === 'failed' || m.status === 'undelivered' || m.status === 'cancelled') && (
                                            <button type="button" onClick={() => act(`/queue-monitor/retry-sms/${m.id}`)} className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">
                                                ↻ Retry
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {queue.messages.length === 0 && (
                            <tr>
                                <td colSpan={7} className="px-4 py-6 text-center text-slate-500">
                                    No pending/failed message in the queue.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
