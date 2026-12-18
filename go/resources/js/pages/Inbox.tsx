import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { InboxMessage, Paginator } from '../types';

export default function Inbox({ messages, unread, search, unreadOnly }: {
    messages: Paginator<InboxMessage>; unread: number; search: string; unreadOnly: boolean;
}) {
    return (
        <Layout title="Inbox">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <span className="text-sm text-slate-600">অপঠিত: <strong>{unread}</strong></span>
                <Form action="/inbox" method="get" className="flex max-w-xl flex-1 gap-2">
                    <input name="search" defaultValue={search} placeholder="sender, receiver বা লেখা দিয়ে খুঁজুন" className={inputClass} />
                    <label className="flex items-center gap-1 text-sm">
                        <input name="unread" type="checkbox" value="1" defaultChecked={unreadOnly} /> শুধু অপঠিত
                    </label>
                    <button type="submit" className={buttonClass}>খুঁজুন</button>
                </Form>
                <Form action="/inbox/read-all" method="post">
                    <button type="submit" className="text-sm text-emerald-700 underline">সব পড়া হয়েছে</button>
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">Sender</th>
                            <th className="px-4 py-2">Receiver</th>
                            <th className="px-4 py-2">Message</th>
                            <th className="px-4 py-2">সময়</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className={`border-b border-slate-100 align-top ${m.is_read ? '' : 'bg-emerald-50 font-medium'}`}>
                                <td className="px-4 py-2">{m.sender}</td>
                                <td className="px-4 py-2">{m.receiver}</td>
                                <td className="max-w-md px-4 py-2 whitespace-pre-wrap">{m.message}</td>
                                <td className="px-4 py-2">{m.received_at ?? m.created_at}</td>
                                <td className="px-4 py-2">
                                    <div className="flex gap-3">
                                        {!m.is_read && (
                                            <Form action={`/inbox/${m.id}/read`} method="post">
                                                <button type="submit" className="text-emerald-700 underline">পড়েছি</button>
                                            </Form>
                                        )}
                                        <Form action={`/inbox/${m.id}`} method="delete">
                                            <button type="submit" className="text-red-600 underline">মুছুন</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {messages.data.length === 0 && (
                            <tr><td colSpan={5} className="px-4 py-6 text-center text-slate-500">Inbox-এ কোনো message নেই।</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />
        </Layout>
    );
}
