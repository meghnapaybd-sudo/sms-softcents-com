import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, inputClass } from '../components/Layout';
import type { BlogComment, Paginator } from '../types';

interface Props {
    comments: Paginator<BlogComment>;
    pending: number;
    search: string;
    status: string;
    blog_id: number;
}

export default function AdminComments({ comments, pending, search, status }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Blog Comments">
            <p className="mb-4 text-sm text-slate-600">Pending approval: <strong>{pending}</strong> comment(s).</p>
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Form action="/admin/comments" method="get" className="flex flex-1 flex-wrap gap-2">
                    <input name="search" defaultValue={search} placeholder="Search by name, email or comment" className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                    <select name="status" defaultValue={status} className={`${inputClass} sm:w-auto`}>
                        <option value="">All Status</option>
                        <option value="pending">Pending</option>
                        <option value="approved">Approved</option>
                    </select>
                    <button type="submit" className={buttonClass}>Search</button>
                </Form>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/comments/delete-all', { ids: selected })}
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
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Email</th>
                            <th className="px-4 py-2">Comment</th>
                            <th className="px-4 py-2">Blog</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {comments.data.map((c, i) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(c.id)} onChange={() => toggle(c.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2"><strong>{c.name}</strong></td>
                                <td className="max-w-56 px-4 py-2 break-all">{c.email}</td>
                                <td className="px-4 py-2">
                                    {c.comment_id ? <span className="ml-2 text-xs text-slate-500">reply</span> : null}
                                    <span className="block whitespace-pre-wrap">{c.comment}</span>
                                    <span className="block text-xs text-slate-400">{String(c.created_at ?? '').slice(0, 16).replace('T', ' ')}</span>
                                </td>
                                <td className="px-4 py-2">{c.blog?.title ?? `#${c.blog_id}`}</td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${c.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{c.status ? 'Approved' : 'Pending'}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-col items-start gap-1">
                                        <button type="button" onClick={() => router.post(`/admin/comments/${c.id}/toggle-status`)} className="text-[#4876FF] underline">
                                            {c.status ? 'Unapprove' : 'Approve'}
                                        </button>
                                        <button type="button" onClick={() => router.delete(`/admin/comments/${c.id}`)} className="text-red-600 underline">Delete</button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {comments.data.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-center text-slate-500">No comments found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={comments.prev_page_url} next={comments.next_page_url} />
        </Layout>
    );
}
