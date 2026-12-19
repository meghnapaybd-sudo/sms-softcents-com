import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Contact, ContactGroup, Paginator } from '../types';

interface Props {
    contact: Contact;
    groups: Paginator<ContactGroup>;
}

export default function EditContact({ contact, groups }: Props) {
    const currentGroup = contact.groups?.[0]?.id ?? '';
    return (
        <Layout title="Edit Contact">
            <div className={`${cardClass} w-full max-w-3xl`}>
                <Form action={`/contacts/${contact.id}/edit`} method="put" className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                Select Group
                                <select name="group_id" className={inputClass} defaultValue={currentGroup}>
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
                                <input name="phone" required defaultValue={contact.phone} placeholder="Enter number" className={inputClass} />
                                {errors.phone && <span className="text-red-600">{errors.phone}</span>}
                            </label>
                            <label className="block text-sm">
                                Status
                                <select name="status" defaultValue={contact.status === false ? 'deactive' : 'active'} className={inputClass}>
                                    <option value="active">Active</option>
                                    <option value="deactive">Deactive</option>
                                </select>
                            </label>
                            <label className="block text-sm">
                                Username
                                <input name="name" defaultValue={contact.name} placeholder="Enter name here" className={inputClass} />
                                {errors.name && <span className="text-red-600">{errors.name}</span>}
                            </label>
                            <label className="block text-sm">
                                User E-mail
                                <input name="email" type="email" defaultValue={contact.email ?? ''} placeholder="Enter email here" className={inputClass} />
                            </label>
                            <div className="flex flex-wrap items-center gap-3">
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Update Contact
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
