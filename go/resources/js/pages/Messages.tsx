import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Campaign, Paginator, SmsMessage } from '../types';
import { taka } from '../types';

interface MessageRow extends SmsMessage {
    campaign?: Campaign | null;
    scheduled_at?: string | null;
}

interface Props {
    messages: Paginator<MessageRow>;
    search?: string;
    status?: string;
    balance_paisa: number;
}

const STATUSES = ['', 'queued', 'sent', 'delivered', 'failed', 'undelivered', 'cancelled'];

export default function Messages({ messages, search = '', status = '', balance_paisa }: Props) {
    return (
        <Layout title="Messages">
            <p className="mb-4 inline-block rounded-full bg-blue-50 px-3 py-1 text-sm text-slate-700">
                Current Balance: <strong>{taka(balance_paisa)}</strong>
            </p>
            <div className={`${cardClass} mb-6`}>
                <Form action="/messages" method="get" className="flex flex-wrap items-end gap-3">
                    {({ processing }) => (
                        <>
                            <label className="min-w-48 flex-1 text-sm">
                                Search
                                <input name="search" defaultValue={search} placeholder="Search... (number or message)" className={inputClass} />
                            </label>
                            <label className="text-sm">
                                Status
                                <select name="status" defaultValue={status} className={inputClass}>
                                    {STATUSES.map((s) => (
                                        <option key={s} value={s}>
                                            {s === '' ? 'All statuses' : s}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Search
                            </button>
                            <Link href="/quick-sms" className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">
                                + Quick SMS
                            </Link>
                            <Link href="/group-sms" className={buttonClass}>
                                Group SMS
                            </Link>
                        </>
                    )}
                </Form>
            </div>

            {messages.data.length === 0 ? (
                <p className={`${cardClass} text-sm text-slate-600`}>No message found.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                    <table className="w-full min-w-[720px] text-left text-sm">
                        <thead className="border-b border-slate-300 bg-slate-200">
                            <tr>
                                <th className="px-4 py-2">SL</th>
                                <th className="px-4 py-2">Campaign</th>
                                <th className="px-4 py-2">Number</th>
                                <th className="px-4 py-2">Sender</th>
                                <th className="px-4 py-2">Message</th>
                                <th className="px-4 py-2">Segment</th>
                                <th className="px-4 py-2">Cost</th>
                                <th className="px-4 py-2">Status / DLR</th>
                                <th className="px-4 py-2">Time</th>
                            </tr>
                        </thead>
                        <tbody>
                            {messages.data.map((m, i) => (
                                <tr key={m.id} className="border-b border-slate-100">
                                    <td className="px-4 py-2">{(messages.current_page - 1) * messages.per_page + i + 1}</td>
                                    <td className="px-4 py-2">
                                        {m.campaign ? (
                                            <Link href={`/campaigns/${m.campaign.id}`} className="text-[#4876FF] underline">
                                                {m.campaign.name ?? `#${m.campaign.id}`}
                                            </Link>
                                        ) : (
                                            '—'
                                        )}
                                    </td>
                                    <td className="px-4 py-2">{m.recipient}</td>
                                    <td className="px-4 py-2">{m.campaign?.sender_label ?? '—'}</td>
                                    <td className="max-w-xs truncate px-4 py-2">{m.body}</td>
                                    <td className="px-4 py-2">{m.segments}</td>
                                    <td className="px-4 py-2">{taka(m.cost_paisa)}</td>
                                    <td className="px-4 py-2">
                                        <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${m.status === 'approved' || m.status === 'completed' || m.status === 'delivered' || m.status === 'sent' || m.status === 'active' ? 'bg-emerald-100 text-emerald-800' : m.status === 'rejected' || m.status === 'failed' || m.status === 'cancelled' || m.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{m.status}</span>
                                        {m.dlr_status ? ` (${m.dlr_status})` : ''}
                                        {m.scheduled_at && m.status === 'queued'
                                            ? ` · ${new Date(m.scheduled_at).toLocaleString()}`
                                            : ''}
                                    </td>
                                    <td className="px-4 py-2">{new Date(m.created_at).toLocaleString()}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />
        </Layout>
    );
}
