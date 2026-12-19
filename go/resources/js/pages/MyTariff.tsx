import { Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass } from '../components/Layout';
import type { Plan, PlanSubscribe, Rates } from '../types';
import { taka } from '../types';

interface Props {
    rates: Rates;
    own_masking: boolean;
    own_non_masking: boolean;
    balance_paisa: number;
    plan: Plan | null;
    subscription: PlanSubscribe | null;
    will_expire: string | null;
    sender_count: number;
    role: string;
}

export default function MyTariff({
    rates,
    own_masking,
    own_non_masking,
    balance_paisa,
    plan,
    subscription,
    will_expire,
    sender_count,
    role,
}: Props) {
    const maskingSms = rates.masking_paisa > 0 ? Math.floor(balance_paisa / rates.masking_paisa) : 0;
    const nonMaskingSms = rates.non_masking_paisa > 0 ? Math.floor(balance_paisa / rates.non_masking_paisa) : 0;

    const cards = [
        {
            title: 'Non-Masking SMS',
            rate: rates.non_masking_paisa,
            own: own_non_masking,
            sms: nonMaskingSms,
            gradient: 'from-sky-600 to-blue-700',
            features: [
                '160 character / SMS (English Text)',
                '70 character / SMS (Bangla Unicode)',
                'Sent with a numeric sender number',
                'Routing to all operators (GP, Banglalink, Robi, Teletalk)',
                'With delivery report (DLR)',
                'Balance validity: as per plan',
            ],
            sendLabel: 'Send Non-Masking SMS',
        },
        {
            title: 'Masking SMS',
            rate: rates.masking_paisa,
            own: own_masking,
            sms: maskingSms,
            gradient: 'from-emerald-600 to-teal-700',
            features: [
                '160 character / SMS (English Text)',
                '70 character / SMS (Bangla Unicode)',
                `Sender ID in your own brand name (${sender_count} approved)`,
                'Routing to all operators (GP, Banglalink, Robi, Teletalk)',
                'With delivery report (DLR)',
                'Balance validity: as per plan',
            ],
            sendLabel: 'Send Masking SMS',
        },
    ];

    return (
        <Layout title="My Tariff & Rates">
            <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg bg-gradient-to-r from-slate-900 to-[#4876FF] p-5 text-white shadow-sm">
                <div>
                    <p className="text-sm text-white/80">Current Balance</p>
                    <p className="text-3xl font-bold">{taka(balance_paisa)}</p>
                    <p className="mt-1 text-sm text-white/80">
                        Approx. {nonMaskingSms} non-masking / {maskingSms} masking SMS (1 segment each) · Account: {role}
                    </p>
                </div>
                <Link href="/billing" className="rounded-md bg-white px-4 py-2 text-sm font-semibold text-slate-900">
                    Recharge Balance
                </Link>
            </div>

            <div className="grid gap-4 md:grid-cols-2">
                {cards.map((c) => (
                    <div key={c.title} className="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm">
                        <div className={`bg-gradient-to-r ${c.gradient} p-5 text-white`}>
                            <p className="text-sm text-white/85">{c.title}</p>
                            <p className="mt-1 text-4xl font-bold">
                                {taka(c.rate)}
                                <span className="text-base font-normal text-white/85"> / SMS part</span>
                            </p>
                            <p className="mt-1 text-sm text-white/85">
                                {c.own ? 'Your own tariff rate' : 'Default rate (no separate tariff set)'} · Approx. {c.sms} SMS with this balance
                            </p>
                        </div>
                        <ul className="space-y-2 p-5 text-sm text-slate-700">
                            {c.features.map((f) => (
                                <li key={f} className="flex gap-2">
                                    <span className="text-emerald-600">✓</span>
                                    <span>{f}</span>
                                </li>
                            ))}
                        </ul>
                        <div className="px-5 pb-5">
                            <Link href="/quick-sms" className={buttonClass}>
                                {c.sendLabel}
                            </Link>
                        </div>
                    </div>
                ))}
            </div>

            <div className={`${cardClass} mt-6 max-w-2xl`}>
                <h2 className="mb-3 font-semibold">My Plan</h2>
                {plan ? (
                    <dl className="space-y-2 text-sm">
                        <div className="flex justify-between gap-4">
                            <dt className="text-slate-500">Plan</dt>
                            <dd className="font-medium">{plan.title}</dd>
                        </div>
                        <div className="flex justify-between gap-4">
                            <dt className="text-slate-500">Plan price</dt>
                            <dd>{taka(plan.price_paisa)}</dd>
                        </div>
                        <div className="flex justify-between gap-4">
                            <dt className="text-slate-500">Plan masking / non-masking rate</dt>
                            <dd>
                                {taka(plan.masking_rate_paisa)} / {taka(plan.non_masking_rate_paisa)}
                            </dd>
                        </div>
                        {subscription && (
                            <div className="flex justify-between gap-4">
                                <dt className="text-slate-500">Subscription status</dt>
                                <dd><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${subscription.status === 'approved' || subscription.status === 'completed' || subscription.status === 'delivered' || subscription.status === 'sent' || subscription.status === 'active' ? 'bg-emerald-100 text-emerald-800' : subscription.status === 'rejected' || subscription.status === 'failed' || subscription.status === 'cancelled' || subscription.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{subscription.status}</span></dd>
                            </div>
                        )}
                        {will_expire && (
                            <div className="flex justify-between gap-4">
                                <dt className="text-slate-500">Will Expire</dt>
                                <dd>{new Date(will_expire).toLocaleDateString()}</dd>
                            </div>
                        )}
                    </dl>
                ) : (
                    <p className="text-sm text-slate-600">
                        No plan subscribed yet.{' '}
                        <Link href="/billing" className="text-[#4876FF] underline">
                            View plans and subscribe
                        </Link>
                    </p>
                )}
            </div>
        </Layout>
    );
}
