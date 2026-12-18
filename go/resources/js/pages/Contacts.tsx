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
                <a href="/contacts/export" className="underline">Export CSV</a>
                <a href="/contacts/export?format=xlsx" className="underline">Export XLSX</a>
                <a href="/contacts/template" className="underline">Template</a>
            </div>
            <div className="mb-8 grid gap-4 lg:grid-cols-2">
                <div className={cardClass}>
                    <h2 className="mb-3 font-semibold">নতুন Contact</h2>
                    <Form action="/contacts" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input name="name" required placeholder="নাম" className={inputClass} />
                                {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                                <input name="phone" required placeholder="01XXXXXXXXX" className={inputClass} />
                                {errors.phone && <span className="text-sm text-red-600">{errors.phone}</span>}
                                <button type="submit" disabled={processing} className={buttonClass}>যোগ করুন</button>
                            </>
                        )}
                    </Form>
                </div>
                <div className={cardClass}>
                    <h2 className="mb-3 font-semibold">নতুন Group</h2>
                    <Form action="/contact-groups" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input name="name" required placeholder="Group-এর নাম" className={inputClass} />
                                {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                                <button type="submit" disabled={processing} className={buttonClass}>Group বানান</button>
                            </>
                        )}
                    </Form>
                    <ul className="mt-4 space-y-1 text-sm">
                        {groups.data.map((g) => (
                            <li key={g.id} className="flex items-center justify-between">
                                <span>{g.name} ({g.contacts_count ?? 0} জন)</span>
                                <Form action={`/contact-groups/${g.id}`} method="delete">
                                    <button type="submit" className="text-red-600 underline">মুছুন</button>
                                </Form>
                            </li>
                        ))}
                    </ul>
                    <Pagination prev={groups.prev_page_url} next={groups.next_page_url} />
                </div>
            </div>

            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">নাম</th>
                            <th className="px-4 py-2">নম্বর</th>
                            <th className="px-4 py-2">Groups</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {contacts.data.map((c) => (
                            <tr key={c.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{c.name}</td>
                                <td className="px-4 py-2">{c.phone}</td>
                                <td className="px-4 py-2">{c.groups?.map((g) => g.name).join(', ')}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/contacts/${c.id}`} method="delete">
                                        <button type="submit" className="text-red-600 underline">মুছুন</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={contacts.prev_page_url} next={contacts.next_page_url} />
        </Layout>
    );
}
