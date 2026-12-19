import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Contact, ContactGroup, Paginator } from '../types';

interface Props {
    contacts: Paginator<Contact>;
    groups: Paginator<ContactGroup>;
    search?: string;
    group_id?: number;
}

export default function ManageContacts({ contacts, groups, search = '', group_id = 0 }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const offset = (contacts.current_page - 1) * contacts.per_page;
    const allSelected = contacts.data.length > 0 && selected.length === contacts.data.length;
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    return (
        <Layout title="Manage Contacts">
            <div className={`${cardClass} mb-6`}>
                <Form action="/contacts/manage" method="get" className="flex flex-wrap items-end gap-3">
                    {({ processing }) => (
                        <>
                            <label className="min-w-48 flex-1 text-sm">
                                Search
                                <input name="search" defaultValue={search} placeholder="Search..." className={inputClass} />
                            </label>
                            <label className="text-sm">
                                Group
                                <select name="group_id" defaultValue={group_id || ''} className={inputClass}>
                                    <option value="">All groups</option>
                                    {groups.data.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Search
                            </button>
                            <Link href="/contacts/create" className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">
                                + Add New Contact
                            </Link>
                            <Link href="/bulk-contacts" className="text-sm text-[#4876FF] underline">
                                Bulk Contacts
                            </Link>
                        </>
                    )}
                </Form>
            </div>

            <button
                type="button"
                disabled={selected.length === 0}
                onClick={() => {
                    if (confirm(`Delete selected ${selected.length} contact(s)?`)) {
                        router.post('/contacts/delete-all', { ids: selected }, { onSuccess: () => setSelected([]) });
                    }
                }}
                className="mb-3 inline-flex items-center rounded-full border border-red-300 px-3 py-1.5 text-sm font-medium text-red-600 hover:bg-red-50 disabled:opacity-40"
            >
                Delete Selected ({selected.length})
            </button>

            {contacts.data.length === 0 ? (
                <p className={`${cardClass} text-sm text-slate-600`}>No contact found.</p>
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
                                        onChange={(e) => setSelected(e.target.checked ? contacts.data.map((c) => c.id) : [])}
                                    />
                                </th>
                                <th className="px-4 py-2">SL</th>
                                <th className="px-4 py-2">Group Name</th>
                                <th className="px-4 py-2">Number</th>
                                <th className="px-4 py-2">Name</th>
                                <th className="px-4 py-2">Email</th>
                                <th className="px-4 py-2">Status</th>
                                <th className="px-4 py-2">Action</th>
                            </tr>
                        </thead>
                        <tbody>
                            {contacts.data.map((c, i) => (
                                <tr key={c.id} className="border-b border-slate-100">
                                    <td className="px-4 py-2">
                                        <input type="checkbox" checked={selected.includes(c.id)} onChange={() => toggle(c.id)} />
                                    </td>
                                    <td className="px-4 py-2">{offset + i + 1}</td>
                                    <td className="px-4 py-2">{c.groups?.map((g) => g.name).join(', ') || '—'}</td>
                                    <td className="px-4 py-2">{c.phone}</td>
                                    <td className="px-4 py-2">{c.name}</td>
                                    <td className="px-4 py-2">{c.email ?? '—'}</td>
                                    <td className="px-4 py-2">
                                        <span className={`rounded-full px-2 py-0.5 text-xs ${c.status === false ? 'bg-slate-200 text-slate-700' : 'bg-emerald-100 text-emerald-800'}`}>
                                            {c.status === false ? 'Deactive' : 'Active'}
                                        </span>
                                    </td>
                                    <td className="px-4 py-2">
                                        <div className="flex flex-wrap gap-2">
                                            <Link href={`/contacts/${c.id}/edit`} title="Edit" aria-label="Edit contact" className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                                                ✎ Edit
                                            </Link>
                                            <Form action={`/contacts/${c.id}`} method="delete">
                                                <button type="submit" title="Delete" aria-label="Delete contact" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">
                                                    ✕ Delete
                                                </button>
                                            </Form>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination prev={contacts.prev_page_url} next={contacts.next_page_url} />
        </Layout>
    );
}
