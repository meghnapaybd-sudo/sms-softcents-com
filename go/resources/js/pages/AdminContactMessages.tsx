import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { CmsItem, Paginator } from '../types';

interface Props {
    messages: Paginator<CmsItem>;
    unread: number;
    search: string;
    status: string;
}

export default function AdminContactMessages({ messages, unread, search, status }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Contact Messages">
            <p className="mb-4 text-sm text-slate-600">Unread messages: <strong>{unread}</strong></p>
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Form action="/admin/contact-messages" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search} placeholder="Search by subject or message" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Status</option>
                        <option value="unread">Unread</option>
                        <option value="read">Read</option>
                    </select>
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/contact-messages/delete-all', { ids: selected })}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            <div className="space-y-3">
                {messages.data.map((m) => (
                    <div key={m.id} className={`rounded-lg border border-t-4 bg-white p-4 ${m.status ? 'border-slate-200 border-t-[#4876FF]' : 'border-emerald-300 border-t-emerald-500'}`}>
                        <div className="flex items-start gap-3">
                            <input type="checkbox" checked={selected.includes(m.id)} onChange={() => toggle(m.id)} className="mt-1" />
                            <div className="flex-1">
                                <strong>{m.title}</strong>
                                {!m.status && <span className="ml-2 rounded-full bg-green-100 px-2 py-0.5 text-xs font-medium text-green-700">New</span>}
                                <span className="block text-xs text-slate-400">{String(m.created_at ?? '').slice(0, 16).replace('T', ' ')}</span>
                                <p className="mt-2 whitespace-pre-wrap text-sm text-slate-700">{m.body ?? ''}</p>
                            </div>
                            <div className="flex flex-col items-start gap-1 text-sm whitespace-nowrap">
                                {!m.status && (
                                    <button type="button" onClick={() => router.post(`/admin/contact-messages/${m.id}/read`)} className="text-[#4876FF] underline">
                                        Mark as read
                                    </button>
                                )}
                                <button type="button" onClick={() => router.delete(`/admin/contact-messages/${m.id}`)} className="text-red-600 underline">Delete</button>
                            </div>
                        </div>
                    </div>
                ))}
                {messages.data.length === 0 && <p className="text-slate-500">No contact messages found.</p>}
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />
        </Layout>
    );
}
