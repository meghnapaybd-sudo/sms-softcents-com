import Layout, { Pagination } from '../components/Layout';
import type { Paginator, SmsMessage, Transaction } from '../types';
import { taka } from '../types';

interface Props {
    messages: Paginator<SmsMessage>;
    transactions: Paginator<Transaction>;
    balance_paisa: number;
}

export default function Reports({ messages, transactions, balance_paisa }: Props) {
    return (
        <Layout title="Reports">
            <p className="mb-6 inline-block rounded-full bg-blue-50 px-3 py-1 text-sm text-slate-700">Current Balance: <strong>{taka(balance_paisa)}</strong></p>

            <h2 className="mb-3 text-lg font-bold">Delivery Report</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Number</th>
                            <th className="px-4 py-2">Message</th>
                            <th className="px-4 py-2">Segment</th>
                            <th className="px-4 py-2">Cost</th>
                            <th className="px-4 py-2">Status / DLR</th>
                            <th className="px-4 py-2">Time</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{m.recipient}</td>
                                <td className="max-w-xs truncate px-4 py-2">{m.body}</td>
                                <td className="px-4 py-2">{m.segments}</td>
                                <td className="px-4 py-2">{taka(m.cost_paisa)}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${m.status === 'approved' || m.status === 'completed' || m.status === 'delivered' || m.status === 'sent' || m.status === 'active' ? 'bg-emerald-100 text-emerald-800' : m.status === 'rejected' || m.status === 'failed' || m.status === 'cancelled' || m.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{m.status}</span>{m.dlr_status ? ` (${m.dlr_status})` : ''}</td>
                                <td className="px-4 py-2">{new Date(m.created_at).toLocaleString()}</td>
                            </tr>
                        ))}
                        {messages.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No delivery data yet.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />

            <h2 className="mb-3 mt-10 text-lg font-bold">Balance Ledger</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Type</th>
                            <th className="px-4 py-2">Amount</th>
                            <th className="px-4 py-2">Balance After</th>
                            <th className="px-4 py-2">Reference</th>
                            <th className="px-4 py-2">Time</th>
                        </tr>
                    </thead>
                    <tbody>
                        {transactions.data.map((t) => (
                            <tr key={t.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{t.type}</td>
                                <td className={`px-4 py-2 ${t.amount_paisa < 0 ? 'text-red-600' : 'text-emerald-700'}`}>
                                    {t.amount_paisa < 0 ? '-' : '+'}{taka(Math.abs(t.amount_paisa))}
                                </td>
                                <td className="px-4 py-2">{taka(t.balance_after_paisa)}</td>
                                <td className="px-4 py-2">{t.reference ?? '—'}</td>
                                <td className="px-4 py-2">{new Date(t.created_at).toLocaleString()}</td>
                            </tr>
                        ))}
                        {transactions.data.length === 0 && (
                            <tr><td colSpan={5} className="px-4 py-6 text-center text-slate-500">No transaction yet.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={transactions.prev_page_url} next={transactions.next_page_url} />
        </Layout>
    );
}
