import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SmsTemplate } from '../types';

export default function Templates({ templates, search }: { templates: Paginator<SmsTemplate>; search: string }) {
    const [selected, setSelected] = useState<number[]>([]);
    const [editing, setEditing] = useState<SmsTemplate | null>(null);
    const offset = (templates.current_page - 1) * templates.per_page;
    const allSelected = templates.data.length > 0 && selected.length === templates.data.length;

    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="SMS Templates">
            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Add New Template</summary>
                <div className="mt-3 max-w-xl rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/templates" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required maxLength={250} placeholder="Template name" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <select name="status" defaultValue="true" className={inputClass} aria-label="Status">
                                <option value="true">Active</option>
                                <option value="false">Deactive</option>
                            </select>
                            <textarea name="text" required rows={4} placeholder="SMS text (contents)" className={inputClass} />
                            {errors.text && <span className="text-sm text-red-600">{errors.text}</span>}
                            <div className="flex gap-3">
                                <button type="reset" className="rounded-md border border-slate-300 px-4 py-2 text-sm">Reset</button>
                                <button type="submit" disabled={processing} className={buttonClass}>Save</button>
                            </div>
                        </>
                    )}
                </Form>
                </div>
            </details>

            <Form action="/templates" method="get" className={`${cardClass} mb-4 flex flex-wrap gap-2`}>
                <input name="search" defaultValue={search} placeholder="Search by name or text" className={`${inputClass} min-w-48 flex-1`} />
                <button type="submit" className={buttonClass}>Search</button>
            </Form>

            <div className="mb-3 flex flex-wrap gap-4 text-sm">
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => {
                        if (confirm(`Delete selected ${selected.length} template(s)?`)) {
                            router.post('/templates/delete-all', { ids: selected }, { onSuccess: () => setSelected([]) });
                        }
                    }}
                    className="inline-flex items-center rounded-full border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 hover:bg-red-50 disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
                <Form action="/templates/delete-all" method="post">
                    <input type="hidden" name="all" value="true" />
                    <button type="submit" className="inline-flex items-center rounded-full border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 hover:bg-red-50">✕ Delete All Templates</button>
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">
                                <input
                                    type="checkbox"
                                    aria-label="Select all"
                                    checked={allSelected}
                                    onChange={(e) => setSelected(e.target.checked ? templates.data.map((t) => t.id) : [])}
                                />
                            </th>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">Template Name</th>
                            <th className="px-4 py-2">Contents</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {templates.data.map((t, i) => (
                            <tr key={t.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(t.id)} onChange={() => toggle(t.id)} />
                                </td>
                                <td className="px-4 py-2">{offset + i + 1}</td>
                                <td className="px-4 py-2 font-medium">{t.name}</td>
                                <td className="max-w-md px-4 py-2 whitespace-pre-wrap">{t.text}</td>
                                <td className="px-4 py-2">{new Date(t.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">
                                    <span className={`rounded-full px-2 py-0.5 text-xs ${t.status ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-700'}`}>
                                        {t.status ? 'Active' : 'Deactive'}
                                    </span>
                                </td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-wrap gap-3">
                                        <button type="button" onClick={() => setEditing(t)} title="Edit" aria-label="Edit template" className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                                            ✎ Edit
                                        </button>
                                        <Form action={`/templates/${t.id}/toggle-status`} method="post">
                                            <button type="submit" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">{t.status ? 'Close' : 'Activate'}</button>
                                        </Form>
                                        <Form action={`/templates/${t.id}`} method="delete">
                                            <button type="submit" title="Delete" aria-label="Delete template" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {templates.data.length === 0 && (
                            <tr>
                                <td colSpan={7} className="px-4 py-6 text-center text-slate-500">
                                    No template found.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={templates.prev_page_url} next={templates.next_page_url} />

            {editing && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" role="dialog" aria-modal="true">
                    <div className="w-full max-w-lg rounded-lg bg-white p-5 shadow-xl">
                        <h2 className="mb-3 font-semibold">Edit Template</h2>
                        <Form
                            action={`/templates/${editing.id}`}
                            method="put"
                            className="space-y-3"
                            onSuccess={() => setEditing(null)}
                        >
                            {({ errors, processing }) => (
                                <>
                                    <input name="name" required maxLength={250} defaultValue={editing.name} className={inputClass} />
                                    {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                                    <select name="status" defaultValue={editing.status ? 'true' : 'false'} className={inputClass} aria-label="Status">
                                        <option value="true">Active</option>
                                        <option value="false">Deactive</option>
                                    </select>
                                    <textarea name="text" required rows={4} defaultValue={editing.text} className={inputClass} />
                                    {errors.text && <span className="text-sm text-red-600">{errors.text}</span>}
                                    <div className="flex gap-3">
                                        <button type="button" onClick={() => setEditing(null)} className="rounded-md border border-slate-300 px-4 py-2 text-sm">
                                            Cancel
                                        </button>
                                        <button type="submit" disabled={processing} className={buttonClass}>Save</button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            )}
        </Layout>
    );
}
