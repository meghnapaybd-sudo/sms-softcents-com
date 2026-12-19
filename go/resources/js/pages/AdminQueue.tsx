import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import Layout, { buttonClass, cardClass } from '../components/Layout';
import type { QueueStats } from '../types';

interface QueueMessage {
    id: number;
    recipient: string;
    sender_label?: string;
    body: string;
    status: string;
    created_at: string;
    user?: { name: string; email: string } | null;
}

export default function AdminQueue({ stats }: { stats: QueueStats }) {
    const [counts, setCounts] = useState<Record<string, number>>({});
    const [messages, setMessages] = useState<QueueMessage[]>([]);
    const [paused, setPaused] = useState(false);
    const [intervalSec, setIntervalSec] = useState(5);

    useEffect(() => {
        let cancelled = false;
        const load = async () => {
            try {
                const res = await fetch('/admin/queue-monitor/data', { headers: { Accept: 'application/json' } });
                const data = await res.json();
                if (!cancelled) {
                    setCounts(data.counts ?? {});
                    setMessages(data.messages ?? []);
                }
            } catch {
                /* stats cards above still show */
            }
        };
        load();
        if (paused) return () => { cancelled = true; };
        const timer = setInterval(load, intervalSec * 1000);
        return () => {
            cancelled = true;
            clearInterval(timer);
        };
    }, [paused, intervalSec]);

    const cards: [string, number][] = [
        ['Pending jobs', stats.pending],
        ['Delayed jobs', stats.delayed],
        ['Reserved (Running) jobs', stats.reserved],
        ['Failed jobs', stats.failed],
        ['Queued SMS message', stats.queued_messages],
        ...Object.entries(counts).map(([k, v]): [string, number] => [`SMS ${k}`, v]),
    ];
    return (
        <Layout title="Live SMS Monitoring (NOC)">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <span className="text-sm text-slate-600">
                    Gateway: <strong>{stats.gateway_name}</strong> · Global SMS Queue Statistics
                </span>
                {[2, 5, 10].map((s) => (
                    <button
                        key={s}
                        type="button"
                        onClick={() => setIntervalSec(s)}
                        className={`rounded border px-2 py-1 text-sm ${intervalSec === s ? 'bg-[#4876FF] text-white' : 'bg-white'}`}
                    >
                        {s}s
                    </button>
                ))}
                <button type="button" onClick={() => setPaused(!paused)} className="text-sm underline">
                    {paused ? 'Resume' : 'Pause'}
                </button>
                <button type="button" onClick={() => router.reload()} className="text-sm underline">
                    Refresh Now
                </button>
                <button
                    type="button"
                    onClick={() => router.post('/admin/queue-monitor/retry-failed')}
                    className="text-sm text-[#4876FF] underline"
                >
                    Retry All Failed
                </button>
                <button
                    type="button"
                    onClick={() => {
                        if (confirm('Flush failed jobs?')) router.post('/admin/queue-monitor/flush-failed');
                    }}
                    className="text-sm text-red-600 underline"
                >
                    Flush Failed
                </button>
            </div>
            <div className="mb-8 grid grid-cols-2 gap-3 sm:grid-cols-3">
                {cards.map(([label, value]) => (
                    <div key={label} className={cardClass}>
                        <p className="text-sm text-slate-600">{label}</p>
                        <p className="mt-1 text-2xl font-bold">{value}</p>
                    </div>
                ))}
            </div>

            <h2 className="mb-3 text-lg font-bold">Active Message Queues &amp; Pipelines</h2>
            <div className="mb-8 overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">Queue Name</th>
                            <th className="px-4 py-2">Ready / Total</th>
                            <th className="px-4 py-2">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {stats.by_queue.map((row) => (
                            <tr key={row.queue} className="border-b border-slate-100">
                                <td className="px-4 py-2">{row.queue}</td>
                                <td className="px-4 py-2">{row.total}</td>
                                <td className="px-4 py-2">
                                    <button
                                        type="button"
                                        onClick={() => {
                                            if (confirm(`Purge the ${row.queue} queue?`)) {
                                                router.post(`/admin/queue-monitor/purge/${row.queue}`);
                                            }
                                        }}
                                        className="text-red-600 underline"
                                    >
                                        Purge
                                    </button>
                                </td>
                            </tr>
                        ))}
                        {stats.by_queue.length === 0 && (
                            <tr><td colSpan={3} className="px-4 py-6 text-center text-slate-500">No jobs in queue.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>

            <h2 className="mb-3 text-lg font-bold">Live SMS Dispatch Stream</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">Time</th>
                            <th className="px-4 py-2">User / Sender</th>
                            <th className="px-4 py-2">Recipient</th>
                            <th className="px-4 py-2">Message Content</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2 whitespace-nowrap">{String(m.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2">{m.user?.name ?? '—'} / {m.sender_label ?? '—'}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{m.recipient}</td>
                                <td className="max-w-md truncate px-4 py-2">{m.body}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(m.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(m.status).toLowerCase() === 'pending' || String(m.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{m.status}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        {m.status === 'queued' && (
                                            <button
                                                type="button"
                                                onClick={() => router.post(`/admin/queue-monitor/sms/cancel/${m.id}`)}
                                                className="text-red-600 underline"
                                            >
                                                Cancel
                                            </button>
                                        )}
                                        {(m.status === 'failed' || m.status === 'undelivered') && (
                                            <button
                                                type="button"
                                                onClick={() => router.post(`/admin/queue-monitor/sms/retry/${m.id}`)}
                                                className="text-[#4876FF] underline"
                                            >
                                                Retry
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {messages.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No recent queued/failed SMS.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <p className="mt-4 text-sm text-slate-500">
                <button type="button" className={buttonClass} onClick={() => router.reload()}>
                    Refresh
                </button>
            </p>
        </Layout>
    );
}
