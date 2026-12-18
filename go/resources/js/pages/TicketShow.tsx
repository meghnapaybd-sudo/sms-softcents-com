import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { SupportTicket, SupportTicketReply } from '../types';

export default function TicketShow({ ticket, replies }: { ticket: SupportTicket; replies: SupportTicketReply[] }) {
    return (
        <Layout title={`Ticket ${ticket.ticket_no}`}>
            <div className={`${cardClass} mb-6 max-w-2xl`}>
                <h2 className="font-semibold">{ticket.subject}</h2>
                <p className="mb-2 text-sm text-slate-500">{ticket.department} · {ticket.priority} · {ticket.status}</p>
                <p className="whitespace-pre-wrap">{ticket.message}</p>
            </div>
            <div className="mb-6 max-w-2xl space-y-3">
                {replies.map((r) => (
                    <div key={r.id} className={`${cardClass} ${r.sender_type === 'admin' ? 'border-emerald-300' : ''}`}>
                        <p className="mb-1 text-sm text-slate-500">{r.sender_name ?? r.sender_type} · {r.created_at}</p>
                        <p className="whitespace-pre-wrap">{r.message}</p>
                    </div>
                ))}
            </div>
            <div className={`${cardClass} max-w-2xl`}>
                <Form action={`/tickets/${ticket.id}/reply`} method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <textarea name="message" required rows={3} placeholder="Reply লিখুন" className={inputClass} />
                            {errors.message && <span className="text-sm text-red-600">{errors.message}</span>}
                            <button type="submit" disabled={processing} className={buttonClass}>Reply পাঠান</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
