import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, cardClass, imageUrl } from '../components/Layout';
import { Badge, BalanceLine, Icon, PageHead, PageInfo, SearchBar, outlineBtn, taka } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { Paginator, Recharge } from '../types';

type Row = Recharge & { gateway_id?: number | null; attachment?: string | null };

const statusTone = (s: string) =>
    s === 'approved' ? 'green' : s === 'rejected' ? 'red' : 'amber';

export default function ResellerRechargeRequests(props: ResellerPageProps & {
    recharges: Paginator<Row>;
    gateway_names: Record<string, string>;
    search?: string;
    status_filter?: string;
}) {
    return (
        <Layout title="Recharge Requests">
            <div className={cardClass}>
            <PageHead icon="money" title="Recharge Requests">
                <Link href="/reseller/my-recharge" className={`${outlineBtn} border-emerald-600 bg-white text-emerald-700`}>
                    <Icon name="wallet" className="h-3.5 w-3.5" /> Recharge My Account
                </Link>
            </PageHead>
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <p className="mb-4 text-sm text-slate-600">
                Approving a downline recharge request deducts the amount from your balance and adds it to their balance.
            </p>
            <SearchBar action="/reseller/recharge-requests" search={props.search}
                clearHref="/reseller/recharge-requests"
                placeholder="Search by invoice, username, name, phone...">
                <select name="status" defaultValue={props.status_filter ?? ''} aria-label="Status filter"
                    className="rounded border border-slate-300 bg-white px-3 py-2.5 text-sm">
                    <option value="">All status</option>
                    <option value="pending">Pending</option>
                    <option value="approved">Approved</option>
                    <option value="rejected">Rejected</option>
                </select>
            </SearchBar>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white shadow-sm">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr>
                            <th className="px-4 py-2 whitespace-nowrap">Invoice</th>
                            <th className="px-4 py-2 whitespace-nowrap">Customer / User</th>
                            <th className="px-4 py-2 whitespace-nowrap">Payment Method</th>
                            <th className="px-4 py-2 whitespace-nowrap">Amount</th>
                            <th className="px-4 py-2 whitespace-nowrap">Transaction Details / Proof</th>
                            <th className="px-4 py-2 whitespace-nowrap">Date</th>
                            <th className="px-4 py-2 whitespace-nowrap">Status</th>
                            <th className="px-4 py-2 whitespace-nowrap">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.recharges.data.map((r) => {
                            const receipt = imageUrl(r.attachment);
                            return (
                                <tr key={r.id} className="border-b border-slate-100 align-top">
                                    <td className="px-4 py-2">{r.invoice_no}</td>
                                    <td className="px-4 py-2">
                                        <strong>{r.user?.name ?? `#${r.id}`}</strong>
                                        {r.user?.username && <><br /><span className="text-slate-500">@{r.user.username}</span></>}
                                        {r.user && <><br /><span className="text-slate-500">{r.user.phone ?? r.user.email} · {r.user.role}</span></>}
                                    </td>
                                    <td className="px-4 py-2">
                                        {r.gateway_id ? (props.gateway_names[String(r.gateway_id)] ?? `Gateway #${r.gateway_id}`) : 'Manual'}
                                    </td>
                                    <td className="px-4 py-2">{taka(r.amount_paisa)}</td>
                                    <td className="max-w-56 px-4 py-2 break-words">
                                        {r.manual_data ?? '—'}
                                        {receipt && (
                                            <><br />
                                                <a href={receipt} target="_blank" rel="noreferrer"
                                                    className={`${outlineBtn} mt-1 border-sky-500 text-sky-700`}>
                                                    <Icon name="receipt" className="h-3.5 w-3.5" /> View Receipt
                                                </a>
                                            </>
                                        )}
                                    </td>
                                    <td className="px-4 py-2">{new Date(r.created_at).toLocaleString()}</td>
                                    <td className="px-4 py-2"><Badge tone={statusTone(r.status)}>{r.status}</Badge></td>
                                    <td className="px-4 py-2">
                                        {r.status === 'pending' ? (
                                            <div className="flex flex-wrap gap-2">
                                                <Form action={`/reseller/recharge-requests/${r.id}/approve`} method="post"
                                                    onBefore={() => confirm(`Approve ${r.invoice_no}? ${taka(r.amount_paisa)} will be deducted from your balance and added to ${r.user?.name ?? 'user'}.`)}>
                                                    {({ processing }) => (
                                                        <button type="submit" disabled={processing}
                                                            className={`${outlineBtn} border-emerald-600 bg-emerald-600 text-white disabled:opacity-50`}>
                                                            Approve
                                                        </button>
                                                    )}
                                                </Form>
                                                <Form action={`/reseller/recharge-requests/${r.id}/reject`} method="post"
                                                    onBefore={() => confirm(`Reject ${r.invoice_no}?`)}>
                                                    {({ processing }) => (
                                                        <button type="submit" disabled={processing}
                                                            className={`${outlineBtn} border-red-400 text-red-700 disabled:opacity-50`}>
                                                            Reject
                                                        </button>
                                                    )}
                                                </Form>
                                            </div>
                                        ) : (
                                            <span className="text-slate-400">Processed</span>
                                        )}
                                    </td>
                                </tr>
                            );
                        })}
                        {props.recharges.data.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">No recharge requests found.</span></td></tr>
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
