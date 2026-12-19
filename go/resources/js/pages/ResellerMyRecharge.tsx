import { Form } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, imageUrl, inputClass } from '../components/Layout';
import { Badge, BalanceLine, Icon, PageHead, PageInfo, outlineBtn, taka } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { Gateway, Paginator, Recharge } from '../types';

type Row = Recharge & { gateway_id?: number | null; attachment?: string | null };
type GatewayRow = Gateway & {
    instructions?: string | null;
    image?: string | null;
    charge_percent_x100?: number;
    phone_required?: boolean;
    accept_img?: boolean;
};

const statusTone = (s: string) =>
    s === 'approved' ? 'green' : s === 'rejected' ? 'red' : 'amber';

export default function ResellerMyRecharge(props: ResellerPageProps & {
    gateways: GatewayRow[];
    recharges: Paginator<Row>;
    gateway_names: Record<string, string>;
}) {
    const [gatewayId, setGatewayId] = useState('');
    const chosen = props.gateways.find((g) => String(g.id) === gatewayId);
    const logo = imageUrl(chosen?.image);
    return (
        <Layout title="Recharge My Account">
            <PageHead icon="wallet" title="Recharge My Account" />
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <div className={`${cardClass} mb-8 max-w-xl`}>
                <h2 className="mb-3 font-semibold">
                    {props.role === 'ssp' ? 'Recharge From Parent Reseller' : 'Recharge From Super Admin'}
                </h2>
                <p className="mb-3 text-sm text-slate-600">
                    {props.role === 'ssp'
                        ? 'The request goes to your parent reseller; your balance is credited after approval.'
                        : 'The request goes to the admin; your balance is credited after approval.'}
                    {' '}This is a manual/mock payment — no real gateway charge is made.
                </p>
                <Form action="/reseller/my-recharge" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">Amount (paisa, 100 paisa = ৳1) *
                                <input name="amount_paisa" type="number" min="100" required placeholder="e.g. 50000" className={inputClass} />
                            </label>
                            {errors.amount_paisa && <span className="text-sm text-red-600">{errors.amount_paisa}</span>}
                            <label className="block text-sm">Select Payment Gateway *
                                <select name="gateway_id" className={inputClass} value={gatewayId}
                                    onChange={(e) => setGatewayId(e.target.value)}>
                                    <option value="">Manual / Mock payment</option>
                                    {props.gateways.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name} ({g.driver})
                                            {(g.charge_percent_x100 ?? 0) > 0
                                                ? ` · charge ${((g.charge_percent_x100 ?? 0) / 100).toFixed(2)}%`
                                                : g.charge_paisa > 0 ? ` · charge ${taka(g.charge_paisa)}` : ''}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            {errors.gateway_id && <span className="text-sm text-red-600">{errors.gateway_id}</span>}
                            {chosen && (
                                <div className="rounded-lg border border-blue-100 bg-[#f3f7ff] p-3 text-sm">
                                    <p className="mb-1 flex items-center gap-2 font-semibold">
                                        {logo
                                            ? <img src={logo} alt="" className="h-6 max-w-16 object-contain" />
                                            : <Icon name="card" />}
                                        Payment Details — {chosen.name}
                                    </p>
                                    <p className="whitespace-pre-wrap text-slate-700">
                                        {chosen.instructions || 'No specific instructions were provided for this gateway.'}
                                    </p>
                                    {(chosen.charge_percent_x100 ?? 0) > 0 && (
                                        <p className="mt-1 text-slate-600">
                                            Transaction charge: {((chosen.charge_percent_x100 ?? 0) / 100).toFixed(2)}%
                                        </p>
                                    )}
                                </div>
                            )}
                            <label className="block text-sm">
                                Transaction ID{chosen?.phone_required ? ' / Sender Number *' : ' / Sender Number'}
                                <input name="manual_data" placeholder="e.g. TrxID: 9JK84920" className={inputClass} />
                            </label>
                            <label className="block text-sm">
                                Sender Phone Number{chosen?.phone_required ? ' *' : ''}
                                <input name="sender_phone" required={!!chosen?.phone_required}
                                    placeholder="e.g. 017XXXXXXXX" className={inputClass} />
                            </label>
                            {errors.sender_phone && <span className="text-sm text-red-600">{errors.sender_phone}</span>}
                            {(!chosen || chosen.accept_img) && (
                                <label className="block text-sm">Payment Receipt / Screenshot
                                    <input name="attachment" type="file" accept="image/*,.pdf" className={inputClass} />
                                    <span className="text-xs text-slate-500">Image or PDF, maximum 2MB.</span>
                                </label>
                            )}
                            {errors.attachment && <span className="text-sm text-red-600">{errors.attachment}</span>}
                            <button type="submit" disabled={processing} className={buttonClass}>Submit Recharge Request</button>
                        </>
                    )}
                </Form>
            </div>
            <div className={cardClass}>
            <h2 className="mb-3 flex items-center gap-2 font-semibold">
                <Icon name="receipt" /> My Recharge History
            </h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr>
                            <th className="px-4 py-2 whitespace-nowrap">Invoice</th>
                            <th className="px-4 py-2 whitespace-nowrap">Gateway</th>
                            <th className="px-4 py-2 whitespace-nowrap">Amount</th>
                            <th className="px-4 py-2 whitespace-nowrap">Receipt</th>
                            <th className="px-4 py-2 whitespace-nowrap">Date</th>
                            <th className="px-4 py-2 whitespace-nowrap">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.recharges.data.map((r) => {
                            const receipt = imageUrl(r.attachment);
                            return (
                                <tr key={r.id} className="border-b border-slate-100">
                                    <td className="px-4 py-2">{r.invoice_no}</td>
                                    <td className="px-4 py-2">
                                        {r.gateway_id ? (props.gateway_names[String(r.gateway_id)] ?? `Gateway #${r.gateway_id}`) : 'Manual / Mock'}
                                    </td>
                                    <td className="px-4 py-2">{taka(r.amount_paisa)}</td>
                                    <td className="px-4 py-2">
                                        {receipt
                                            ? <a href={receipt} target="_blank" rel="noreferrer" className={`${outlineBtn} border-sky-500 text-sky-700`}>
                                                <Icon name="receipt" className="h-3.5 w-3.5" /> View
                                              </a>
                                            : '—'}
                                    </td>
                                    <td className="px-4 py-2">{new Date(r.created_at).toLocaleString()}</td>
                                    <td className="px-4 py-2"><Badge tone={statusTone(r.status)}>{r.status}</Badge></td>
                                </tr>
                            );
                        })}
                        {props.recharges.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">No recharge requests yet.</span></td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <PageInfo page={props.recharges} />
            <Pagination prev={props.recharges.prev_page_url} next={props.recharges.next_page_url} />
            </div>
        </Layout>
    );
}
