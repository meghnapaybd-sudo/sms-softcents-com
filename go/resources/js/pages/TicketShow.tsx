import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { SupportTicket, SupportTicketReply } from '../types';

export default function TicketShow({ ticket, replies }: { ticket: SupportTicket; replies: SupportTicketReply[] }) {
    const closed = ticket.status === 'closed';
    return (
        <Layout title={`Ticket ${ticket.ticket_no}`}>
            <div className={`${cardClass} mb-6 max-w-2xl`}>
                <div className="flex flex-wrap items-start justify-between gap-3">
                    <div>
                        <h2 className="font-semibold">{ticket.subject}</h2>
                        <p className="mb-2 flex flex-wrap items-center gap-2 text-sm text-slate-500 capitalize">
                            <span>{ticket.department}</span>
                            <span className="rounded-full bg-sky-100 px-2 py-0.5 text-xs font-medium text-sky-800">{ticket.priority}</span>
                            <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${closed ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'}`}>{ticket.status.replace('_', ' ')}</span>
                            <span>·</span>
                            {new Date(ticket.created_at).toLocaleString()}
                        </p>
                    </div>
                    {!closed && (
                        <Form action={`/tickets/${ticket.id}/close`} method="post">
                            <button type="submit" className="rounded-md border border-red-300 px-3 py-1.5 text-sm text-red-700 hover:bg-red-50">
                                Close Ticket
                            </button>
                        </Form>
                    )}
                </div>
                <p className="whitespace-pre-wrap">{ticket.message}</p>
            </div>
            <div className="mb-6 max-w-2xl space-y-3">
                {replies.map((r) => (
                    <div key={r.id} className={`${cardClass} ${r.sender_type === 'admin' ? 'border-emerald-300' : ''}`}>
                        <p className="mb-1 text-sm text-slate-500">{r.sender_name ?? r.sender_type} · {new Date(r.created_at).toLocaleString()}</p>
                        <p className="whitespace-pre-wrap">{r.message}</p>
                    </div>
                ))}
            </div>
            {closed ? (
                <p className="max-w-2xl rounded bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                    This ticket is closed. For a new problem,{' '}
                    <Link href="/tickets" className="underline">open a new ticket</Link>।
                </p>
            ) : (
                <div className={`${cardClass} max-w-2xl`}>
                    <Form action={`/tickets/${ticket.id}/reply`} method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <textarea name="message" required rows={3} placeholder="Write your reply" className={inputClass} />
                                {errors.message && <span className="text-sm text-red-600">{errors.message}</span>}
                                <button type="submit" disabled={processing} className={buttonClass}>Send Reply</button>
                            </>
                        )}
                    </Form>
                </div>
            )}
        </Layout>
    );
}
