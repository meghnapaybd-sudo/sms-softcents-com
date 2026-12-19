import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { CurrencyInfo, Paginator, Plan, PlanSubscribe, Recharge } from '../types';
import { taka } from '../types';

const PAYMENT_METHODS: [string, string][] = [
    ['bkash', 'bKash'],
    ['rocket', 'Rocket'],
    ['nagad', 'Nagad'],
    ['upay', 'Upay'],
    ['bank', 'Bank'],
];

export default function Billing({ plans, recharges, subscribes, balance_paisa, currency, balance_display, plan_price_displays, gateway_names = {} }: {
    plans: Plan[]; recharges: Paginator<Recharge>; subscribes: PlanSubscribe[]; balance_paisa: number;
    currency?: CurrencyInfo; balance_display?: string; plan_price_displays?: Record<string, string>;
    gateway_names?: Record<string, string>;
}) {
    const [subscribePlan, setSubscribePlan] = useState<Plan | null>(null);
    const gatewayOf = (r: { gateway_id?: number | null; payment_method?: string | null }) =>
        (r.gateway_id ? gateway_names[r.gateway_id] : undefined) ?? r.payment_method ?? 'Manual';
    const rechargeOffset = (recharges.current_page - 1) * recharges.per_page;

    return (
        <Layout title="Billing">
            <p className="mb-4 inline-block rounded-full bg-blue-50 px-3 py-1 text-sm text-slate-700">Current Balance: <strong>{balance_display ?? taka(balance_paisa)}</strong>{currency && currency.code !== 'BDT' ? <span> ({currency.code}, actual balance {taka(balance_paisa)})</span> : null}</p>
            <h2 className="mb-3 font-semibold">Plans</h2>
            <div className="mb-8 grid grid-cols-2 gap-3 lg:grid-cols-4">
                {plans.map((p) => (
                    <div key={p.id} className={cardClass}>
                        <h3 className="font-semibold">{p.title}</h3>
                        <p className="text-2xl font-bold">{plan_price_displays?.[p.id] ?? `৳${(p.price_paisa / 100).toLocaleString()}`}</p>
                        <p className="text-sm text-slate-600">Masking {taka(p.masking_rate_paisa)} · Non-masking {taka(p.non_masking_rate_paisa)}</p>
                        <p className="text-sm text-slate-600">{p.total_sms} SMS · {p.duration}</p>
                        <button type="button" onClick={() => setSubscribePlan(p)} className={`${buttonClass} mt-3`}>
                            Subscribe
                        </button>
                    </div>
                ))}
                {plans.length === 0 && <p className="text-slate-500">No plan available.</p>}
            </div>

            <details className="mb-8">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Make Recharge (Manual)</summary>
                <div className="mt-3 max-w-md rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/billing/recharge" method="post" encType="multipart/form-data" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Recharge Amount (BDT)
                                <input name="amount_taka" type="number" min="1" step="0.01" required placeholder="e.g. 500" className={inputClass} />
                                {errors.amount_taka && <span className="text-red-600">{errors.amount_taka}</span>}
                            </label>
                            <label className="block text-sm">
                                Payment Method
                                <select name="payment_method" defaultValue="bkash" className={inputClass}>
                                    {PAYMENT_METHODS.map(([v, label]) => (
                                        <option key={v} value={v}>{label}</option>
                                    ))}
                                </select>
                            </label>
                            <input name="transaction_id" placeholder="Transaction Id (TrxID)" className={inputClass} />
                            <input name="manual_data" placeholder="Payment details (optional)" className={inputClass} />
                            <label className="block text-sm">
                                Payment proof (image, optional)
                                <input name="proof" type="file" accept="image/*" className={inputClass} />
                                {errors.proof && <span className="text-red-600">{errors.proof}</span>}
                            </label>
                            <div className="flex gap-3">
                                <button type="reset" className="rounded-md border border-slate-300 px-4 py-2 text-sm">Reset</button>
                                <button type="submit" disabled={processing} className={buttonClass}>Save</button>
                            </div>
                        </>
                    )}
                </Form>
                <p className="mt-3 text-sm text-slate-600">
                    To recharge via an online gateway, see <Link href="/payments/checkout" className="text-[#4876FF] underline">Payment Checkout</Link>.
                </p>
                </div>
            </details>

            <h2 className="mb-3 font-semibold">Recharges List</h2>
            <div className="mb-6 overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">SL</th><th className="px-4 py-2">Invoice No</th>
                            <th className="px-4 py-2">Payment Gateway</th><th className="px-4 py-2">Recharge Time</th>
                            <th className="px-4 py-2">Amount</th><th className="px-4 py-2">Status</th><th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {recharges.data.map((r, i) => (
                            <tr key={r.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{rechargeOffset + i + 1}</td>
                                <td className="px-4 py-2">{r.invoice_no}</td>
                                <td className="px-4 py-2">{gatewayOf(r)}</td>
                                <td className="px-4 py-2">{new Date(r.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">{taka(r.amount_paisa)}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${r.status === 'approved' || r.status === 'completed' || r.status === 'delivered' || r.status === 'sent' || r.status === 'active' ? 'bg-emerald-100 text-emerald-800' : r.status === 'rejected' || r.status === 'failed' || r.status === 'cancelled' || r.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{r.status}</span></td>
                                <td className="px-4 py-2"><span className="flex flex-wrap gap-3"><Link href={`/billing/recharges/${r.id}`} className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">View →</Link><a href={`/billing/recharges/${r.id}/print`} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">⎙ Print</a></span></td>
                            </tr>
                        ))}
                        {recharges.data.length === 0 && (
                            <tr><td colSpan={7} className="px-4 py-6 text-center text-slate-500">No recharge found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={recharges.prev_page_url} next={recharges.next_page_url} />

            <h2 className="mb-3 mt-8 font-semibold">Subscribers Plans List</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">SL</th><th className="px-4 py-2">Invoice No</th>
                            <th className="px-4 py-2">Plan Name</th><th className="px-4 py-2">Payment Method</th>
                            <th className="px-4 py-2">Price</th><th className="px-4 py-2">Total SMS</th>
                            <th className="px-4 py-2">Will Expire</th><th className="px-4 py-2">Subscribe At</th>
                            <th className="px-4 py-2">Status</th><th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {subscribes.map((s, i) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">{s.invoice_no ?? '—'}</td>
                                <td className="px-4 py-2">{s.plan?.title ?? 'Plan'}</td>
                                <td className="px-4 py-2">{gatewayOf(s)}</td>
                                <td className="px-4 py-2">{taka(s.price_paisa)}</td>
                                <td className="px-4 py-2">{s.total_sms ?? s.plan?.total_sms ?? '—'}</td>
                                <td className="px-4 py-2">{s.will_expire ? new Date(s.will_expire).toLocaleDateString() : '—'}</td>
                                <td className="px-4 py-2">{new Date(s.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${s.status === 'approved' || s.status === 'completed' || s.status === 'delivered' || s.status === 'sent' || s.status === 'active' ? 'bg-emerald-100 text-emerald-800' : s.status === 'rejected' || s.status === 'failed' || s.status === 'cancelled' || s.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{s.status}</span></td>
                                <td className="px-4 py-2"><span className="flex flex-wrap gap-3"><Link href={`/billing/subscribers/${s.id}`} className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">View →</Link><a href={`/billing/subscribers/${s.id}/print`} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">⎙ Print</a></span></td>
                            </tr>
                        ))}
                        {subscribes.length === 0 && (
                            <tr><td colSpan={10} className="px-4 py-6 text-center text-slate-500">No plan subscription found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>

            {subscribePlan && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" role="dialog" aria-modal="true">
                    <div className="w-full max-w-md rounded-lg bg-white p-5 shadow-xl">
                        <h2 className="mb-3 font-semibold">Subscribe — {subscribePlan.title}</h2>
                        <Form
                            action={`/billing/plans/${subscribePlan.id}/subscribe`}
                            method="post"
                            className="space-y-3"
                            onSuccess={() => setSubscribePlan(null)}
                        >
                            {({ processing }) => (
                                <>
                                    <label className="block text-sm">
                                        Plan Price (BDT)
                                        <input readOnly value={(subscribePlan.price_paisa / 100).toFixed(2)} className={`${inputClass} bg-slate-50`} />
                                    </label>
                                    <label className="block text-sm">
                                        Payment Method
                                        <select name="payment_method" defaultValue="bkash" className={inputClass}>
                                            {PAYMENT_METHODS.map(([v, label]) => (
                                                <option key={v} value={v}>{label}</option>
                                            ))}
                                        </select>
                                    </label>
                                    <label className="block text-sm">
                                        Transaction Id
                                        <input name="transaction_id" placeholder="TrxID" className={inputClass} />
                                    </label>
                                    <div className="flex gap-3">
                                        <button type="button" onClick={() => setSubscribePlan(null)} className="rounded-md border border-slate-300 px-4 py-2 text-sm">
                                            Cancel
                                        </button>
                                        <button type="submit" disabled={processing} className={buttonClass}>Subscribe</button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
        </Layout>
    );
}
