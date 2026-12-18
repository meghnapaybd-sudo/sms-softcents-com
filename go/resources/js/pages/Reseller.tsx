import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, User } from '../types';

export default function Reseller({ children, role, balance_paisa }: {
    children: Paginator<User>; role: string; balance_paisa: number;
}) {
    return (
        <Layout title="Reseller Panel">
            <p className="mb-4 text-sm text-slate-600">Role: <strong>{role}</strong> · Balance: <strong>৳{(balance_paisa / 100).toFixed(2)}</strong></p>
            <div className={`${cardClass} mb-8 max-w-xl`}>
                <h2 className="mb-3 font-semibold">নতুন User তৈরি করুন</h2>
                <Form action="/reseller/children" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required placeholder="নাম" className={inputClass} />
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
                            <div className="flex gap-2">
                                <input name="masking_rate_paisa" type="number" min="0" placeholder="Masking rate (paisa)" className={inputClass} />
                                <input name="non_masking_rate_paisa" type="number" min="0" placeholder="Non-masking rate (paisa)" className={inputClass} />
                            </div>
                            <button type="submit" disabled={processing} className={buttonClass}>তৈরি করুন</button>
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr><th className="px-4 py-2">User</th><th className="px-4 py-2">Role</th><th className="px-4 py-2">Balance</th><th className="px-4 py-2">Rate (mask/non)</th><th className="px-4 py-2">Recharge (paisa)</th><th className="px-4 py-2">Login as</th></tr>
                    </thead>
                    <tbody>
                        {children.data.map((c) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">{c.name}<br /><span className="text-slate-500">{c.email}</span></td>
                                <td className="px-4 py-2">{c.role}</td>
                                <td className="px-4 py-2">৳{(c.balance_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2">{c.masking_rate_paisa ?? 0}/{c.non_masking_rate_paisa ?? 0}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/reseller/children/${c.id}/recharge`} method="post" className="flex gap-2">
                                        <input name="amount_paisa" type="number" min="100" required placeholder="10000" className="w-24 rounded border border-slate-300 px-2 py-1" />
                                        <select name="type" className="rounded border border-slate-300 px-2 py-1" defaultValue="add">
                                            <option value="add">Add</option><option value="deduct">Deduct</option>
                                        </select>
                                        <button type="submit" className="text-emerald-700 underline">Send</button>
                                    </Form>
                                </td>
                                <td className="px-4 py-2">
                                    <Form action={`/reseller/children/${c.id}/login-as`} method="post">
                                        <button type="submit" className="text-amber-700 underline">Login as</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {children.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">কোনো downline user নেই।</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={children.prev_page_url} next={children.next_page_url} />
        </Layout>
    );
}
