import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination } from '../components/Layout';
import type { Paginator, SupportTicket } from '../types';

export default function AdminTickets({ tickets }: { tickets: Paginator<SupportTicket> }) {
    return (
        <Layout title="Admin — Support Tickets">
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr><th className="px-4 py-2">Ticket</th><th className="px-4 py-2">Customer</th><th className="px-4 py-2">বিষয়</th><th className="px-4 py-2">Status</th><th className="px-4 py-2"></th></tr>
                    </thead>
                    <tbody>
                        {tickets.data.map((t) => (
                            <tr key={t.id} className="border-b border-slate-100">
                                <td className="px-4 py-2"><Link href={`/tickets/${t.id}`} className="text-emerald-700 underline">{t.ticket_no}</Link></td>
                                <td className="px-4 py-2">{t.user?.name ?? ''}</td>
                                <td className="px-4 py-2">{t.subject}</td>
                                <td className="px-4 py-2">{t.status}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/admin/tickets/${t.id}/status`} method="post" className="flex gap-2">
                                        <select name="status" defaultValue={t.status} className="rounded border border-slate-300 px-2 py-1">
                                            <option value="open">open</option>
                                            <option value="answered">answered</option>
                                            <option value="customer_reply">customer_reply</option>
                                            <option value="closed">closed</option>
                                        </select>
                                        <button type="submit" className="text-emerald-700 underline">Save</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={tickets.prev_page_url} next={tickets.next_page_url} />
        </Layout>
    );
}
