import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { CampaignGroup } from '../components/AdminCampaignGroupForm';
import type { Paginator } from '../types';

interface Props {
    groups: Paginator<CampaignGroup>;
    search: string;
    status: string;
    user_id: number;
}

export default function AdminCampaignGroups({ groups, search, status }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Campaign Groups">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Link href="/admin/campaigns/create" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">
                    + Create Campaign
                </Link>
                <Link href="/admin/campaign-requests" className="text-sm text-[#4876FF] underline">
                    Campaign Requests
                </Link>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => {
                        if (confirm(`Delete ${selected.length} selected campaign(s)?`)) {
                            router.post('/admin/campaign-groups/delete-all', { ids: selected });
                        }
                    }}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            <Form action="/admin/campaign-groups" method="get" className="mb-4 flex flex-wrap gap-2">
                <input name="search" defaultValue={search} placeholder="Search..." className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Status</option>
                    <option value="1">Active</option>
                    <option value="0">Deactive</option>
                </select>
                <button type="submit" className={buttonClass}>
                    Search
                </button>
            </Form>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Campaign Name</th>
                            <th className="px-4 py-2">Customer</th>
                            <th className="px-4 py-2">Number</th>
                            <th className="px-4 py-2">Total Numbers</th>
                            <th className="px-4 py-2">Description</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {groups.data.map((g, i) => (
                            <tr key={g.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(g.id)} onChange={() => toggle(g.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    <strong>{g.name}</strong>
                                    <span className="block text-xs text-slate-400">{String(g.created_at ?? '').slice(0, 16).replace('T', ' ')}</span>
                                </td>
                                <td className="max-w-64 px-4 py-2 break-all">{g.user ? `${g.user.name} (${g.user.email})` : 'Platform'}</td>
                                <td className="max-w-56 px-4 py-2">
                                    <details>
                                        <summary className="cursor-pointer truncate text-[#4876FF] underline">{g.numbers}</summary>
                                        <span className="block max-w-md whitespace-pre-wrap">{g.numbers}</span>
                                    </details>
                                </td>
                                <td className="px-4 py-2">{g.total_numbers}</td>
                                <td className="max-w-56 truncate px-4 py-2">{g.description ?? '—'}</td>
                                <td className="px-4 py-2">
                                    <button
                                        type="button"
                                        onClick={() => router.post(`/admin/campaign-groups/${g.id}/status`)}
                                        className={`rounded-full px-2 py-0.5 text-xs font-medium ${g.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}
                                    >
                                        {g.status ? 'Active' : 'Deactive'}
                                    </button>
                                </td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Link href={`/admin/campaign-groups/${g.id}/edit`} className="text-[#4876FF] underline">
                                            Edit
                                        </Link>
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (confirm(`Delete ${g.name}?`)) {
                                                    router.delete(`/admin/campaign-groups/${g.id}`);
                                                }
                                            }}
                                            className="text-red-600 underline"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {groups.data.length === 0 && (
                            <tr>
                                <td colSpan={9} className="px-4 py-6 text-center text-slate-500">
                                    No campaign groups found. Use Create Campaign to add one.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={groups.prev_page_url} next={groups.next_page_url} />
        </Layout>
    );
}
