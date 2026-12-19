import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { Campaign, Paginator } from '../types';

interface Props {
    requests: Paginator<Campaign>;
    stats: Record<string, number>;
    search: string;
    status: string;
    user_id: number;
    source: string;
}

const statuses = ['queued', 'sending', 'paused', 'completed', 'failed'];

export default function AdminCampaignRequests({ requests, stats, search, status, source }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
    const setStatus = (id: number, next: string) => router.post(`/admin/campaigns/${id}/status`, { status: next });

    return (
        <Layout title="Campaign Requests">
            <div className="mb-4 flex flex-wrap items-center gap-3 text-sm">
                <Link href="/admin/campaigns/create" className="text-[#4876FF] underline">
                    Create Campaign
                </Link>
                <Link href="/admin/campaign-groups" className="text-[#4876FF] underline">
                    Campaign Groups
                </Link>
                <span className="text-slate-600">
                    Queued {stats.queued ?? 0} · Sending {stats.sending ?? 0} · Paused {stats.paused ?? 0} · Completed{' '}
                    {stats.completed ?? 0} · Failed {stats.failed ?? 0}
                </span>
            </div>
            <p className="mb-4 text-sm text-slate-600">
                Approve queues the campaign, Hold pauses it, Cancel marks it failed. No SMS is sent or balance deducted directly from this page.
            </p>

            <Form action="/admin/campaign-requests" method="get" className="mb-4 flex flex-wrap gap-2">
                <input
                    name="search"
                    defaultValue={search}
                    placeholder="Search contents, sender, customer..."
                    className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`}
                />
                <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Status</option>
                    {statuses.map((s) => (
                        <option key={s} value={s}>
                            {s}
                        </option>
                    ))}
                </select>
                <select name="source" defaultValue={source} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Sources</option>
                    <option value="web">web</option>
                    <option value="api">api</option>
                    <option value="file">file</option>
                    <option value="group">group</option>
                    <option value="dynamic">dynamic</option>
                    <option value="campaign">campaign</option>
                </select>
                <button type="submit" className={buttonClass}>
                    Search
                </button>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => {
                        if (confirm(`Delete ${selected.length} selected campaign request(s)?`)) {
                            router.post('/admin/campaigns/delete-all', { ids: selected });
                        }
                    }}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </Form>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1180px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">User</th>
                            <th className="px-4 py-2">Campaign</th>
                            <th className="px-4 py-2">Senderid ID</th>
                            <th className="px-4 py-2">Number</th>
                            <th className="px-4 py-2">Contents</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {requests.data.map((c, i) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(c.id)} onChange={() => toggle(c.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    {c.user ? (
                                        <Link href={`/admin/users/${c.user.id}`} className="text-[#4876FF] underline">
                                            {c.user.name}
                                        </Link>
                                    ) : (
                                        '—'
                                    )}
                                    <span className="block max-w-56 break-all text-xs text-slate-400">{c.user?.email}</span>
                                </td>
                                <td className="px-4 py-2">
                                    #{c.id} <span className="text-slate-500">({c.source})</span>
                                </td>
                                <td className="px-4 py-2">{c.sender_label}</td>
                                <td className="px-4 py-2">
                                    {c.recipient_count} recipients
                                    <span className="block text-xs text-slate-400">
                                        ৳{(c.total_cost_paisa / 100).toFixed(2)}
                                    </span>
                                </td>
                                <td className="max-w-md truncate px-4 py-2">{c.body}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(c.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2">
                                    <select value={c.status} onChange={(e) => setStatus(c.id, e.target.value)} className="w-36 rounded border border-slate-300 bg-white px-2 py-1.5 text-sm focus:border-[#4876FF] focus:outline-none">
                                        {statuses.map((s) => (
                                            <option key={s} value={s}>
                                                {s}
                                            </option>
                                        ))}
                                        {!statuses.includes(c.status) && <option value={c.status}>{c.status}</option>}
                                    </select>
                                </td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        {c.status !== 'queued' && c.status !== 'completed' && (
                                            <button type="button" onClick={() => setStatus(c.id, 'queued')} className="text-[#4876FF] underline">
                                                Approve
                                            </button>
                                        )}
                                        {c.status === 'queued' && (
                                            <button type="button" onClick={() => setStatus(c.id, 'paused')} className="text-amber-700 underline">
                                                Hold
                                            </button>
                                        )}
                                        {c.status !== 'failed' && c.status !== 'completed' && (
                                            <button type="button" onClick={() => setStatus(c.id, 'failed')} className="text-red-600 underline">
                                                Cancel
                                            </button>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (confirm(`Delete Campaign #${c.id}?`)) router.delete(`/admin/campaigns/${c.id}`);
                                            }}
                                            className="text-red-600 underline"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {requests.data.length === 0 && (
                            <tr>
                                <td colSpan={9} className="px-4 py-6 text-center text-slate-500">
                                    No campaign requests found.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={requests.prev_page_url} next={requests.next_page_url} />
        </Layout>
    );
}
