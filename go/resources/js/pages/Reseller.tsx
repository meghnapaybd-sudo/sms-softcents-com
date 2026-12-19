import { Form } from '@inertiajs/react';
import Layout, { Pagination, cardClass, inputClass } from '../components/Layout';
import { Badge, PageHead, PageInfo, greenButtonClass, outlineBtn } from '../components/ResellerChild';
import type { Paginator, User } from '../types';

export default function Reseller({ children, role, balance_paisa }: {
    children: Paginator<User>; role: string; balance_paisa: number;
}) {
    return (
        <Layout title="Reseller Panel">
            <p className="mb-4 flex flex-wrap items-center gap-2 text-sm text-slate-600"><Badge tone="blue">{role.toUpperCase()}</Badge> Balance: <strong>৳{(balance_paisa / 100).toFixed(2)}</strong></p>
            <div className={`${cardClass} mb-8 max-w-xl`}>
                <PageHead icon="users" title="Create New User" />
                <Form action="/reseller/children" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required placeholder="Full Name" className={inputClass} />
                            <input name="email" type="email" required placeholder="Email" className={inputClass} />
                            {errors.email && <span className="text-sm text-red-600">{errors.email}</span>}
                            <input name="phone" placeholder="Phone" className={inputClass} />
                            <input name="password" type="password" required placeholder="Password" className={inputClass} />
                            <select name="role" className={inputClass} defaultValue="customer">
                                <option value="customer">Customer</option>
                                <option value="ssp">SSP (Sub-Reseller)</option>
                                <option value="sp">SP (Reseller)</option>
                            </select>
                            {errors.role && <span className="text-sm text-red-600">{errors.role}</span>}
                            <div className="flex flex-wrap gap-2">
                                <input name="masking_rate_paisa" type="number" min="0" placeholder="Masking rate (paisa)" className={inputClass} />
                                <input name="non_masking_rate_paisa" type="number" min="0" placeholder="Non-masking rate (paisa)" className={inputClass} />
                            </div>
                            <button type="submit" disabled={processing} className={greenButtonClass}>Create User</button>
                        </>
                    )}
                </Form>
            </div>
            <div className={cardClass}>
                <PageHead icon="users" title="Downline Users" />
                <div className="overflow-x-auto rounded-lg border border-slate-200">
                <table className="w-full min-w-[820px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr><th className="px-4 py-2 whitespace-nowrap">User</th><th className="px-4 py-2 whitespace-nowrap">Role</th><th className="px-4 py-2 whitespace-nowrap">Balance</th><th className="px-4 py-2 whitespace-nowrap">Rate (mask/non)</th><th className="px-4 py-2 whitespace-nowrap">Recharge (paisa)</th><th className="px-4 py-2 whitespace-nowrap">Login as</th></tr>
                    </thead>
                    <tbody>
                        {children.data.map((c) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">{c.name}<br /><span className="text-slate-500">{c.email}</span></td>
                                <td className="px-4 py-2"><Badge tone={c.role === 'ssp' ? 'amber' : 'blue'}>{c.role}</Badge></td>
                                <td className="px-4 py-2">৳{(c.balance_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2 whitespace-nowrap">M ৳{((c.masking_rate_paisa ?? 0) / 100).toFixed(2)} · NM ৳{((c.non_masking_rate_paisa ?? 0) / 100).toFixed(2)}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/reseller/children/${c.id}/recharge`} method="post" className="flex flex-wrap gap-2">
                                        <input name="amount_paisa" type="number" min="100" required placeholder="10000" className="w-24 rounded border border-slate-300 px-2 py-1" />
                                        <select name="type" className="rounded border border-slate-300 px-2 py-1" defaultValue="add">
                                            <option value="add">Add</option><option value="deduct">Deduct</option>
                                        </select>
                                        <button type="submit" className={`${outlineBtn} border-emerald-600 text-emerald-700`}>Balance</button>
                                    </Form>
                                </td>
                                <td className="px-4 py-2">
                                    <Form action={`/reseller/children/${c.id}/login-as`} method="post">
                                        <button type="submit" className={`${outlineBtn} border-[#4876FF] bg-[#4876FF] text-white`}>Login As</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {children.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">No downline users found.</span></td></tr>
                        )}
                    </tbody>
                </table>
                </div>
                <PageInfo page={children} />
                <Pagination prev={children.prev_page_url} next={children.next_page_url} />
            </div>
        </Layout>
    );
}
