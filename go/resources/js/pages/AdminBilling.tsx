import { Form } from '@inertiajs/react';
import Layout, { Pagination } from '../components/Layout';
import type { Paginator, PlanSubscribe, Recharge } from '../types';

export default function AdminBilling({ recharges, subscribes }: {
    recharges: Paginator<Recharge>; subscribes: Paginator<PlanSubscribe>;
}) {
    return (
        <Layout title="Admin — Billing">
            <h2 className="mb-3 font-semibold">Recharge অনুরোধ</h2>
            <div className="mb-6 overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50"><tr><th className="px-4 py-2">Invoice</th><th className="px-4 py-2">Customer</th><th className="px-4 py-2">Amount</th><th className="px-4 py-2">Status</th><th className="px-4 py-2"></th></tr></thead>
                    <tbody>
                        {recharges.data.map((r) => (
                            <tr key={r.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{r.invoice_no}</td><td className="px-4 py-2">{r.user?.name ?? ''}</td>
                                <td className="px-4 py-2">৳{(r.amount_paisa / 100).toFixed(2)}</td><td className="px-4 py-2">{r.status}</td>
                                <td className="px-4 py-2"><div className="flex gap-3">
                                    <Form action={`/admin/billing/recharges/${r.id}/approve`} method="post"><button className="text-emerald-700 underline">Approve</button></Form>
                                    <Form action={`/admin/billing/recharges/${r.id}/reject`} method="post"><button className="text-red-600 underline">Reject</button></Form>
                                </div></td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={recharges.prev_page_url} next={recharges.next_page_url} />
            <h2 className="mb-3 font-semibold">Plan অনুরোধ</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50"><tr><th className="px-4 py-2">Plan</th><th className="px-4 py-2">Customer</th><th className="px-4 py-2">Price</th><th className="px-4 py-2">Status</th><th className="px-4 py-2"></th></tr></thead>
                    <tbody>
                        {subscribes.data.map((s) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{s.plan?.title ?? ''}</td><td className="px-4 py-2">{s.user?.name ?? ''}</td>
                                <td className="px-4 py-2">৳{(s.price_paisa / 100).toFixed(2)}</td><td className="px-4 py-2">{s.status}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/admin/billing/subscribes/${s.id}/approve`} method="post"><button className="text-emerald-700 underline">Approve</button></Form>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={subscribes.prev_page_url} next={subscribes.next_page_url} />
        </Layout>
    );
}
