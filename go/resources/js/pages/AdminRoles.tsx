import { Link, router } from '@inertiajs/react';
import Layout, { buttonClass, cardClass } from '../components/Layout';
import type { RoleInfo } from '../components/RolePermissionForm';

interface Props {
    roles: RoleInfo[];
    lock_reason: string;
}

export default function AdminRoles({ roles, lock_reason }: Props) {
    return (
        <Layout title="Roles">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <Link href="/admin/roles/create" className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">
                    Add New Role
                </Link>
                <Link href="/admin/permissions" className="text-sm text-[#4876FF] underline">
                    Permissions
                </Link>
            </div>
            <p className="mb-4 text-sm text-slate-600">
                Changing permission checkboxes on a role Edit page takes effect immediately. To change a specific user's permissions, go to{' '}
                <Link href="/admin/users" className="text-[#4876FF] underline">
                    All Users
                </Link>{' '}
                and open that user's Edit page — per-user overrides apply on top of the role set.
            </p>
            <p className="mb-6 rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                {lock_reason}
            </p>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Role</th>
                            <th className="px-4 py-2">Users</th>
                            <th className="px-4 py-2">Permissions</th>
                            <th className="px-4 py-2">Source</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {roles.map((r, i) => (
                            <tr key={r.name} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    <strong>{r.label}</strong>{' '}
                                    <span className="text-slate-500">({r.name})</span>
                                    {r.custom && <span className="ml-1 rounded bg-[#ecf1f9] px-1.5 py-0.5 text-xs">custom</span>}
                                    {r.locked && <span className="ml-1 rounded bg-amber-100 px-1.5 py-0.5 text-xs text-amber-900">locked</span>}
                                </td>
                                <td className="px-4 py-2">{r.users_count}</td>
                                <td className="px-4 py-2">
                                    {r.count}
                                    <span className="block max-w-xl truncate text-xs text-slate-400">
                                        {r.permissions.join(', ')}
                                    </span>
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className="rounded-full bg-[#ecf1f9] px-2 py-0.5 text-xs font-medium text-slate-700">{r.locked ? 'All permissions (locked)' : r.customized ? 'DB (edited)' : 'Default'}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-nowrap gap-3 whitespace-nowrap">
                                        <Link href={`/admin/roles/${r.name}/edit`} className="text-[#4876FF] underline">
                                            {r.locked ? 'View' : 'Edit'}
                                        </Link>
                                        {r.custom && r.users_count === 0 && (
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    if (confirm(`Delete the ${r.label} role?`)) {
                                                        router.delete(`/admin/roles/${r.name}`);
                                                    }
                                                }}
                                                className="text-red-600 underline"
                                            >
                                                Delete
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className={`${cardClass} mt-6`}>
                <h2 className="mb-2 font-semibold">How it works</h2>
                <ul className="list-disc space-y-1 pl-5 text-sm text-slate-600">
                    <li>Permissions for SP / SSP / Customer and custom roles can be changed from the Edit page.</li>
                    <li>Saving creates a role_permissions set in the DB, which then applies instead of the code default.</li>
                    <li>Reset removes the DB set and restores the code default.</li>
                    <li>Per-user permission overrides still apply on top of the role set.</li>
                </ul>
            </div>
        </Layout>
    );
}
