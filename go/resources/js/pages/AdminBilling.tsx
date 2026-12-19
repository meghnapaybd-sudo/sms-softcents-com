import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { Paginator, PlanSubscribe, Recharge } from '../types';

interface Props {
    recharges: Paginator<Recharge>;
    subscribes: Paginator<PlanSubscribe>;
    search?: string;
    status?: string;
    gateway_names?: Record<string, string>;
}

export default function AdminBilling({ recharges, subscribes, search, status, gateway_names }: Props) {
    const gatewayName = (id?: number | null) =>
        id ? (gateway_names?.[String(id)] ?? `#${id}`) : 'Manual / Admin';
    return (
        <Layout title="Subscription Orders">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Form action="/admin/billing" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search ?? ''} placeholder="Search" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <select name="status" defaultValue={status ?? ''} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Status</option>
                        <option value="pending">Pending</option>
                        <option value="approved">Approved</option>
                        <option value="rejected">Canceled</option>
                    </select>
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <Link href="/admin/users" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">
                    + Recharge Reseller / User
                </Link>
            </div>

            <h2 id="recharges" className="mb-3 font-semibold">Recharges List</h2>
            <div className="mb-6 overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1080px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">User</th>
                            <th className="px-4 py-2">Invoice No.</th>
                            <th className="px-4 py-2">Payment Gateway</th>
                            <th className="px-4 py-2">Recharge Time</th>
                            <th className="px-4 py-2">Amount</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {recharges.data.map((r, i) => (
                            <tr key={r.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    {r.user ? (
                                        <Link href={`/admin/users/${r.user.id}`} className="text-[#4876FF] underline">
                                            {r.user.name}
                                        </Link>
                                    ) : (
                                        '—'
                                    )}
                                    <span className="block max-w-56 break-all text-xs text-slate-400">{r.user?.email}</span>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap">{r.invoice_no}</td>
                                <td className="px-4 py-2">{gatewayName(r.gateway_id)}</td>
                                <td className="px-4 py-2">{String(r.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2">৳{(r.amount_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(r.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(r.status).toLowerCase() === 'pending' || String(r.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{r.status}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Link href={`/admin/billing/recharges/${r.id}`} className="text-[#4876FF] underline">View</Link>
                                        <a href={`/admin/billing/recharges/${r.id}/print`} target="_blank" rel="noreferrer" className="text-[#4876FF] underline">Print Invoice</a>
                                        {r.status === 'pending' && (
                                            <>
                                                <Form action={`/admin/billing/recharges/${r.id}/approve`} method="post">
                                                    <button className="text-[#4876FF] underline">Approve</button>
                                                </Form>
                                                <Form action={`/admin/billing/recharges/${r.id}/reject`} method="post">
                                                    <button className="text-red-600 underline">Cancel</button>
                                                </Form>
                                            </>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {recharges.data.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-center text-slate-500">No recharges found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={recharges.prev_page_url} next={recharges.next_page_url} />

            <h2 id="subscribers" className="mb-3 mt-6 font-semibold">Subscribers List</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1080px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Invoice No.</th>
                            <th className="px-4 py-2">User</th>
                            <th className="px-4 py-2">Plan name</th>
                            <th className="px-4 py-2">Payment Method</th>
                            <th className="px-4 py-2">Price</th>
                            <th className="px-4 py-2">Total SMS</th>
                            <th className="px-4 py-2">Will Expire</th>
                            <th className="px-4 py-2">Subscribe At</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {subscribes.data.map((s, i) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{s.invoice_no ?? '—'}</td>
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
                                <td className="px-4 py-2">{s.plan?.title ?? '—'}</td>
                                <td className="px-4 py-2">{gatewayName(s.gateway_id)}</td>
                                <td className="px-4 py-2">৳{(s.price_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2">{s.total_sms ?? s.plan?.total_sms ?? '—'}</td>
                                <td className="px-4 py-2">{s.will_expire ?? '—'}</td>
                                <td className="px-4 py-2">{String(s.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(s.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(s.status).toLowerCase() === 'pending' || String(s.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{s.status}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Link href={`/admin/billing/subscribers/${s.id}`} className="text-[#4876FF] underline">View</Link>
                                        <a href={`/admin/billing/subscribers/${s.id}/print`} target="_blank" rel="noreferrer" className="text-[#4876FF] underline">Print Invoice</a>
                                        {s.status === 'pending' && (
                                            <Form action={`/admin/billing/subscribes/${s.id}/approve`} method="post">
                                                <button className="text-[#4876FF] underline">Approve</button>
                                            </Form>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {subscribes.data.length === 0 && (
                            <tr><td colSpan={11} className="px-4 py-6 text-center text-slate-500">No subscribers found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={subscribes.prev_page_url} next={subscribes.next_page_url} />
        </Layout>
    );
}
