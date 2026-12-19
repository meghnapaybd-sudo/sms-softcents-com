import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SupportTicket } from '../types';

interface Stats {
    open_pending: number;
    answered: number;
    resolved_closed: number;
}

const PRIORITY_BADGE: Record<string, string> = {
    low: 'bg-slate-200 text-slate-700',
    medium: 'bg-sky-100 text-sky-800',
    high: 'bg-amber-100 text-amber-800',
    urgent: 'bg-red-100 text-red-800',
};
const STATUS_BADGE: Record<string, string> = {
    open: 'bg-amber-100 text-amber-800',
    customer_reply: 'bg-orange-100 text-orange-800',
    answered: 'bg-sky-100 text-sky-800',
    closed: 'bg-emerald-100 text-emerald-800',
};

export default function Tickets({ tickets, stats }: { tickets: Paginator<SupportTicket>; stats?: Stats }) {
    const cards: [string, number, string][] = [
        ['Open / Pending', stats?.open_pending ?? 0, 'text-amber-700'],
        ['Answered', stats?.answered ?? 0, 'text-sky-700'],
        ['Resolved / Closed', stats?.resolved_closed ?? 0, 'text-emerald-700'],
    ];
    return (
        <Layout title="Support Tickets">
            <div className="mb-6 grid grid-cols-2 gap-3 sm:grid-cols-3">
                {cards.map(([label, value, color]) => (
                    <div key={label} className={cardClass}>
                        <p className="text-sm text-slate-500">{label}</p>
                        <p className={`mt-1 text-3xl font-bold ${color}`}>{value}</p>
                    </div>
                ))}
            </div>
            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Open New Ticket</summary>
                <div className="mt-3 max-w-xl rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/tickets" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <select name="department" className={inputClass} defaultValue="support" aria-label="Department">
                                <option value="support">Support</option>
                                <option value="billing">Billing</option>
                                <option value="technical">Technical</option>
                                <option value="sales">Sales</option>
                            </select>
                            <input name="subject" required placeholder="Subject" className={inputClass} />
                            {errors.subject && <span className="text-sm text-red-600">{errors.subject}</span>}
                            <textarea name="message" required rows={4} placeholder="Describe your problem" className={inputClass} />
                            {errors.message && <span className="text-sm text-red-600">{errors.message}</span>}
                            <select name="priority" className={inputClass} defaultValue="medium" aria-label="Priority">
                                <option value="low">Low</option>
                                <option value="medium">Medium</option>
                                <option value="high">High</option>
                                <option value="urgent">Urgent</option>
                            </select>
                            <button type="submit" disabled={processing} className={buttonClass}>Submit Ticket</button>
                        </>
                    )}
                </Form>
                </div>
            </details>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Ticket #</th>
                            <th className="px-4 py-2">Subject</th>
                            <th className="px-4 py-2">Department</th>
                            <th className="px-4 py-2">Priority</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Last Updated</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {tickets.data.map((t) => (
                            <tr key={t.id} className="border-b border-slate-100">
                                <td className="px-4 py-2"><Link href={`/tickets/${t.id}`} className="text-emerald-700 underline">{t.ticket_no}</Link></td>
                                <td className="px-4 py-2">{t.subject}</td>
                                <td className="px-4 py-2 capitalize">{t.department}</td>
                                <td className="px-4 py-2">
                                    <span className={`rounded-full px-2 py-0.5 text-xs capitalize ${PRIORITY_BADGE[t.priority] ?? 'bg-slate-200'}`}>{t.priority}</span>
                                </td>
                                <td className="px-4 py-2">
                                    <span className={`rounded-full px-2 py-0.5 text-xs capitalize ${STATUS_BADGE[t.status] ?? 'bg-slate-200'}`}>{t.status.replace('_', ' ')}</span>
                                </td>
                                <td className="px-4 py-2">{new Date(t.last_reply_at ?? t.updated_at ?? t.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">
                                    <Link href={`/tickets/${t.id}`} title="View" aria-label="View ticket" className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">View →</Link>
                                </td>
                            </tr>
                        ))}
                        {tickets.data.length === 0 && (
                            <tr><td colSpan={7} className="px-4 py-6 text-center text-slate-500">No ticket found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={tickets.prev_page_url} next={tickets.next_page_url} />
        </Layout>
    );
}
