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
        <Layout title="Reports — Delivery ও ব্যালেন্স">
            <p className="mb-6 text-slate-700">বর্তমান ব্যালেন্স: <strong>{taka(balance_paisa)}</strong></p>

            <h2 className="mb-3 text-lg font-bold">Delivery Report</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">নম্বর</th>
                            <th className="px-4 py-2">Message</th>
                            <th className="px-4 py-2">Segment</th>
                            <th className="px-4 py-2">খরচ</th>
                            <th className="px-4 py-2">Status / DLR</th>
                            <th className="px-4 py-2">সময়</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{m.recipient}</td>
                                <td className="max-w-xs truncate px-4 py-2">{m.body}</td>
                                <td className="px-4 py-2">{m.segments}</td>
                                <td className="px-4 py-2">{taka(m.cost_paisa)}</td>
                                <td className="px-4 py-2">{m.status}{m.dlr_status ? ` (${m.dlr_status})` : ''}</td>
                                <td className="px-4 py-2">{new Date(m.created_at).toLocaleString()}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />

            <h2 className="mb-3 mt-10 text-lg font-bold">ব্যালেন্স Ledger</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">Type</th>
                            <th className="px-4 py-2">পরিমাণ</th>
                            <th className="px-4 py-2">ব্যালেন্স (পরে)</th>
                            <th className="px-4 py-2">Reference</th>
                            <th className="px-4 py-2">সময়</th>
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
                    </tbody>
                </table>
            </div>
            <Pagination prev={transactions.prev_page_url} next={transactions.next_page_url} />
        </Layout>
    );
}
