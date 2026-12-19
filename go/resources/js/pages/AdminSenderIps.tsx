import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SenderIp, User } from '../types';

interface Props {
    ips: Paginator<SenderIp>;
    users: User[];
    search: string;
    user_id: number;
    status: string;
}

export default function AdminSenderIps({ ips, users, search, user_id, status }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="IP Whitelist">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Form action="/admin/sender-ips" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search} placeholder="Search by IP, note, user name/email/phone" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <select name="user_id" defaultValue={String(user_id || '')} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Customers / Users</option>
                        {users.map((u) => (
                            <option key={u.id} value={u.id}>{u.name} ({u.email})</option>
                        ))}
                    </select>
                    <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Status</option>
                        <option value="1">Active</option>
                        <option value="0">Inactive</option>
                    </select>
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/sender-ips/delete-all', { ids: selected })}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            <div className="mb-4"><a href="#whitelist-ip" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">+ Whitelist IP</a></div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">Customer / User</th>
                            <th className="px-4 py-2">Whitelisted IP / Subnet</th>
                            <th className="px-4 py-2">Note / Purpose</th>
                            <th className="px-4 py-2">Added Date</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {ips.data.map((ip, i) => (
                            <tr key={ip.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(ip.id)} onChange={() => toggle(ip.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="max-w-64 px-4 py-2 break-all">{ip.user ? `${ip.user.name} (${ip.user.email})` : ip.user_id}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{ip.ip_address}</td>
                                <td className="px-4 py-2">{ip.note}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(ip.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${ip.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{ip.status ? 'Active' : 'Inactive'}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Form action={`/admin/sender-ips/${ip.id}/toggle-status`} method="post">
                                            <button type="submit" className="text-[#4876FF] underline">{ip.status ? 'Deactivate' : 'Activate'}</button>
                                        </Form>
                                        <Form action={`/admin/sender-ips/${ip.id}`} method="delete">
                                            <button type="submit" className="text-red-600 underline">Delete</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {ips.data.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-center text-slate-500">No IP addresses found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={ips.prev_page_url} next={ips.next_page_url} />
            <div id="whitelist-ip" className={`${cardClass} mt-6 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Whitelist IP For Customer</h2>
                <Form action="/admin/sender-ips" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">Select Customer / User *<select name="user_id" required defaultValue={user_id || ''} className={inputClass}>
                                <option value="">Select a user</option>
                                {users.map((u) => (
                                    <option key={u.id} value={u.id}>{u.name} ({u.email})</option>
                                ))}
                            </select></label>
                            {errors.user_id && <span className="text-sm text-red-600">{errors.user_id}</span>}
                            <label className="block text-sm">IP Address / Subnet (CIDR) *<input name="ip_address" required placeholder="e.g. 103.10.20.30 or 103.10.20.0/24" className={inputClass} /></label>
                            {errors.ip_address && <span className="text-sm text-red-600">{errors.ip_address}</span>}
                            <label className="block text-sm">Note / Purpose (Optional)<input name="note" placeholder="Note (Optional)" className={inputClass} /></label>
                            <button type="submit" disabled={processing} className={buttonClass}>Save Whitelist</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
