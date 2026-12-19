import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { InboxMessage, Paginator } from '../types';

export default function Inbox({ messages, unread, total, active_senders, search, status }: {
    messages: Paginator<InboxMessage>;
    unread: number;
    total: number;
    active_senders: number;
    search: string;
    status: string;
}) {
    const kpis: [string, number, string][] = [
        ['Total Received', total, 'text-sky-700'],
        ['Unread', unread, 'text-amber-700'],
        ['Active Sender Numbers', active_senders, 'text-emerald-700'],
    ];
    return (
        <Layout title="SMS Inbox">
            <div className="mb-6 grid grid-cols-2 gap-3 sm:grid-cols-3">
                {kpis.map(([label, value, color]) => (
                    <div key={label} className={cardClass}>
                        <p className="text-sm text-slate-500">{label}</p>
                        <p className={`mt-1 text-3xl font-bold ${color}`}>{value}</p>
                    </div>
                ))}
            </div>
            <div className={`${cardClass} mb-4 flex flex-wrap items-center gap-3`}>
                <Form action="/inbox" method="get" className="flex min-w-0 flex-1 flex-wrap gap-2 sm:flex-nowrap">
                    <input name="search" defaultValue={search} placeholder="Search by sender, receiver or text" className={`${inputClass} min-w-40 flex-1`} />
                    <select name="status" defaultValue={status} className={`${inputClass} sm:w-36 sm:shrink-0`} aria-label="Status filter">
                        <option value="all">All</option>
                        <option value="unread">Unread</option>
                        <option value="read">Read</option>
                    </select>
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <Link href="/inbox" className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">↻ Refresh</Link>
                <Form action="/inbox/read-all" method="post">
                    <button type="submit" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">✓ Mark All Read</button>
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">From</th>
                            <th className="px-4 py-2">Sent To</th>
                            <th className="px-4 py-2">Message</th>
                            <th className="px-4 py-2">Received At</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className={`border-b border-slate-100 align-top ${m.is_read ? '' : 'bg-emerald-50 font-medium'}`}>
                                <td className="px-4 py-2">
                                    <span
                                        className={`inline-block h-2.5 w-2.5 rounded-full ${m.is_read ? 'bg-slate-300' : 'bg-emerald-500'}`}
                                        title={m.is_read ? 'Read' : 'Unread'}
                                    />
                                    {!m.is_read && (
                                        <span className="ml-2 rounded-full bg-emerald-600 px-2 py-0.5 text-xs text-white">New</span>
                                    )}
                                </td>
                                <td className="px-4 py-2">{m.sender}</td>
                                <td className="px-4 py-2">{m.receiver}</td>
                                <td className="max-w-md px-4 py-2 whitespace-pre-wrap">{m.message}</td>
                                <td className="px-4 py-2">{m.received_at ?? m.created_at}</td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-wrap gap-3">
                                        {!m.is_read && (
                                            <Form action={`/inbox/${m.id}/read`} method="post">
                                                <button type="submit" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">✓ Mark Read</button>
                                            </Form>
                                        )}
                                        <Form action={`/inbox/${m.id}`} method="delete">
                                            <button type="submit" title="Delete" aria-label="Delete message" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {messages.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No message in the inbox.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />
        </Layout>
    );
}
