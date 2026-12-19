import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination } from '../components/Layout';
import type { Paginator, SupportTicket } from '../types';

export default function AdminTickets({ tickets }: { tickets: Paginator<SupportTicket> }) {
    return (
        <Layout title="Support Tickets">
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr><th className="px-4 py-2">SL.</th><th className="px-4 py-2">Ticket</th><th className="px-4 py-2">Customer</th><th className="px-4 py-2">Department</th><th className="px-4 py-2">Subject</th><th className="px-4 py-2">Priority</th><th className="px-4 py-2">Created At</th><th className="px-4 py-2">Status</th><th className="px-4 py-2">Action</th></tr>
                    </thead>
                    <tbody>
                        {tickets.data.map((t, i) => (
                            <tr key={t.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2"><Link href={`/tickets/${t.id}`} className="text-[#4876FF] underline">{t.ticket_no}</Link></td>
                                <td className="px-4 py-2">{t.user?.name ?? ''}</td>
                                <td className="px-4 py-2">{t.department}</td>
                                <td className="px-4 py-2">{t.subject}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{t.priority}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(t.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(t.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(t.status).toLowerCase() === 'pending' || String(t.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{t.status}</span></td>
                                <td className="px-4 py-2">
                                    <Form action={`/admin/tickets/${t.id}/status`} method="post" className="flex flex-nowrap items-center gap-2 whitespace-nowrap">
                                        <select name="status" defaultValue={t.status} className="rounded border border-slate-300 px-2 py-1">
                                            <option value="open">open</option>
                                            <option value="answered">answered</option>
                                            <option value="customer_reply">customer_reply</option>
                                            <option value="closed">closed</option>
                                        </select>
                                        <button type="submit" className="text-[#4876FF] underline">Save</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {tickets.data.length === 0 && (
                            <tr><td colSpan={9} className="px-4 py-6 text-center text-slate-500">No support tickets found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={tickets.prev_page_url} next={tickets.next_page_url} />
        </Layout>
    );
}
