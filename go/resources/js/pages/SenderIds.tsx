import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SenderId } from '../types';

export default function SenderIds({ senders, search = '' }: { senders: Paginator<SenderId>; search?: string }) {
    const offset = (senders.current_page - 1) * senders.per_page;
    return (
        <Layout title="Sender IDs">
            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Request New Sender ID</summary>
                <div className="mt-3 max-w-md rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/sender-ids" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required maxLength={11} placeholder="e.g. SoftCents" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <label className="flex items-center gap-2 text-sm">
                                <input name="masking" type="checkbox" value="true" /> Masking Sender ID
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>Send Request</button>
                        </>
                    )}
                </Form>
                </div>
            </details>
            <Form action="/sender-ids" method="get" className={`${cardClass} mb-4 flex flex-wrap gap-2`}>
                <input name="search" defaultValue={search} placeholder="Search by Sender ID" className={`${inputClass} min-w-48 flex-1`} />
                <button type="submit" className={buttonClass}>Search</button>
            </Form>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">Sender Id</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Type</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {senders.data.map((s, i) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{offset + i + 1}</td>
                                <td className="px-4 py-2 font-medium">{s.name}</td>
                                <td className="px-4 py-2">{new Date(s.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2"><span className="rounded-full bg-slate-200 px-2 py-0.5 text-xs font-medium text-slate-700">{s.masking ? 'Masking' : 'Non-Masking'}</span></td>
                                <td className="px-4 py-2">
                                    <span className={`rounded-full px-2 py-0.5 text-xs ${s.status === 'approved' ? 'bg-emerald-100 text-emerald-800' : s.status === 'rejected' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>
                                        {s.status}
                                    </span>
                                </td>
                                <td className="px-4 py-2">
                                    <Form action={`/sender-ids/${s.id}`} method="delete">
                                        <button type="submit" title="Delete" aria-label="Delete sender ID" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {senders.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No Sender ID found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={senders.prev_page_url} next={senders.next_page_url} />
        </Layout>
    );
}
