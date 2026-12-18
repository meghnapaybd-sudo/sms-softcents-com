import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, Plan, PlanSubscribe, Recharge } from '../types';

export default function Billing({ plans, recharges, subscribes, balance_paisa }: {
    plans: Plan[]; recharges: Paginator<Recharge>; subscribes: PlanSubscribe[]; balance_paisa: number;
}) {
    return (
        <Layout title="Billing">
            <p className="mb-4 text-sm text-slate-600">Balance: <strong>৳{(balance_paisa / 100).toFixed(2)}</strong></p>
            <h2 className="mb-3 font-semibold">Plans</h2>
            <div className="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                {plans.map((p) => (
                    <div key={p.id} className={cardClass}>
                        <h3 className="font-semibold">{p.title}</h3>
                        <p className="text-2xl font-bold">৳{(p.price_paisa / 100).toLocaleString()}</p>
                        <p className="text-sm text-slate-600">Masking ৳{(p.masking_rate_paisa / 100).toFixed(2)} · Non-masking ৳{(p.non_masking_rate_paisa / 100).toFixed(2)}</p>
                        <p className="mb-3 text-sm text-slate-600">{p.duration}</p>
                        <Form action={`/billing/plans/${p.id}/subscribe`} method="post">
                            <button type="submit" className={buttonClass}>Plan নিন</button>
                        </Form>
                    </div>
                ))}
                {plans.length === 0 && <p className="text-slate-500">কোনো plan নেই।</p>}
            </div>
            <div className={`${cardClass} mb-8 max-w-md`}>
                <h2 className="mb-3 font-semibold">Manual Recharge অনুরোধ</h2>
                <Form action="/billing/recharge" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="amount_paisa" type="number" min="100" required placeholder="Amount (paisa, যেমন 50000 = ৳500)" className={inputClass} />
                            {errors.amount_paisa && <span className="text-sm text-red-600">{errors.amount_paisa}</span>}
                            <input name="manual_data" placeholder="Payment তথ্য (bKash TrxID ইত্যাদি)" className={inputClass} />
                            <button type="submit" disabled={processing} className={buttonClass}>অনুরোধ পাঠান</button>
                        </>
                    )}
                </Form>
            </div>
            <h2 className="mb-3 font-semibold">আমার Recharge</h2>
            <div className="mb-6 overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50"><tr><th className="px-4 py-2">Invoice</th><th className="px-4 py-2">Amount</th><th className="px-4 py-2">Status</th></tr></thead>
                    <tbody>
                        {recharges.data.map((r) => (
                            <tr key={r.id} className="border-b border-slate-100"><td className="px-4 py-2">{r.invoice_no}</td><td className="px-4 py-2">৳{(r.amount_paisa / 100).toFixed(2)}</td><td className="px-4 py-2">{r.status}</td></tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={recharges.prev_page_url} next={recharges.next_page_url} />
            <h2 className="mb-3 font-semibold">আমার Plan</h2>
            <ul className="text-sm">
                {subscribes.map((s) => <li key={s.id}>{s.plan?.title ?? 'Plan'} — ৳{(s.price_paisa / 100).toFixed(2)} — {s.status}</li>)}
            </ul>
        </Layout>
    );
}
