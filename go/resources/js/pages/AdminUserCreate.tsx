import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { User } from '../types';

export interface RoleOption {
    name: string;
    label: string;
    custom: boolean;
}

interface Props {
    preset_role: string;
    preset_label: string;
    parents: User[];
    roles: RoleOption[];
    actor_is_superadmin: boolean;
}

function FieldError({ message }: { message?: string }) {
    return message ? <span className="block text-sm text-red-600">{message}</span> : null;
}

/** Create Reseller (SP) / Sub Reseller (SSP) / Customer / Staff —
 * one form, role preset by the menu link (?users=sp|ssp|user|admin). */
export default function AdminUserCreate({ preset_role, preset_label, parents, roles, actor_is_superadmin }: Props) {
    const staffPreset = preset_role === 'admin' || preset_role === 'superadmin';
    return (
        <Layout title={preset_label}>
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/users/create?users=sp" className="text-[#4876FF] underline">
                    Create Reseller (SP)
                </Link>
                <Link href="/admin/users/create?users=ssp" className="text-[#4876FF] underline">
                    Create Sub Reseller (SSP)
                </Link>
                <Link href="/admin/users/create?users=user" className="text-[#4876FF] underline">
                    Create Customer
                </Link>
                <Link href="/admin/users/create?users=admin" className="text-[#4876FF] underline">
                    Create Staff
                </Link>
                <Link href="/admin/users" className="text-slate-600 underline">
                    All Users
                </Link>
            </div>

            {staffPreset && !actor_is_superadmin && (
                <p className="mb-4 max-w-3xl rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                    Only a superadmin can create Staff (Admin) accounts. As an admin you can create SP/SSP/Customer accounts.
                </p>
            )}

            <div className={`${cardClass} max-w-3xl`}>
                <h2 className="mb-3 font-semibold">{preset_label}</h2>
                <Form action="/admin/users" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="mb-1 block text-sm">Name *</label>
                                    <input name="name" required placeholder="Enter Name" className={inputClass} />
                                    <FieldError message={errors.name} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">E-mail *</label>
                                    <input name="email" type="email" required placeholder="Enter Email Address" className={inputClass} />
                                    <FieldError message={errors.email} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Phone</label>
                                    <input name="phone" placeholder="Enter Phone Number (01XXXXXXXXX)" className={inputClass} />
                                    <FieldError message={errors.phone} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Username</label>
                                    <input name="username" placeholder="Enter unique username" className={inputClass} />
                                    <FieldError message={errors.username} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Company / Brand Name</label>
                                    <input name="company_name" placeholder="Enter Company Name" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Parent Reseller (SP / SSP)</label>
                                    <select name="parent_id" defaultValue="0" className={inputClass}>
                                        <option value="0">None (Direct Under Super Admin)</option>
                                        {parents.map((p) => (
                                            <option key={p.id} value={p.id}>
                                                {p.name} ({p.role}) — {p.email}
                                            </option>
                                        ))}
                                    </select>
                                    <FieldError message={errors.parent_id} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Role *</label>
                                    <select name="role" defaultValue={preset_role} className={inputClass}>
                                        {roles
                                            .filter((r) => actor_is_superadmin || (r.name !== 'admin' && r.name !== 'superadmin') || r.name === preset_role)
                                            .map((r) => (
                                                <option key={r.name} value={r.name}>
                                                    {r.label}
                                                    {r.custom ? ' (custom)' : ''}
                                                </option>
                                            ))}
                                    </select>
                                    <FieldError message={errors.role} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Status</label>
                                    <select name="status" defaultValue="active" className={inputClass}>
                                        <option value="active">Active</option>
                                        <option value="pending">Pending</option>
                                        <option value="suspend">Suspend</option>
                                    </select>
                                    <FieldError message={errors.status} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Masking Rate (paisa/SMS)</label>
                                    <input name="masking_rate_paisa" type="number" min="0" max="10000" defaultValue="0" className={inputClass} />
                                    <FieldError message={errors.masking_rate_paisa} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Non-Masking Rate (paisa/SMS)</label>
                                    <input name="non_masking_rate_paisa" type="number" min="0" max="10000" defaultValue="0" className={inputClass} />
                                    <FieldError message={errors.non_masking_rate_paisa} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Allow Api?</label>
                                    <select name="allow_api" defaultValue="true" className={inputClass}>
                                        <option value="true">Yes</option>
                                        <option value="false">No</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="mb-1 block text-sm">White Label Title</label>
                                    <input name="white_label_title" placeholder="Enter Portal Title" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Image (path/URL)</label>
                                    <input name="image" placeholder="uploads/... or https://..." className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Initial Balance (paisa)</label>
                                    <input name="balance_paisa" type="number" min="0" defaultValue="0" placeholder="Enter balance here" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Low balance alert (paisa)</label>
                                    <input name="low_blnc_alrt_paisa" type="number" min="0" defaultValue="0" placeholder="Enter low balance alert" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Address</label>
                                    <input name="address" placeholder="Enter address here" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Notes</label>
                                    <input name="notes" placeholder="Enter notes here" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Password *</label>
                                    <input name="password" type="password" required placeholder="Enter Password (minimum 8 characters)" className={inputClass} />
                                    <FieldError message={errors.password} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Confirm password *</label>
                                    <input name="password_confirmation" type="password" required placeholder="Enter Confirm password" className={inputClass} />
                                    <FieldError message={errors.password_confirmation} />
                                </div>
                            </div>
                            <div className="flex flex-wrap gap-3">
                                <button type="submit" disabled={processing} className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">
                                    Save
                                </button>
                                <Link href="/admin/users" className="inline-flex items-center text-sm text-slate-600 underline">
                                    Cancel
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
