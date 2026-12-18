import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SupportTicket } from '../types';

export default function Tickets({ tickets }: { tickets: Paginator<SupportTicket> }) {
    return (
        <Layout title="Support Tickets">
            <div className={`${cardClass} mb-8 max-w-xl`}>
                <h2 className="mb-3 font-semibold">নতুন Ticket</h2>
                <Form action="/tickets" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <select name="department" className={inputClass} defaultValue="support">
                                <option value="support">Support</option>
                                <option value="billing">Billing</option>
                                <option value="technical">Technical</option>
                                <option value="sales">Sales</option>
                            </select>
                            <input name="subject" required placeholder="বিষয়" className={inputClass} />
                            {errors.subject && <span className="text-sm text-red-600">{errors.subject}</span>}
                            <textarea name="message" required rows={4} placeholder="সমস্যাটা লিখুন" className={inputClass} />
                            {errors.message && <span className="text-sm text-red-600">{errors.message}</span>}
                            <select name="priority" className={inputClass} defaultValue="medium">
                                <option value="low">Low</option>
                                <option value="medium">Medium</option>
                                <option value="high">High</option>
                                <option value="urgent">Urgent</option>
                            </select>
                            <button type="submit" disabled={processing} className={buttonClass}>Ticket পাঠান</button>
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr><th className="px-4 py-2">Ticket</th><th className="px-4 py-2">বিষয়</th><th className="px-4 py-2">Priority</th><th className="px-4 py-2">Status</th></tr>
                    </thead>
                    <tbody>
                        {tickets.data.map((t) => (
                            <tr key={t.id} className="border-b border-slate-100">
                                <td className="px-4 py-2"><Link href={`/tickets/${t.id}`} className="text-emerald-700 underline">{t.ticket_no}</Link></td>
                                <td className="px-4 py-2">{t.subject}</td>
                                <td className="px-4 py-2">{t.priority}</td>
                                <td className="px-4 py-2">{t.status}</td>
                            </tr>
                        ))}
                        {tickets.data.length === 0 && (
                            <tr><td colSpan={4} className="px-4 py-6 text-center text-slate-500">কোনো ticket নেই।</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={tickets.prev_page_url} next={tickets.next_page_url} />
        </Layout>
    );
}
