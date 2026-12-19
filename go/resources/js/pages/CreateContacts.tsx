import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { ContactGroup, Paginator } from '../types';

export default function CreateContacts({ groups }: { groups: Paginator<ContactGroup> }) {
    return (
        <Layout title="Create Contacts">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <Form action="/contacts/create" method="post" className="space-y-4">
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
                                Number <span className="text-red-600">*</span>
                                <input name="phone" required placeholder="Enter number (01XXXXXXXXX)" className={inputClass} />
                                {errors.phone && <span className="text-red-600">{errors.phone}</span>}
                            </label>
                            <label className="block text-sm">
                                Status
                                <select name="status" defaultValue="active" className={inputClass}>
                                    <option value="active">Active</option>
                                    <option value="deactive">Deactive</option>
                                </select>
                            </label>
                            <label className="block text-sm">
                                Username
                                <input name="name" placeholder="Enter name here" className={inputClass} />
                                {errors.name && <span className="text-red-600">{errors.name}</span>}
                            </label>
                            <label className="block text-sm">
                                User E-mail
                                <input name="email" type="email" placeholder="Enter email here" className={inputClass} />
                            </label>
                            <div className="flex flex-wrap items-center gap-3">
                                <button type="reset" className="rounded-md border border-slate-300 px-4 py-2 text-sm">
                                    Reset
                                </button>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Save
                                </button>
                                <Link href="/contacts/manage" className="text-sm text-[#4876FF] underline">
                                    Manage List
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
