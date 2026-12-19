import { Link } from '@inertiajs/react';
import Layout from '../components/Layout';
import RolePermissionForm from '../components/RolePermissionForm';
import type { PermissionGroup, RoleInfo } from '../components/RolePermissionForm';

interface Props {
    role: RoleInfo;
    groups: PermissionGroup[];
    lock_reason: string;
}

export default function AdminRoleEdit({ role, groups, lock_reason }: Props) {
    return (
        <Layout title={`Update Role: ${role.label}`}>
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/roles" className="text-[#4876FF] underline">
                    ← Roles
                </Link>
                <Link href="/admin/permissions" className="text-[#4876FF] underline">
                    Permissions
                </Link>
            </div>
            <p className="mb-4 text-sm text-slate-600">
                {role.users_count} user(s) in this role · currently {role.count} permission(s) ·{' '}
                {role.locked ? 'locked' : role.customized ? 'DB set (edited)' : 'code default'}
            </p>
            <RolePermissionForm role={role} groups={groups} lockReason={lock_reason} />
        </Layout>
    );
}
