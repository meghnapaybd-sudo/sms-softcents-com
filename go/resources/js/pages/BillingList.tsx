import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, PlanSubscribe, Recharge } from '../types';
import { taka } from '../types';

interface Props {
    admin?: boolean;
    recharges?: Paginator<Recharge>;
    subscribers?: Paginator<PlanSubscribe>;
    search?: string;
    status?: string;
    from?: string;
    to?: string;
    gateway_names?: Record<string, string>;
}

export default function BillingList({ admin, recharges, subscribers, search, status, from, to, gateway_names = {} }: Props) {
    const isRecharge = recharges !== undefined;
    const base = admin
        ? (isRecharge ? '/admin/billing/recharges' : '/admin/billing/subscribers')
        : (isRecharge ? '/billing/recharges' : '/billing/subscribers');
    const rows = isRecharge ? recharges.data : (subscribers?.data ?? []);
    const paginator = isRecharge ? recharges : subscribers;
    const offset = paginator ? (paginator.current_page - 1) * paginator.per_page : 0;
    const gatewayOf = (r: Recharge | PlanSubscribe) =>
        (r.gateway_id ? gateway_names[r.gateway_id] : undefined) ?? r.payment_method ?? 'Manual';

    return (
        <Layout title={isRecharge ? 'Recharges List' : 'Subscribers Plans List'}>
            <Form action={`${base}/filter`} method="post" className={`${cardClass} mb-4 flex flex-wrap items-end gap-2`}>
                <input name="search" defaultValue={search ?? ''} placeholder="Search by invoice, name or email" className={`${inputClass} min-w-48 flex-1`} />
                <select name="status" defaultValue={status ?? ''} className={`${inputClass} sm:w-40`}>
                    <option value="">All statuses</option>
                    <option value="pending">Pending</option>
                    <option value="approved">Approved</option>
                    <option value="rejected">Rejected</option>
                    <option value="canceled">Canceled</option>
                </select>
                <input name="from" type="date" defaultValue={from ?? ''} className={`${inputClass} sm:w-44`} aria-label="From date" />
                <input name="to" type="date" defaultValue={to ?? ''} className={`${inputClass} sm:w-44`} aria-label="To date" />
                <button type="submit" className={buttonClass}>Filter</button>
            </Form>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        {isRecharge ? (
                            <tr>
                                <th className="px-4 py-2">SL</th><th className="px-4 py-2">Invoice No</th>
                                {admin && <th className="px-4 py-2">Customer</th>}
                                <th className="px-4 py-2">Payment Gateway</th><th className="px-4 py-2">Recharge Time</th>
                                <th className="px-4 py-2">Amount</th><th className="px-4 py-2">Status</th><th className="px-4 py-2">Action</th>
                            </tr>
                        ) : (
                            <tr>
                                <th className="px-4 py-2">SL</th><th className="px-4 py-2">Invoice No</th>
                                {admin && <th className="px-4 py-2">Customer</th>}
                                <th className="px-4 py-2">Plan Name</th><th className="px-4 py-2">Payment Method</th>
                                <th className="px-4 py-2">Price</th><th className="px-4 py-2">Total SMS</th>
                                <th className="px-4 py-2">Will Expire</th><th className="px-4 py-2">Subscribe At</th>
                                <th className="px-4 py-2">Status</th><th className="px-4 py-2">Action</th>
                            </tr>
                        )}
                    </thead>
                    <tbody>
                        {rows.map((row, i) => (
                            <tr key={row.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{offset + i + 1}</td>
                                <td className="px-4 py-2">{row.invoice_no ?? '—'}</td>
                                {admin && <td className="px-4 py-2">{row.user?.name ?? ''}</td>}
                                {isRecharge ? (
                                    <>
                                        <td className="px-4 py-2">{gatewayOf(row as Recharge)}</td>
                                        <td className="px-4 py-2">{new Date(row.created_at).toLocaleString()}</td>
                                        <td className="px-4 py-2">{taka((row as Recharge).amount_paisa)}</td>
                                    </>
                                ) : (
                                    <>
                                        <td className="px-4 py-2">{(row as PlanSubscribe).plan?.title ?? '—'}</td>
                                        <td className="px-4 py-2">{gatewayOf(row as PlanSubscribe)}</td>
                                        <td className="px-4 py-2">{taka((row as PlanSubscribe).price_paisa)}</td>
                                        <td className="px-4 py-2">{(row as PlanSubscribe).total_sms ?? '—'}</td>
                                        <td className="px-4 py-2">{(row as PlanSubscribe).will_expire ? new Date((row as PlanSubscribe).will_expire!).toLocaleDateString() : '—'}</td>
                                        <td className="px-4 py-2">{new Date(row.created_at).toLocaleString()}</td>
                                    </>
                                )}
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${row.status === 'approved' || row.status === 'completed' || row.status === 'delivered' || row.status === 'sent' || row.status === 'active' ? 'bg-emerald-100 text-emerald-800' : row.status === 'rejected' || row.status === 'failed' || row.status === 'cancelled' || row.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{row.status}</span></td>
                                <td className="px-4 py-2">
                                    <span className="flex flex-wrap gap-3">
                                        <Link href={`${base}/${row.id}`} className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">View →</Link>
                                        <a href={`${base}/${row.id}/print`} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">⎙ Print</a>
                                    </span>
                                </td>
                            </tr>
                        ))}
                        {rows.length === 0 && (
                            <tr><td colSpan={10} className="px-4 py-6 text-center text-slate-500">Nothing found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            {paginator && <Pagination prev={paginator.prev_page_url} next={paginator.next_page_url} />}
        </Layout>
    );
}
