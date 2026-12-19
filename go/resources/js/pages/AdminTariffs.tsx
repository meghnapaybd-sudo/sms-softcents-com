import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { Paginator, User } from '../types';
import { taka } from '../types';

interface Props {
    users: Paginator<User>;
    search: string;
    role: string;
    status: string;
    parents?: User[];
}

export default function AdminTariffs({ users, search, role, status, parents }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const [bulkMasking, setBulkMasking] = useState('');
    const [bulkNonMasking, setBulkNonMasking] = useState('');
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
    const parentName = (id?: number | null) =>
        id ? (parents?.find((p) => p.id === id)?.name ?? `#${id}`) : '—';
    return (
        <Layout title="Tariff Management">
            <div className="mb-4 flex flex-wrap gap-2 text-sm">
                {[
                    ['', 'All Accounts', '/admin/tariffs'],
                    ['sp', 'Resellers (SP)', '/admin/tariffs?role=sp'],
                    ['ssp', 'Sub Resellers (SSP)', '/admin/tariffs?role=ssp'],
                    ['customer', 'Customers', '/admin/tariffs?role=customer'],
                ].map(([value, label, href]) => (
                    <Link
                        key={label}
                        href={href}
                        className={`rounded-full px-3 py-1.5 font-medium ${role === value ? 'bg-[#4876FF] text-white' : 'bg-white text-[#4876FF] ring-1 ring-slate-200'}`}
                    >
                        {label}
                    </Link>
                ))}
                <Link href="/admin/users" className="inline-flex items-center text-slate-600 underline">All Users</Link>
            </div>
            <h2 className="mb-3 font-semibold">Tariff &amp; Rate Management</h2>
            <p className="mb-4 text-sm text-slate-600">
                Manage per-SMS tariff rates for Customers, Resellers, and Sub-Resellers. Rates are entered in paisa (100 paisa = ৳1); change a row and click Set Tariff to save.
            </p>
            <Form action="/admin/tariffs" method="get" className="mb-4 flex flex-wrap items-center gap-2">
                <input name="search" defaultValue={search} placeholder="Search by name, username, email, or phone..." className={`${inputClass} min-w-64 flex-1 sm:max-w-md`} />
                <select name="role" defaultValue={role} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Roles</option>
                    <option value="sp">SP (Reseller)</option>
                    <option value="ssp">SSP (Sub-Reseller)</option>
                    <option value="customer">Customer</option>
                    <option value="admin">Admin</option>
                    <option value="superadmin">Superadmin</option>
                </select>
                <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Status</option>
                    <option value="active">Active</option>
                    <option value="suspend">Suspend</option>
                    <option value="pending">Pending</option>
                </select>
                <button type="submit" className={buttonClass}>Search</button>
            </Form>
            <Form action="/admin/tariffs/bulk-update" method="post" className="mb-4 flex flex-wrap items-center gap-2 rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-3">
                <span className="text-sm font-medium">Multiple Tariff Update:</span>
                <select name="role" className={`${inputClass} sm:w-auto`} defaultValue="customer">
                    <option value="customer">All Customers</option>
                    <option value="ssp">All Sub-Resellers (SSP)</option>
                    <option value="sp">All Resellers (SP)</option>
                </select>
                <input name="masking_rate_paisa" type="number" min="0" max="10000" required placeholder="Masking Rate (paisa)" className="w-full rounded border border-slate-300 px-3 py-2.5 text-base sm:w-44 sm:px-2 sm:py-1.5 sm:text-sm" />
                <input name="non_masking_rate_paisa" type="number" min="0" max="10000" required placeholder="Non-Masking Rate (paisa)" className="w-full rounded border border-slate-300 px-3 py-2.5 text-base sm:w-48 sm:px-2 sm:py-1.5 sm:text-sm" />
                <button type="submit" className={buttonClass}>Update Tariff Rates</button>
            </Form>
            <div className="mb-4 flex max-w-3xl flex-wrap items-center gap-2 rounded-lg border border-slate-200 bg-white p-3">
                <span className="text-sm font-medium">Set Tariff for Selected Accounts ({selected.length}):</span>
                <input value={bulkNonMasking} onChange={(e) => setBulkNonMasking(e.target.value)} type="number" min="0" placeholder="Non-Masking Rate (paisa)" className="w-full rounded border border-slate-300 px-3 py-2.5 text-base sm:w-44 sm:px-2 sm:py-1.5 sm:text-sm" />
                <input value={bulkMasking} onChange={(e) => setBulkMasking(e.target.value)} type="number" min="0" placeholder="Masking Rate (paisa)" className="w-full rounded border border-slate-300 px-3 py-2.5 text-base sm:w-40 sm:px-2 sm:py-1.5 sm:text-sm" />
                <button
                    type="button"
                    disabled={selected.length === 0 || !bulkMasking || !bulkNonMasking}
                    onClick={() =>
                        router.post('/admin/tariffs/bulk-update', {
                            ids: selected,
                            masking_rate_paisa: Number(bulkMasking),
                            non_masking_rate_paisa: Number(bulkNonMasking),
                        })
                    }
                    className={buttonClass}
                >
                    Apply to Selected
                </button>
                <button type="button" onClick={() => setSelected(users.data.map((u) => u.id))} className="text-sm underline">Select All</button>
                <button type="button" onClick={() => setSelected([])} className="text-sm underline">Clear</button>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1080px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">Account / User</th>
                            <th className="px-4 py-2">Role / Type</th>
                            <th className="px-4 py-2">Parent Reseller</th>
                            <th className="px-4 py-2">Non-Masking Tariff</th>
                            <th className="px-4 py-2">Masking Tariff</th>
                            <th className="px-4 py-2">Wallet Balance</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {users.data.map((u, i) => (
                            <tr key={u.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(u.id)} onChange={() => toggle(u.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    <Link href={`/admin/users/${u.id}`} className="text-[#4876FF] underline">{u.name}</Link>
                                    <br /><span className="block max-w-56 break-all text-slate-500">@{u.username ?? u.email}</span>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{u.role}</td>
                                <td className="px-4 py-2">{parentName(u.parent_id)}</td>
                                <td className="px-4 py-2 whitespace-nowrap" colSpan={2}>
                                    <Form action={`/admin/users/${u.id}/tariff`} method="put" className="flex flex-nowrap items-center gap-2 whitespace-nowrap">
                                        {({ errors, processing }) => (
                                            <>
                                                <span className="text-slate-500">NM {taka(u.non_masking_rate_paisa ?? 0)}</span>
                                                <input
                                                    name="non_masking_rate_paisa" type="number" min="0" max="10000" required
                                                    defaultValue={u.non_masking_rate_paisa ?? 0}
                                                    className="w-24 rounded border border-slate-300 px-2 py-1"
                                                />
                                                <span className="text-slate-500">M {taka(u.masking_rate_paisa ?? 0)}</span>
                                                <input
                                                    name="masking_rate_paisa" type="number" min="0" max="10000" required
                                                    defaultValue={u.masking_rate_paisa ?? 0}
                                                    className="w-24 rounded border border-slate-300 px-2 py-1"
                                                />
                                                <button type="submit" disabled={processing} className="rounded bg-[#4876FF] px-2.5 py-1 text-xs font-medium text-white hover:bg-[#3560e0] disabled:opacity-50">Set Tariff</button>
                                                {errors.masking_rate_paisa && (
                                                    <span className="text-sm text-red-600">{errors.masking_rate_paisa}</span>
                                                )}
                                            </>
                                        )}
                                    </Form>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{taka(u.balance_paisa)}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${(u.status ?? 'active') === 'active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{u.status ?? 'active'}</span></td>
                                <td className="px-4 py-2">
                                    <Link href={`/admin/users/${u.id}/edit`} className="text-[#4876FF] underline">Edit</Link>
                                </td>
                            </tr>
                        ))}
                        {users.data.length === 0 && (
                            <tr><td colSpan={10} className="px-4 py-6 text-center text-slate-500">No accounts found matching your criteria.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={users.prev_page_url} next={users.next_page_url} />
        </Layout>
    );
}
