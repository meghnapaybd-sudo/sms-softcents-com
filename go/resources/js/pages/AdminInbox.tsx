import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { InboxMessage, Paginator } from '../types';

interface Props {
    messages: Paginator<InboxMessage>;
    total: number;
    unread: number;
    search: string;
    status: string;
    date: string;
    gateway_name: string;
}

export default function AdminInbox({ messages, total, unread, search, status, date, gateway_name }: Props) {
    return (
        <Layout title="SMS Inbox">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <span className="text-sm text-slate-600">
                    Total: <strong>{total}</strong> · Unread: <strong>{unread}</strong> · Gateway: {gateway_name}
                </span>
                <Form action="/admin/inbox" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search} placeholder="Search by sender phone, receiver number, user name or message..." className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Status (Read &amp; Unread)</option>
                        <option value="unread">Unread only</option>
                        <option value="read">Read only</option>
                    </select>
                    <input name="date" type="date" defaultValue={date} className={`${inputClass} sm:w-auto`} />
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <Form action="/admin/inbox/read-all" method="post">
                    <button type="submit" className="text-sm text-[#4876FF] underline">Mark All Read</button>
                </Form>
                <Form action="/admin/inbox/sync" method="post">
                    {({ errors }) => (
                        <>
                            <button type="submit" className="text-sm text-slate-600 underline">Sync Gateway</button>
                            {errors.sync && <span className="ml-2 text-sm text-red-600">{errors.sync}</span>}
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[1080px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">From (Mobile)</th>
                            <th className="px-4 py-2">To (Sender ID / Number)</th>
                            <th className="px-4 py-2">Matched User</th>
                            <th className="px-4 py-2">Message Content</th>
                            <th className="px-4 py-2">Gateway</th>
                            <th className="px-4 py-2">Received At</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className={`border-b border-slate-100 align-top ${m.is_read ? '' : 'bg-emerald-50 font-medium'}`}>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${m.is_read ? 'bg-slate-100 text-slate-600' : 'bg-green-100 text-green-700'}`}>{m.is_read ? 'Read' : 'Unread'}</span></td>
                                <td className="px-4 py-2 whitespace-nowrap">{m.sender}</td>
                                <td className="px-4 py-2">{m.receiver}</td>
                                <td className="max-w-64 px-4 py-2 break-all">{m.user ? `${m.user.name} (${m.user.email})` : '—'}</td>
                                <td className="max-w-md px-4 py-2 whitespace-pre-wrap">{m.message}</td>
                                <td className="px-4 py-2">{m.gateway_type ?? gateway_name}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(m.received_at ?? m.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        {!m.is_read && (
                                            <Form action={`/admin/inbox/${m.id}/read`} method="post">
                                                <button type="submit" className="text-[#4876FF] underline">Mark read</button>
                                            </Form>
                                        )}
                                        <Form action={`/admin/inbox/${m.id}`} method="delete">
                                            <button type="submit" className="text-red-600 underline">Delete</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {messages.data.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-center text-slate-500">No messages in inbox.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />
        </Layout>
    );
}
