import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { ContactGroup, Paginator } from '../types';

export default function BulkContacts({ groups }: { groups: Paginator<ContactGroup> }) {
    return (
        <Layout title="Bulk Contacts">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <p className="mb-4 text-sm text-slate-600">
                    Import many contacts at once from a CSV/ODS/XLSX/XLS file. The first row is the header, then each row has Number, Name, Email.{' '}
                    <a href="/contacts/template" className="text-[#4876FF] underline">
                        Download Example File
                    </a>
                </p>
                <Form action="/contacts/import" method="post" encType="multipart/form-data" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Select Group
                                <select name="group_id" className={inputClass} defaultValue="">
                                    <option value="">— No group —</option>
                                    {groups.data.map((g) => (
                                        <option key={g.id} value={g.id}>
                                            {g.name} ({g.contacts_count ?? 0} contacts)
                                        </option>
                                    ))}
                                </select>
                                {errors.group_id && <span className="text-red-600">{errors.group_id}</span>}
                            </label>
                            <label className="block text-sm">
                                Upload file (.csv/.ods/.xlsx/.xls)
                                <input type="file" name="file" accept=".csv,.ods,.xlsx,.xls" required className={inputClass} />
                                {errors.file && <span className="text-red-600">{errors.file}</span>}
                            </label>
                            <label className="block text-sm">
                                Status
                                <select name="status" defaultValue="active" className={inputClass}>
                                    <option value="active">Active</option>
                                    <option value="deactive">Deactive</option>
                                </select>
                            </label>
                            <div className="flex flex-wrap items-center gap-3">
                                <button type="reset" className="rounded-md border border-slate-300 px-4 py-2 text-sm">
                                    Reset
                                </button>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Save
                                </button>
                                <Link href="/contacts/manage" className="text-sm text-[#4876FF] underline">
                                    Manage Contacts
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
