import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { ContactGroup, Paginator } from '../types';

interface Props {
    groups: Paginator<ContactGroup>;
    search?: string;
}

export default function ManageGroups({ groups, search = '' }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const offset = (groups.current_page - 1) * groups.per_page;
    const allSelected = groups.data.length > 0 && selected.length === groups.data.length;
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Manage Groups">
            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Add New Group</summary>
                <div className="mt-3 rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/contact-groups" method="post" className="flex flex-wrap items-end gap-3">
                    {({ errors, processing }) => (
                        <>
                            <label className="min-w-48 flex-1 text-sm">
                                Group Name
                                <input name="name" required placeholder="Enter group name" className={inputClass} />
                                {errors.name && <span className="text-red-600">{errors.name}</span>}
                            </label>
                            <label className="text-sm">
                                Status
                                <select name="status" defaultValue="active" className={inputClass}>
                                    <option value="active">Active</option>
                                    <option value="deactive">Deactive</option>
                                </select>
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Create Group
                            </button>
                        </>
                    )}
                </Form>
                </div>
            </details>

            <div className={`${cardClass} mb-4 flex flex-wrap items-end gap-3`}>
                <Form action="/contact-groups" method="get" className="flex flex-wrap items-end gap-3">
                    {({ processing }) => (
                        <>
                            <label className="min-w-48 text-sm">
                                Search
                                <input name="search" defaultValue={search} placeholder="Search..." className={inputClass} />
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Search
                            </button>
                        </>
                    )}
                </Form>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => {
                        if (confirm(`Delete selected ${selected.length} group(s)?`)) {
                            router.post('/contact-groups/delete-all', { ids: selected }, { onSuccess: () => setSelected([]) });
                        }
                    }}
                    className="inline-flex items-center rounded-full border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 hover:bg-red-50 disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>

            {groups.data.length === 0 ? (
                <p className={`${cardClass} text-sm text-slate-600`}>No group found.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                    <table className="w-full min-w-[720px] text-left text-sm">
                        <thead className="border-b border-slate-300 bg-slate-200">
                            <tr>
                                <th className="px-4 py-2">
                                    <input
                                        type="checkbox"
                                        aria-label="Select all"
                                        checked={allSelected}
                                        onChange={(e) => setSelected(e.target.checked ? groups.data.map((g) => g.id) : [])}
                                    />
                                </th>
                                <th className="px-4 py-2">SL</th>
                                <th className="px-4 py-2">Group Name</th>
                                <th className="px-4 py-2">Contacts</th>
                                <th className="px-4 py-2">Created At</th>
                                <th className="px-4 py-2">Status</th>
                                <th className="px-4 py-2">Action</th>
                            </tr>
                        </thead>
                        <tbody>
                            {groups.data.map((g, i) => (
                                <tr key={g.id} className="border-b border-slate-100 align-top">
                                    <td className="px-4 py-2">
                                        <input type="checkbox" checked={selected.includes(g.id)} onChange={() => toggle(g.id)} />
                                    </td>
                                    <td className="px-4 py-2">{offset + i + 1}</td>
                                    <td className="px-4 py-2 font-medium">{g.name}</td>
                                    <td className="px-4 py-2">
                                        <Link href={`/contacts/manage?group_id=${g.id}`} className="text-[#4876FF] underline">
                                            {g.contacts_count ?? 0} contacts
                                        </Link>
                                    </td>
                                    <td className="px-4 py-2">{g.created_at ? new Date(g.created_at).toLocaleString() : '—'}</td>
                                    <td className="px-4 py-2">
                                        <span className={`rounded-full px-2 py-0.5 text-xs ${g.status === false ? 'bg-slate-200 text-slate-700' : 'bg-emerald-100 text-emerald-800'}`}>
                                            {g.status === false ? 'Deactive' : 'Active'}
                                        </span>
                                    </td>
                                    <td className="px-4 py-2">
                                        <Form action={`/contact-groups/${g.id}`} method="put" className="flex flex-wrap items-center gap-2">
                                            {({ processing }) => (
                                                <>
                                                    <input name="name" required defaultValue={g.name} className={`${inputClass} w-40`} aria-label="Group name" />
                                                    <select name="status" defaultValue={g.status === false ? 'deactive' : 'active'} className={inputClass} aria-label="Status">
                                                        <option value="active">Active</option>
                                                        <option value="deactive">Deactive</option>
                                                    </select>
                                                    <button type="submit" disabled={processing} className="shrink-0 inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                                                        ✓ Save
                                                    </button>
                                                </>
                                            )}
                                        </Form>
                                        <Form action={`/contact-groups/${g.id}`} method="delete" className="mt-1">
                                            <button type="submit" title="Delete" aria-label="Delete group" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">
                                                ✕ Delete
                                            </button>
                                        </Form>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination prev={groups.prev_page_url} next={groups.next_page_url} />
        </Layout>
    );
}
