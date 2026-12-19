import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SenderId, SmsGateway, User } from '../types';

interface Props {
    senders: Paginator<SenderId>;
    stats: Record<string, number>;
    gateways: SmsGateway[];
    users: User[];
    search: string;
    status: string;
    masking: string;
    gateway_id: number;
    user_id: number;
    per_page?: number;
}

export default function AdminSenderIds({ senders, stats, gateways, users, search, status, masking, gateway_id, per_page }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const [assignGateway, setAssignGateway] = useState('0');
    const [assignUser, setAssignUser] = useState('');
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
    const gatewayName = (id?: number | null) =>
        id ? (gateways.find((g) => g.id === id)?.name ?? `#${id}`) : 'Unassigned';

    return (
        <Layout title="Manage Senderids">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Link href="/admin/sender-ids/create" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">
                    + Create Senderid
                </Link>
                <span className="text-sm text-slate-600">
                    Total {stats.total ?? 0} · Pending {stats.pending ?? 0} · Approved {stats.approved ?? 0} · Rejected{' '}
                    {stats.rejected ?? 0}
                </span>
            </div>

            <Form action="/admin/sender-ids" method="get" className="mb-4 flex flex-wrap items-center gap-2">
                <input
                    name="search"
                    defaultValue={search}
                    placeholder="Search Sender ID, Customer..."
                    className={`${inputClass} min-w-64 flex-1 sm:max-w-md`}
                />
                <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Status</option>
                    <option value="pending">Pending</option>
                    <option value="approved">Active (Approved)</option>
                    <option value="rejected">Deactive (Rejected)</option>
                </select>
                <select name="masking" defaultValue={masking} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Types</option>
                    <option value="1">Masking</option>
                    <option value="0">Non-Masking</option>
                </select>
                <select name="gateway_id" defaultValue={String(gateway_id)} className={`${inputClass} sm:w-auto`}>
                    <option value="0">All Gateways</option>
                    <option value="-1">Unassigned Gateway</option>
                    {gateways.map((g) => (
                        <option key={g.id} value={g.id}>
                            {g.name}
                        </option>
                    ))}
                </select>
                <select name="per_page" defaultValue={String(per_page ?? 20)} className={`${inputClass} sm:w-auto`} aria-label="Per page">
                    <option value="20">20</option>
                    <option value="50">50</option>
                    <option value="100">100</option>
                </select>
                <button type="submit" className={buttonClass}>
                    Search
                </button>
                <Link href="/admin/sender-ids" className="inline-flex items-center text-sm text-slate-600 underline">
                    Reset Filters
                </Link>
            </Form>

            {selected.length > 0 && (
                <div className={`${cardClass} mb-4 flex flex-wrap items-end gap-3`}>
                    <span className="text-sm font-medium">{selected.length} Sender ID(s) selected</span>
                    <label className="text-sm">
                        Assign Gateway to Selected
                        <select value={assignGateway} onChange={(e) => setAssignGateway(e.target.value)} className={inputClass}>
                            <option value="0">Unassigned / Remove Gateway</option>
                            {gateways.map((g) => (
                                <option key={g.id} value={g.id}>
                                    {g.name}
                                </option>
                            ))}
                        </select>
                    </label>
                    <button
                        type="button"
                        className={buttonClass}
                        onClick={() =>
                            router.post('/admin/sender-ids/assign-gateway', {
                                ids: selected,
                                gateway_id: Number(assignGateway),
                            })
                        }
                    >
                        Assign Gateway
                    </button>
                    <label className="text-sm">
                        Assign User to Selected
                        <select value={assignUser} onChange={(e) => setAssignUser(e.target.value)} className={inputClass}>
                            <option value="">Select a customer</option>
                            {users.map((u) => (
                                <option key={u.id} value={u.id}>
                                    {u.name} — {u.email}
                                </option>
                            ))}
                        </select>
                    </label>
                    <button
                        type="button"
                        disabled={!assignUser}
                        className={buttonClass}
                        onClick={() =>
                            router.post('/admin/sender-ids/assign-user', {
                                ids: selected,
                                user_id: Number(assignUser),
                            })
                        }
                    >
                        Assign User
                    </button>
                    <button
                        type="button"
                        className="text-sm text-red-600 underline"
                        onClick={() => {
                            if (confirm(`Delete ${selected.length} selected Sender ID(s)?`)) {
                                router.post('/admin/sender-ids/delete-all', { ids: selected });
                            }
                        }}
                    >
                        Delete Selected
                    </button>
                </div>
            )}

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1080px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Customer Name</th>
                            <th className="px-4 py-2">Customer Phone</th>
                            <th className="px-4 py-2">Sender Id</th>
                            <th className="px-4 py-2">Assigned Gateway</th>
                            <th className="px-4 py-2">Type</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {senders.data.map((s, i) => (
                            <tr key={s.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(s.id)} onChange={() => toggle(s.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    {s.user ? (
                                        <Link href={`/admin/users/${s.user.id}`} className="text-[#4876FF] underline">
                                            {s.user.name}
                                        </Link>
                                    ) : (
                                        '—'
                                    )}
                                    <span className="block max-w-56 break-all text-xs text-slate-400">{s.user?.email}</span>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{s.user?.phone ?? '—'}</td>
                                <td className="px-4 py-2">
                                    <strong>{s.name}</strong>
                                    {s.is_default && <span className="ml-1 rounded bg-[#ecf1f9] px-1.5 py-0.5 text-xs">default</span>}
                                    <span className="block text-xs text-slate-400">{String(s.created_at ?? '').slice(0, 16).replace('T', ' ')}</span>
                                </td>
                                <td className="px-4 py-2">{gatewayName(s.gateway_id)}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{s.masking ? 'Masking' : 'Non-Masking'}</td>
                                <td className="px-4 py-2">
                                    <select
                                        value={s.status}
                                        onChange={(e) => router.post(`/admin/sender-ids/${s.id}/status`, { status: e.target.value })}
                                        className="w-40 rounded border border-slate-300 bg-white px-2 py-1.5 text-sm focus:border-[#4876FF] focus:outline-none"
                                    >
                                        <option value="pending">Pending</option>
                                        <option value="approved">Active (Approved)</option>
                                        <option value="rejected">Deactive (Rejected)</option>
                                    </select>
                                </td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Link href={`/admin/sender-ids/${s.id}/edit`} className="text-[#4876FF] underline">
                                            Edit
                                        </Link>
                                        {s.status !== 'approved' && (
                                            <button
                                                type="button"
                                                onClick={() => router.post(`/admin/sender-ids/${s.id}/approve`)}
                                                className="text-[#4876FF] underline"
                                            >
                                                Approve
                                            </button>
                                        )}
                                        {s.status !== 'rejected' && (
                                            <button
                                                type="button"
                                                onClick={() => router.post(`/admin/sender-ids/${s.id}/reject`)}
                                                className="text-amber-700 underline"
                                            >
                                                Reject
                                            </button>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (confirm(`Delete ${s.name}?`)) router.delete(`/admin/sender-ids/${s.id}`);
                                            }}
                                            className="text-red-600 underline"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {senders.data.length === 0 && (
                            <tr>
                                <td colSpan={9} className="px-4 py-6 text-center text-slate-500">
                                    No Sender IDs found.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={senders.prev_page_url} next={senders.next_page_url} />
        </Layout>
    );
}
