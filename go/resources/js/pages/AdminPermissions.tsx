import { Form, Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { RoleOption } from './AdminUserCreate';
import type { User } from '../types';

interface PermissionRow {
    permission: string;
    roles: string[];
}

interface Props {
    permissions: PermissionRow[];
    users: User[];
    roles: RoleOption[];
    actor_is_superadmin: boolean;
}

export default function AdminPermissions({ permissions, users, roles, actor_is_superadmin }: Props) {
    return (
        <Layout title="Permissions">
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/roles" className="text-[#4876FF] underline">
                    Roles
                </Link>
                <Link href="/admin/roles/create" className="text-[#4876FF] underline">
                    Add New Role
                </Link>
            </div>

            <div className={`${cardClass} mb-8 max-w-3xl`}>
                <h2 className="mb-3 font-semibold">Assigned Role</h2>
                <h3 className="mb-3 text-sm font-medium text-slate-600">Assign Role To User</h3>
                <Form action="/admin/permissions/assign-role" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-3 sm:grid-cols-2">
                                <div>
                                    <label className="mb-1 block text-sm">User</label>
                                    <select name="user_id" required defaultValue="" className={inputClass}>
                                        <option value="">-Select User-</option>
                                        {users.map((u) => (
                                            <option key={u.id} value={u.id}>
                                                {u.name} ({u.role}) — {u.email}
                                            </option>
                                        ))}
                                    </select>
                                    {errors.user_id && <span className="block text-sm text-red-600">{errors.user_id}</span>}
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Role</label>
                                    <select name="role" required defaultValue="" className={inputClass}>
                                        <option value="">-Select Role-</option>
                                        {roles
                                            .filter((r) => actor_is_superadmin || (r.name !== 'admin' && r.name !== 'superadmin'))
                                            .map((r) => (
                                                <option key={r.name} value={r.name}>
                                                    {r.label}
                                                    {r.custom ? ' (custom)' : ''}
                                                </option>
                                            ))}
                                    </select>
                                    {errors.role && <span className="block text-sm text-red-600">{errors.role}</span>}
                                </div>
                            </div>
                            <div className="flex flex-wrap gap-3">
                                <button type="reset" className="inline-flex items-center rounded border border-red-300 px-4 py-2 text-sm text-red-600">
                                    Reset
                                </button>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Save
                                </button>
                            </div>
                        </>
                    )}
                </Form>
                <p className="mt-3 text-sm text-slate-600">
                    To grant/revoke a single permission for a specific user, use the{' '}
                    <Link href="/admin/users" className="text-[#4876FF] underline">
                        All Users
                    </Link>{' '}
                    Edit page for that user.
                </p>
            </div>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[860px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">Permission</th>
                            <th className="px-4 py-2">Assigned Roles</th>
                        </tr>
                    </thead>
                    <tbody>
                        {permissions.map((row) => (
                            <tr key={row.permission} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2 font-mono text-xs">{row.permission}</td>
                                <td className="px-4 py-2">
                                    {row.roles.length > 0 ? (
                                        <span className="flex flex-wrap gap-1.5">
                                            {row.roles.map((label) => (
                                                <span key={label} className="rounded bg-[#ecf1f9] px-2 py-1 text-xs text-slate-700">
                                                    {label}
                                                </span>
                                            ))}
                                        </span>
                                    ) : (
                                        <span className="text-slate-400">No role</span>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
