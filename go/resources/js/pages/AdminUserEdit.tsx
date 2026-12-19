import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { User } from '../types';
import { taka } from '../types';

interface EditUser extends User {
    company_name?: string | null;
    allow_api?: boolean;
}

interface Props {
    user: EditUser;
    parents: User[];
    roles?: { name: string; label: string; custom: boolean }[];
    all_permissions: string[];
    role_permissions: string[];
    effective_permissions: string[];
    overrides: Record<string, boolean>;
    notes?: string | null;
    is_admin_target: boolean;
    actor_is_superadmin: boolean;
    is_self: boolean;
}

function FieldError({ message }: { message?: string }) {
    return message ? <span className="block text-sm text-red-600">{message}</span> : null;
}

export default function AdminUserEdit({
    user, parents, roles, all_permissions, role_permissions, effective_permissions, notes,
    overrides, is_admin_target, actor_is_superadmin, is_self,
}: Props) {
    return (
        <Layout title={`Edit User: ${user.name}`}>
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/users" className="text-[#4876FF] underline">← All Users</Link>
                <Link href={`/admin/users/${user.id}`} className="text-[#4876FF] underline">Show (Overview)</Link>
                <Link href="/admin/tariffs" className="text-[#4876FF] underline">Tariff List</Link>
                <Link href="/admin/roles" className="text-[#4876FF] underline">Roles &amp; Permissions</Link>
            </div>
            <p className="mb-6 text-sm text-slate-600 break-all">
                {user.email} · Role: <strong>{user.role}</strong> · Balance: <strong>{taka(user.balance_paisa)}</strong>
                {' '}(balance cannot be changed here — use Billing)
            </p>

            <div className={`${cardClass} mb-8 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Account Information</h2>
                <Form action={`/admin/users/${user.id}`} method="put" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="mb-1 block text-sm">Name</label>
                                    <input name="name" required defaultValue={user.name} className={inputClass} />
                                    <FieldError message={errors.name} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Email</label>
                                    <input name="email" type="email" required defaultValue={user.email} className={inputClass} />
                                    <FieldError message={errors.email} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Phone</label>
                                    <input name="phone" defaultValue={user.phone ?? ''} placeholder="01XXXXXXXXX" className={inputClass} />
                                    <FieldError message={errors.phone} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Username</label>
                                    <input name="username" defaultValue={user.username ?? ''} className={inputClass} />
                                    <FieldError message={errors.username} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Company / Brand Name</label>
                                    <input name="company_name" defaultValue={user.company_name ?? ''} className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Parent Reseller (SP / SSP)</label>
                                    <select name="parent_id" defaultValue={String(user.parent_id ?? 0)} className={inputClass}>
                                        <option value="0">None (Direct Under Super Admin)</option>
                                        {parents.filter((p) => p.id !== user.id).map((p) => (
                                            <option key={p.id} value={p.id}>{p.name} ({p.role}) — {p.email}</option>
                                        ))}
                                    </select>
                                    <FieldError message={errors.parent_id} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Role{is_self && ' (cannot change your own)'}</label>
                                    <select name="role" defaultValue={user.role} className={inputClass}>
                                        <option value="customer">Customer</option>
                                        <option value="ssp">SSP (Sub-Reseller)</option>
                                        <option value="sp">SP (Reseller)</option>
                                        {(roles ?? [])
                                            .filter((r) => r.custom)
                                            .map((r) => (
                                                <option key={r.name} value={r.name}>
                                                    {r.label} (custom)
                                                </option>
                                            ))}
                                        {(actor_is_superadmin || user.role === 'admin') && <option value="admin">Admin</option>}
                                        {(actor_is_superadmin || user.role === 'superadmin') && <option value="superadmin">Superadmin</option>}
                                    </select>
                                    <FieldError message={errors.role} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Status{is_self && ' (cannot change your own)'}</label>
                                    <select name="status" defaultValue={user.status ?? 'active'} className={inputClass}>
                                        <option value="active">Active</option>
                                        <option value="pending">Pending</option>
                                        <option value="suspend">Suspend</option>
                                    </select>
                                    <FieldError message={errors.status} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Masking rate (paisa/SMS)</label>
                                    <input name="masking_rate_paisa" type="number" min="0" max="10000" defaultValue={user.masking_rate_paisa ?? 0} className={inputClass} />
                                    <FieldError message={errors.masking_rate_paisa} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Non-masking rate (paisa/SMS)</label>
                                    <input name="non_masking_rate_paisa" type="number" min="0" max="10000" defaultValue={user.non_masking_rate_paisa ?? 0} className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Allow Api?</label>
                                    <select name="allow_api" defaultValue={user.allow_api === false ? 'false' : 'true'} className={inputClass}>
                                        <option value="true">Yes</option>
                                        <option value="false">No</option>
                                    </select>
                                </div>

                                <div>
                                    <label className="mb-1 block text-sm">White Label Title</label>
                                    <input name="white_label_title" defaultValue={user.white_label_title ?? ''} placeholder="Enter Portal Title" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Image (path/URL)</label>
                                    <input name="image" defaultValue={user.image ?? ''} placeholder="uploads/... or https://..." className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Balance</label>
                                    <input readOnly value={taka(user.balance_paisa)} className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Low balance alert (paisa)</label>
                                    <input name="low_blnc_alrt_paisa" type="number" min="0" defaultValue={user.low_blnc_alrt_paisa ?? 0} placeholder="Enter low balance alert" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Address</label>
                                    <input name="address" defaultValue={user.address ?? ''} placeholder="Enter address here" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Notes</label>
                                    <input name="notes" defaultValue={notes ?? ''} placeholder="Enter notes here" className={inputClass} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">New Password (leave blank to keep current)</label>
                                    <input name="password" type="password" placeholder="Minimum 8 characters" className={inputClass} />
                                    <FieldError message={errors.password} />
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Confirm Password</label>
                                    <input name="password_confirmation" type="password" className={inputClass} />
                                    <FieldError message={errors.password_confirmation} />
                                </div>
                            </div>
                            <button type="submit" disabled={processing} className={buttonClass}>Save</button>
                        </>
                    )}
                </Form>
            </div>

            <div className={`${cardClass} mb-8 max-w-3xl`}>
                <h2 className="mb-1 font-semibold">Tariff (rates only)</h2>
                <p className="mb-3 text-sm text-slate-600">
                    Current: masking {user.masking_rate_paisa ?? 0} paisa ({taka(user.masking_rate_paisa ?? 0)}),
                    non-masking {user.non_masking_rate_paisa ?? 0} paisa ({taka(user.non_masking_rate_paisa ?? 0)}) per SMS.
                </p>
                <Form action={`/admin/users/${user.id}/tariff`} method="put" className="flex flex-wrap items-end gap-3">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="mb-1 block text-sm">Masking (paisa)</label>
                                <input name="masking_rate_paisa" type="number" min="0" max="10000" required defaultValue={user.masking_rate_paisa ?? 0} className={inputClass} />
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">Non-masking (paisa)</label>
                                <input name="non_masking_rate_paisa" type="number" min="0" max="10000" required defaultValue={user.non_masking_rate_paisa ?? 0} className={inputClass} />
                            </div>
                            <button type="submit" disabled={processing} className={buttonClass}>Rate update</button>
                            <FieldError message={errors.masking_rate_paisa} />
                        </>
                    )}
                </Form>
            </div>

            <div className={cardClass}>
                <h2 className="mb-1 font-semibold">Permission (per-user)</h2>
                {is_admin_target ? (
                    <p className="text-sm text-slate-600">
                        Admin/Superadmin have all permissions ({all_permissions.length}) — per-user overrides do not apply here. To reduce permissions, first change the role to SP/SSP/Customer.
                    </p>
                ) : (
                    <>
                        <p className="mb-4 text-sm text-slate-600">
                            Role ({user.role}) gives {role_permissions.length}, with overrides {effective_permissions.length} are now effective. Grant = allow even if not in role, Revoke = block even if in role, Default = follow role.
                        </p>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[900px] text-left text-sm">
                                <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                    <tr>
                                        <th className="px-3 py-2">Permission</th>
                                        <th className="px-3 py-2">In Role?</th>
                                        <th className="px-3 py-2">Effective Now?</th>
                                        <th className="px-3 py-2">Override</th>
                                        <th className="px-3 py-2"></th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {all_permissions.map((perm) => {
                                        const inRole = role_permissions.includes(perm);
                                        const effective = effective_permissions.includes(perm);
                                        const hasOverride = perm in overrides;
                                        return (
                                            <tr key={perm} className="border-b border-slate-100">
                                                <td className="px-3 py-2 font-mono text-xs">{perm}</td>
                                                <td className="px-3 py-2">{inRole ? 'Yes' : 'No'}</td>
                                                <td className="px-3 py-2">
                                                    <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${effective ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>
                                                        {effective ? 'On' : 'Off'}
                                                    </span>
                                                </td>
                                                <td className="px-3 py-2">
                                                    {hasOverride ? (overrides[perm] ? 'Granted' : 'Revoked') : '—'}
                                                </td>
                                                <td className="px-3 py-2">
                                                    <div className="flex flex-wrap gap-2">
                                                        {!effective && (
                                                            <Form action={`/admin/users/${user.id}/permissions`} method="post">
                                                                <input type="hidden" name="permission" value={perm} />
                                                                <input type="hidden" name="granted" value="true" />
                                                                <button type="submit" className="text-[#4876FF] underline">Grant</button>
                                                            </Form>
                                                        )}
                                                        {effective && (
                                                            <Form action={`/admin/users/${user.id}/permissions`} method="post">
                                                                <input type="hidden" name="permission" value={perm} />
                                                                <input type="hidden" name="granted" value="false" />
                                                                <button type="submit" className="text-red-700 underline">Revoke</button>
                                                            </Form>
                                                        )}
                                                        {hasOverride && (
                                                            <Form action={`/admin/users/${user.id}/permissions`} method="post">
                                                                <input type="hidden" name="permission" value={perm} />
                                                                <input type="hidden" name="granted" value="default" />
                                                                <button type="submit" className="text-slate-600 underline">Default</button>
                                                            </Form>
                                                        )}
                                                    </div>
                                                </td>
                                            </tr>
                                        );
                                    })}
                                </tbody>
                            </table>
                        </div>
                        {Object.keys(overrides).length > 0 && (
                            <Form action={`/admin/users/${user.id}/permissions/reset`} method="post" className="mt-4">
                                <button type="submit" className="text-sm text-red-700 underline">
                                    Remove all overrides and return to role default
                                </button>
                            </Form>
                        )}
                    </>
                )}
            </div>
        </Layout>
    );
}
