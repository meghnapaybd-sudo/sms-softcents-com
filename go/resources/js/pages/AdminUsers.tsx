import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, Plan, User } from '../types';
import { taka } from '../types';

interface Props {
    users: Paginator<User>;
    search: string;
    role: string;
    status: string;
    from?: string;
    to?: string;
    low_balance?: string;
    parents?: User[];
    plans?: Plan[];
}

export default function AdminUsers({ users, search, role, status, from, to, low_balance, parents, plans }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const [modal, setModal] = useState<'recharge' | 'tariff' | 'plan' | null>(null);
    const [targetId, setTargetId] = useState<number>(0);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
    const parentName = (id?: number | null) =>
        id ? (parents?.find((p) => p.id === id)?.name ?? `#${id}`) : '—';
    const target = users.data.find((u) => u.id === targetId);
    const heading =
        role === 'sp'
            ? 'Resellers (SP)'
            : role === 'ssp'
              ? 'Sub Resellers (SSP)'
              : role === 'admin' || role === 'superadmin'
                ? 'Manage Staffs'
                : 'Manage Customers';
    const createHref =
        role === 'sp'
            ? '/admin/users/create?users=sp'
            : role === 'ssp'
              ? '/admin/users/create?users=ssp'
              : role === 'admin' || role === 'superadmin'
                ? '/admin/users/create?users=admin'
                : '/admin/users/create?users=user';
    const createLabel =
        role === 'sp'
            ? 'Create Reseller (SP)'
            : role === 'ssp'
              ? 'Create Sub Reseller (SSP)'
              : role === 'admin' || role === 'superadmin'
                ? 'Create Staff'
                : 'Create Customer';
    return (
        <Layout title={heading}>
            <div className="mb-4 flex flex-col gap-3 rounded-lg bg-[#4876FF] px-4 py-3 text-white sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
                <span className="font-semibold">
                    {heading} <span className="ml-2 rounded-full bg-white/20 px-2 py-0.5 text-xs">{users.total ?? users.data.length}</span>
                </span>
                <Link href={createHref} className="rounded bg-green-600 px-3 py-2.5 text-center text-sm font-medium text-white sm:py-1.5">
                    + {createLabel}
                </Link>
            </div>
            <div className="mobile-action-grid mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/users/create?users=sp" className="text-[#4876FF] underline">Create Reseller (SP)</Link>
                <Link href="/admin/users/create?users=ssp" className="text-[#4876FF] underline">Create Sub Reseller (SSP)</Link>
                <Link href="/admin/users/create?users=user" className="text-[#4876FF] underline">Create Customer</Link>
                <Link href="/admin/users/create?users=admin" className="text-[#4876FF] underline">Create Staff</Link>
                <Link href="/admin/tariffs" className="text-[#4876FF] underline">Tariff Management</Link>
                <button type="button" onClick={() => setModal('recharge')} className="text-[#4876FF] underline">
                    Recharge Reseller / User
                </button>
                <button type="button" onClick={() => setModal('plan')} className="text-[#4876FF] underline">
                    Assign Plan
                </button>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => {
                        if (confirm(`Delete ${selected.length} selected user(s)?`)) {
                            router.post('/admin/users/delete-all', { ids: selected });
                        }
                    }}
                    className="text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            {modal && (
                <div className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/40 p-4"><div className={`${cardClass} w-full max-w-2xl`}>
                    <h2 className="mb-3 font-semibold">
                        {modal === 'recharge'
                            ? 'Recharge / Adjust Balance'
                            : modal === 'tariff'
                              ? 'Set Customer Tariff (SMS Rates)'
                              : 'Assign Subscription Plan'}
                    </h2>
                    {modal === 'recharge' && (
                        <Form action="/admin/users/recharge" method="post" className="space-y-3">
                            {({ errors, processing }) => (
                                <>
                                    <label className="block text-sm">Target Account *
                                        <select name="user_id" required defaultValue={targetId || ''} className={inputClass}>
                                            <option value="">-- Select Reseller or Customer --</option>
                                            {users.data.map((u) => (
                                                <option key={u.id} value={u.id}>{u.name} (@{u.username ?? u.email}) [{u.role}] - Balance: {taka(u.balance_paisa)}</option>
                                            ))}
                                        </select>
                                    </label>
                                    <div className="flex gap-4 text-sm">
                                        <label><input type="radio" name="type" value="add" defaultChecked /> Add Balance (Credit)</label>
                                        <label><input type="radio" name="type" value="deduct" /> Deduct Balance (Debit)</label>
                                    </div>
                                    <label className="block text-sm">Amount (paisa) *
                                        <input name="amount_paisa" type="number" min="100" required placeholder="0.00" className={inputClass} />
                                    </label>
                                    <label className="block text-sm">Payment Method / Source
                                        <select name="payment_method" className={inputClass}>
                                            {['Cash / Handover', 'Bank Transfer', 'bKash', 'Nagad', 'Rocket', 'System Adjustment', 'Other'].map((m) => (
                                                <option key={m} value={m}>{m}</option>
                                            ))}
                                        </select>
                                    </label>
                                    <label className="block text-sm">Transaction ID / TrxID (Optional)
                                        <input name="transaction_id" placeholder="e.g. TRX123456789" className={inputClass} />
                                    </label>
                                    <label className="block text-sm">Admin Note / Remarks (Optional)
                                        <textarea name="notes" rows={2} placeholder="e.g. Reseller balance top-up by Admin" className={inputClass} />
                                    </label>
                                    {Object.values(errors).map((e) => (
                                        <span key={e} className="block text-sm text-red-600">{e}</span>
                                    ))}
                                    <div className="flex gap-3">
                                        <button type="submit" disabled={processing} className={buttonClass}>Confirm Recharge</button>
                                        <button type="button" onClick={() => setModal(null)} className="text-sm underline">Cancel</button>
                                    </div>
                                </>
                            )}
                        </Form>
                    )}
                    {modal === 'tariff' && target && (
                        <Form action={`/admin/users/${target.id}/tariff`} method="put" className="space-y-3">
                            {({ processing }) => (
                                <>
                                    <p className="text-sm">{target.name} (@{target.username ?? target.email})</p>
                                    <label className="block text-sm">Non-Masking Rate (paisa / SMS) *
                                        <input name="non_masking_rate_paisa" type="number" min="0" required defaultValue={target.non_masking_rate_paisa ?? 0} className={inputClass} />
                                    </label>
                                    <label className="block text-sm">Masking Rate (paisa / SMS) *
                                        <input name="masking_rate_paisa" type="number" min="0" required defaultValue={target.masking_rate_paisa ?? 0} className={inputClass} />
                                    </label>
                                    <div className="flex gap-3">
                                        <button type="submit" disabled={processing} className={buttonClass}>Save Tariff Rates</button>
                                        <button type="button" onClick={() => setModal(null)} className="text-sm underline">Cancel</button>
                                    </div>
                                </>
                            )}
                        </Form>
                    )}
                    {modal === 'plan' && (
                        <Form action="/admin/users/assign-plan" method="post" className="space-y-3">
                            {({ errors, processing }) => (
                                <>
                                    <label className="block text-sm">Target Customer *
                                        <select name="user_id" required defaultValue={targetId || ''} className={inputClass}>
                                            <option value="">-- Select Customer --</option>
                                            {users.data.map((u) => (
                                                <option key={u.id} value={u.id}>{u.name} (@{u.username ?? u.email}) [{u.role}]</option>
                                            ))}
                                        </select>
                                    </label>
                                    <label className="block text-sm">Select Package / Plan *
                                        <select name="plan_id" required defaultValue="" className={inputClass}>
                                            <option value="">-- Choose a Plan --</option>
                                            {(plans ?? []).map((p) => (
                                                <option key={p.id} value={p.id}>{p.title} (৳{(p.price_paisa / 100).toFixed(2)} - {p.total_sms} SMS - {p.duration})</option>
                                            ))}
                                        </select>
                                    </label>
                                    <label className="block text-sm">Validity Days
                                        <input name="duration_days" type="number" min="0" placeholder="Leave blank to use plan default duration" className={inputClass} />
                                    </label>
                                    <label className="block text-sm">Update Customer SMS Rates (Masking &amp; Non-Masking) from Plan
                                        <select name="update_rates" defaultValue="true" className={inputClass}>
                                            <option value="true">Yes</option>
                                            <option value="false">No</option>
                                        </select>
                                    </label>
                                    <label className="block text-sm">Credit Plan Price to Customer Account Balance
                                        <select name="add_balance" defaultValue="true" className={inputClass}>
                                            <option value="true">Yes</option>
                                            <option value="false">No</option>
                                        </select>
                                    </label>
                                    <label className="block text-sm">Admin Note
                                        <input name="notes" placeholder="Optional note for subscription record" className={inputClass} />
                                    </label>
                                    {Object.values(errors).map((e) => (
                                        <span key={e} className="block text-sm text-red-600">{e}</span>
                                    ))}
                                    <div className="flex gap-3">
                                        <button type="submit" disabled={processing} className={buttonClass}>Assign Plan Now</button>
                                        <button type="button" onClick={() => setModal(null)} className="text-sm underline">Cancel</button>
                                    </div>
                                </>
                            )}
                        </Form>
                    )}
                </div></div>
            )}

            <Form action="/admin/users/filter" method="post" className="mb-4 flex flex-wrap items-center gap-2">
                <input name="search" defaultValue={search} placeholder="Search by name, username, email, or phone..." className={`${inputClass} min-w-64 flex-1 sm:max-w-md`} />
                <select name="role" defaultValue={role} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Roles</option>
                    <option value="superadmin">Superadmin</option>
                    <option value="admin">Admin</option>
                    <option value="sp">SP</option>
                    <option value="ssp">SSP</option>
                    <option value="customer">Customer</option>
                </select>
                <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                    <option value="">All Status</option>
                    <option value="active">Active</option>
                    <option value="suspend">Suspend</option>
                    <option value="pending">Pending</option>
                </select>
                <label className="flex items-center gap-2 text-sm">
                    <input type="checkbox" name="low_balance" value="1" defaultChecked={low_balance === '1'} /> Low balance
                </label>
                <input name="from" type="date" defaultValue={from ?? ''} className={`${inputClass} sm:w-auto`} />
                <input name="to" type="date" defaultValue={to ?? ''} className={`${inputClass} sm:w-auto`} />
                <button type="submit" className={buttonClass}>Search</button>
            </Form>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1180px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Image</th>
                            <th className="px-4 py-2">Name / Username</th>
                            <th className="px-4 py-2">Phone</th>
                            <th className="px-4 py-2">E-mail</th>
                            <th className="px-4 py-2">Reseller</th>
                            <th className="px-4 py-2">Tariff / Rates</th>
                            <th className="px-4 py-2">Balance</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {users.data.map((u, i) => (
                            <tr key={u.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(u.id)} onChange={() => toggle(u.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    {u.image ? <img src={u.image} alt="" className="h-8 w-8 rounded-full object-cover" /> : '—'}
                                </td>
                                <td className="px-4 py-2">
                                    {u.name}
                                    <span className="block text-xs text-slate-400">@{u.username ?? '—'} · {u.role}</span>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{u.phone ?? '—'}</td>
                                <td className="max-w-56 px-4 py-2 break-all">{u.email}</td>
                                <td className="px-4 py-2">{parentName(u.parent_id)}</td>
                                <td className="px-4 py-2">
                                    <span className="block whitespace-nowrap">NM: {taka(u.non_masking_rate_paisa ?? 0)}</span><span className="block whitespace-nowrap">M: {taka(u.masking_rate_paisa ?? 0)}</span>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{taka(u.balance_paisa)}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(u.created_at ?? '').slice(0, 16).replace('T', ' ') || '—'}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${(u.status ?? 'active') === 'active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{u.status ?? 'active'}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap items-center gap-2 whitespace-nowrap">
                                        {u.role !== 'admin' && u.role !== 'superadmin' && (
                                            <>
                                                <button type="button" title="Recharge / Adjust Balance" onClick={() => { setTargetId(u.id); setModal('recharge'); }} className="inline-flex items-center gap-1 rounded border border-green-600 px-2 py-1 text-xs font-medium text-green-700 hover:bg-green-50">
                                                    <svg viewBox="0 0 24 24" className="h-3.5 w-3.5" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 12V7H5a2 2 0 0 1 0-4h14v4"/><path d="M3 5v14a2 2 0 0 0 2 2h16v-5"/><path d="M18 12a2 2 0 0 0 0 4h4v-4Z"/></svg>
                                                    Recharge
                                                </button>
                                                <button type="button" title="Set User Tariff (SMS Rates)" onClick={() => { setTargetId(u.id); setModal('tariff'); }} className="inline-flex items-center gap-1 rounded border border-cyan-600 px-2 py-1 text-xs font-medium text-cyan-700 hover:bg-cyan-50">
                                                    <svg viewBox="0 0 24 24" className="h-3.5 w-3.5" fill="none" stroke="currentColor" strokeWidth="2"><path d="M12 2H2v10l9.3 9.3a1 1 0 0 0 1.4 0l8.6-8.6a1 1 0 0 0 0-1.4Z"/><circle cx="7" cy="7" r="1.5"/></svg>
                                                    Tariff
                                                </button>
                                                <Form action={`/admin/users/${u.id}/login-as`} method="post">
                                                    <button type="submit" title={`Login As ${String(u.role).toUpperCase()}`} className="inline-flex items-center gap-1 rounded border border-[#4876FF] px-2 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                                                        <svg viewBox="0 0 24 24" className="h-3.5 w-3.5" fill="none" stroke="currentColor" strokeWidth="2"><path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"/><path d="m10 17 5-5-5-5"/><path d="M15 12H3"/></svg>
                                                        Login As
                                                    </button>
                                                </Form>
                                            </>
                                        )}
                                        <Link href={`/admin/users/${u.id}`} className="text-[#4876FF] underline">
                                            View Details
                                        </Link>
                                        <button type="button" onClick={() => { setTargetId(u.id); setModal('plan'); }} className="text-[#4876FF] underline">
                                            Assign Plan
                                        </button>
                                        <Link href={`/admin/users/${u.id}/edit`} className="text-[#4876FF] underline">
                                            Edit / Permission
                                        </Link>
                                        {u.role !== 'admin' && u.role !== 'superadmin' && (
                                            <>
                                                <Form action={`/admin/users/${u.id}/toggle-status`} method="post">
                                                    <button type="submit" className="text-[#4876FF] underline">
                                                        {u.status === 'active' ? 'Suspend' : 'Activate'}
                                                    </button>
                                                </Form>
                                                <Form action={`/admin/users/${u.id}`} method="delete" onBefore={() => confirm(`Delete ${u.email}? All data for this user will be deleted.`)}>
                                                    <button type="submit" className="text-red-600 underline">Delete</button>
                                                </Form>
                                            </>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {users.data.length === 0 && (
                            <tr><td colSpan={12} className="px-4 py-6 text-center text-slate-500">No users found</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={users.prev_page_url} next={users.next_page_url} />
        </Layout>
    );
}
