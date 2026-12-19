import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { NewsletterSubscriber, Paginator } from '../types';

interface Props {
    subscribers: Paginator<NewsletterSubscriber>;
    total: number;
    search: string;
}

export default function AdminNewsletters({ subscribers, total, search }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Newsletters">
            <p className="mb-4 text-sm text-slate-600">Total subscribers: <strong>{total}</strong></p>
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Form action="/admin/newsletters" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search} placeholder="Search by email" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/newsletters/delete-all', { ids: selected })}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Email</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {subscribers.data.map((s, i) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(s.id)} onChange={() => toggle(s.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="max-w-72 px-4 py-2 break-all">{s.email}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(s.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(s.status).toLowerCase() === 'pending' || String(s.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{s.status}</span></td>
                                <td className="px-4 py-2 whitespace-nowrap">{String(s.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                <td className="px-4 py-2">
                                    <button type="button" onClick={() => router.delete(`/admin/newsletters/${s.id}`)} className="text-red-600 underline">Delete</button>
                                </td>
                            </tr>
                        ))}
                        {subscribers.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No subscribers found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={subscribers.prev_page_url} next={subscribers.next_page_url} />
        </Layout>
    );
}
