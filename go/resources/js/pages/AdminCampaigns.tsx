import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { Campaign, Paginator } from '../types';

interface Props {
    campaigns: Paginator<Campaign>;
    search: string;
    status: string;
    user_id: number;
    source: string;
}

const statuses = ['queued', 'sending', 'completed', 'failed', 'paused'];

export default function AdminCampaigns({ campaigns, search, status, source }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Campaigns">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Form action="/admin/campaigns" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search} placeholder="Search by message or sender" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Status</option>
                        {statuses.map((s) => (
                            <option key={s} value={s}>{s}</option>
                        ))}
                    </select>
                    <select name="source" defaultValue={source} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Sources</option>
                        <option value="web">web</option>
                        <option value="api">api</option>
                        <option value="file">file</option>
                        <option value="group">group</option>
                        <option value="dynamic">dynamic</option>
                    </select>
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/campaigns/delete-all', { ids: selected })}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">Campaign</th>
                            <th className="px-4 py-2">User</th>
                            <th className="px-4 py-2">Recipients / Cost</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {campaigns.data.map((c) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(c.id)} onChange={() => toggle(c.id)} />
                                </td>
                                <td className="px-4 py-2">
                                    <strong>#{c.id}</strong> <span className="text-slate-500">{c.sender_label} · {c.source}</span>
                                    <span className="block max-w-md truncate">{c.body}</span>
                                    <span className="block text-xs text-slate-400">{String(c.created_at ?? '').slice(0, 16).replace('T', ' ')}</span>
                                </td>
                                <td className="max-w-64 px-4 py-2 break-all">{c.user?.email ?? '—'}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{c.recipient_count} recipients · ৳{(c.total_cost_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2">
                                    <select
                                        value={c.status}
                                        onChange={(e) => router.post(`/admin/campaigns/${c.id}/status`, { status: e.target.value })}
                                        className="w-36 rounded border border-slate-300 bg-white px-2 py-1.5 text-sm focus:border-[#4876FF] focus:outline-none"
                                    >
                                        {statuses.map((s) => (
                                            <option key={s} value={s}>{s}</option>
                                        ))}
                                        {!statuses.includes(c.status) && <option value={c.status}>{c.status}</option>}
                                    </select>
                                </td>
                                <td className="px-4 py-2">
                                    <button type="button" onClick={() => router.delete(`/admin/campaigns/${c.id}`)} className="text-red-600 underline">Delete</button>
                                </td>
                            </tr>
                        ))}
                        {campaigns.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No campaigns found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={campaigns.prev_page_url} next={campaigns.next_page_url} />
        </Layout>
    );
}
