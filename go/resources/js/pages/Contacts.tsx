import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Contact, ContactGroup, Paginator } from '../types';

interface Props {
    contacts: Paginator<Contact>;
    groups: Paginator<ContactGroup>;
}

export default function Contacts({ contacts, groups }: Props) {
    return (
        <Layout title="Contacts">
            <div className="mb-6 flex flex-wrap items-center gap-3 text-sm">
                <Form action="/contacts/import" method="post" encType="multipart/form-data" className="flex items-center gap-2">
                    {({ processing }) => (<>
                        <input type="file" name="file" accept=".csv,.xlsx" required className="text-sm" />
                        <button type="submit" disabled={processing} className={buttonClass}>Import (CSV/XLSX)</button>
                    </>)}
                </Form>
                <a href="/contacts/export" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">Export CSV</a>
                <a href="/contacts/export?format=xlsx" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">Export XLSX</a>
                <a href="/contacts/template" className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">Template</a>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Number</th>
                            <th className="px-4 py-2">Email</th>
                            <th className="px-4 py-2">Groups</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {contacts.data.map((c, i) => (
                            <tr key={c.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{(contacts.current_page - 1) * contacts.per_page + i + 1}</td>
                                <td className="px-4 py-2 font-medium">{c.name}</td>
                                <td className="px-4 py-2 whitespace-nowrap">{c.phone}</td>
                                <td className="px-4 py-2">{c.email ?? '—'}</td>
                                <td className="px-4 py-2">{c.groups?.map((g) => g.name).join(', ') || '—'}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${c.status === false ? 'bg-slate-200 text-slate-700' : 'bg-emerald-100 text-emerald-800'}`}>{c.status === false ? 'Deactive' : 'Active'}</span></td>
                                <td className="px-4 py-2">
                                    <Form action={`/contacts/${c.id}`} method="delete">
                                        <button type="submit" title="Delete" aria-label="Delete" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {contacts.data.length === 0 && (
                            <tr><td colSpan={7} className="px-4 py-6 text-center text-slate-500">No contact found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={contacts.prev_page_url} next={contacts.next_page_url} />

            <div className="mb-8 grid gap-4 lg:grid-cols-2">
                <div className={cardClass}>
                    <h2 className="mb-3 font-semibold">New Contact</h2>
                    <Form action="/contacts" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input name="name" required placeholder="Name" className={inputClass} />
                                {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                                <input name="phone" required placeholder="01XXXXXXXXX" className={inputClass} />
                                {errors.phone && <span className="text-sm text-red-600">{errors.phone}</span>}
                                <button type="submit" disabled={processing} className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Add Contact</button>
                            </>
                        )}
                    </Form>
                </div>
                <div className={cardClass}>
                    <h2 className="mb-3 font-semibold">New Group</h2>
                    <Form action="/contact-groups" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input name="name" required placeholder="Group name" className={inputClass} />
                                {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                                <button type="submit" disabled={processing} className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Create Group</button>
                            </>
                        )}
                    </Form>
                    <ul className="mt-4 space-y-1 text-sm">
                        {groups.data.map((g) => (
                            <li key={g.id} className="flex flex-wrap items-center justify-between gap-2">
                                <span>{g.name} ({g.contacts_count ?? 0} contacts)</span>
                                <Form action={`/contact-groups/${g.id}`} method="delete">
                                    <button type="submit" title="Delete" aria-label="Delete" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                </Form>
                            </li>
                        ))}
                    </ul>
                    <Pagination prev={groups.prev_page_url} next={groups.next_page_url} />
                </div>
            </div>

        </Layout>
    );
}
