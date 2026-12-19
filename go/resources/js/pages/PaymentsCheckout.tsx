import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Gateway, Plan } from '../types';
import { taka } from '../types';

interface Props {
    gateways: Gateway[];
    plans: Plan[];
    balance_paisa: number;
    mock_enabled: boolean;
    online_enabled?: boolean;
}

function xsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]*)/);
    return match ? decodeURIComponent(match[1]) : '';
}

/**
 * Customer payment checkout (PHP gateway tabs). Online gateways start
 * a live hosted checkout (redirect to the provider) when wired, or
 * complete through the mock endpoint in test mode; manual gateways
 * file a pending recharge with proof + TrxID for admin approval.
 */
export default function PaymentsCheckout({ gateways, plans, balance_paisa, mock_enabled, online_enabled }: Props) {
    const [activeId, setActiveId] = useState<number | null>(gateways[0]?.id ?? null);
    const [amountTaka, setAmountTaka] = useState('500');
    const [planId, setPlanId] = useState('');
    const [phone, setPhone] = useState('');
    const [busy, setBusy] = useState(false);
    const [message, setMessage] = useState('');

    const gateway = gateways.find((g) => g.id === activeId) ?? null;
    const plan = plans.find((p) => String(p.id) === planId);
    const amountPaisa = plan ? plan.price_paisa : Math.round((parseFloat(amountTaka) || 0) * 100);
    const charge = gateway ? (gateway.charge_paisa > 0 ? gateway.charge_paisa : Math.floor(amountPaisa * (gateway.charge_percent_x100 ?? 0) / 10000)) : 0;
    const payable = amountPaisa + charge;

    const payOnline = async () => {
        if (!gateway) return;
        setBusy(true);
        setMessage('');
        try {
            const headers = {
                'Content-Type': 'application/json',
                Accept: 'application/json',
                'X-XSRF-TOKEN': xsrfToken(),
            };
            const res = await fetch('/payments/checkout', {
                method: 'POST',
                headers,
                body: JSON.stringify({
                    gateway_id: gateway.id,
                    amount_paisa: amountPaisa,
                    plan_id: plan ? plan.id : 0,
                    payment_type: plan ? 'plan_payment' : 'recharge_payment',
                    phone,
                }),
            });
            const data = await res.json().catch(() => ({}));
            if (!res.ok || !data.provider_ref) {
                setMessage(data.message ?? 'Could not start checkout. Please try again.');
                return;
            }
            if (data.checkout_url) {
                setMessage('Redirecting to secure payment page…');
                window.location.href = data.checkout_url;
                return;
            }
            const done = await fetch('/payments/mock/complete', {
                method: 'POST',
                headers,
                body: JSON.stringify({ provider_ref: data.provider_ref }),
            });
            const doneData = await done.json().catch(() => ({}));
            if (done.ok && doneData.status === 'completed') {
                setMessage(`Mock payment completed — ${taka(amountPaisa)} added to balance (test mode, not real money).`);
                router.reload({ only: ['balance_paisa'] });
            } else {
                setMessage('Mock payment did not complete.');
            }
        } catch {
            setMessage('Checkout problem, please try again.');
        } finally {
            setBusy(false);
        }
    };

    return (
        <Layout title="Payment Checkout">
            <p className="mb-4 inline-block rounded-full bg-blue-50 px-3 py-1 text-sm text-slate-700">
                Current Balance: <strong>{taka(balance_paisa)}</strong>
            </p>
            {!online_enabled && (
                <p className="mb-4 rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                    Online payment is not available right now. You can send a recharge request via a manual gateway.
                </p>
            )}
            {gateways.length === 0 ? (
                <p className="text-sm text-slate-600">
                    No active payment gateway. <Link href="/billing" className="text-[#4876FF] underline">Billing page</Link> for manual recharge.
                </p>
            ) : (
                <div className="max-w-2xl">
                    <div className="flex gap-2 overflow-x-auto pb-1" role="tablist" aria-label="Payment gateways">
                        {gateways.map((g) => (
                            <button
                                key={g.id}
                                type="button"
                                role="tab"
                                aria-selected={g.id === activeId}
                                onClick={() => setActiveId(g.id)}
                                className={`shrink-0 rounded-t-md border px-4 py-2 text-sm font-medium whitespace-nowrap ${g.id === activeId ? 'border-slate-200 border-b-white bg-white text-slate-900' : 'border-transparent bg-slate-100 text-slate-600'}`}
                            >
                                {g.name}
                                {g.is_manual ? ' (Manual)' : ''}
                            </button>
                        ))}
                    </div>
                    {gateway && (
                        <div className={`${cardClass} rounded-tl-none`}>
                            <dl className="mb-4 space-y-1 text-sm">
                                <div className="flex justify-between gap-4"><dt className="text-slate-500">Gateway Name</dt><dd className="font-medium">{gateway.name}</dd></div>
                                <div className="flex justify-between gap-4"><dt className="text-slate-500">Gateway Currency</dt><dd>{gateway.currency || 'BDT'}</dd></div>
                                <div className="flex justify-between gap-4"><dt className="text-slate-500">Gateway Charge</dt><dd>{taka(charge)}</dd></div>
                                <div className="flex justify-between gap-4"><dt className="text-slate-500">Payable Amount</dt><dd className="font-bold">{taka(payable)}</dd></div>
                            </dl>

                            <label className="mb-3 block text-sm">
                                Plan (optional — amount becomes the plan price)
                                <select value={planId} onChange={(e) => setPlanId(e.target.value)} className={inputClass}>
                                    <option value="">— Recharge only —</option>
                                    {plans.map((p) => (
                                        <option key={p.id} value={p.id}>
                                            {p.title} — {taka(p.price_paisa)}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <label className="mb-3 block text-sm">
                                Recharge Amount (BDT)
                                <input
                                    type="number"
                                    min="1"
                                    step="0.01"
                                    value={plan ? (plan.price_paisa / 100).toFixed(2) : amountTaka}
                                    readOnly={!!plan}
                                    onChange={(e) => setAmountTaka(e.target.value)}
                                    className={inputClass}
                                />
                            </label>

                            {gateway.instructions && (
                                <div className="mb-4 rounded bg-slate-50 px-3 py-2 text-sm whitespace-pre-wrap">
                                    <p className="mb-1 font-medium">Instructions</p>
                                    {gateway.instructions}
                                </div>
                            )}

                            {gateway.is_manual ? (
                                <Form action="/billing/recharge" method="post" encType="multipart/form-data" className="space-y-3">
                                    {({ errors, processing }) => (
                                        <>
                                            <input type="hidden" name="amount_taka" value={(amountPaisa / 100).toFixed(2)} />
                                            <input type="hidden" name="gateway_id" value={gateway.id} />
                                            <input type="hidden" name="payment_method" value={gateway.name} />
                                            <label className="block text-sm">
                                                Your mobile number (sent from)
                                                <input name="manual_data" value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="01XXXXXXXXX" className={inputClass} />
                                            </label>
                                            <label className="block text-sm">
                                                Transaction Id (TrxID) / Reference
                                                <input name="transaction_id" required placeholder="TrxID" className={inputClass} />
                                            </label>
                                            <label className="block text-sm">
                                                Payment proof (image)
                                                <input name="proof" type="file" accept="image/*" className={inputClass} />
                                                {errors.proof && <span className="text-red-600">{errors.proof}</span>}
                                            </label>
                                            {errors.amount_taka && <p className="text-sm text-red-600">{errors.amount_taka}</p>}
                                            <button type="submit" disabled={processing || amountPaisa < 100} className={buttonClass}>
                                                Pay Now ({taka(payable)})
                                            </button>
                                            <p className="text-sm text-slate-500">
                                                Balance will be added after admin approval.
                                            </p>
                                        </>
                                    )}
                                </Form>
                            ) : (
                                <div className="space-y-3">
                                    <label className="block text-sm">
                                        Mobile number (if needed)
                                        <input value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="01XXXXXXXXX" className={inputClass} />
                                    </label>
                                    <button
                                        type="button"
                                        disabled={busy || amountPaisa < 100}
                                        onClick={payOnline}
                                        className={buttonClass}
                                    >
                                        Pay Now ({taka(payable)}){mock_enabled ? ' — Mock/Test' : ''}
                                    </button>
                                    {message && <p className="rounded border border-sky-200 bg-sky-50 px-3 py-2 text-sm text-sky-900">{message}</p>}
                                </div>
                            )}
                        </div>
                    )}
                </div>
            )}
        </Layout>
    );
}
