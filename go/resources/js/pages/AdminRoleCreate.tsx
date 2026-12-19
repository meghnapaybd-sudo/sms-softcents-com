import { Link } from '@inertiajs/react';
import Layout from '../components/Layout';
import RolePermissionForm from '../components/RolePermissionForm';
import type { PermissionGroup } from '../components/RolePermissionForm';

export default function AdminRoleCreate({ groups }: { groups: PermissionGroup[] }) {
    return (
        <Layout title="Add New Role">
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/roles" className="text-[#4876FF] underline">
                    ← Roles
                </Link>
                <Link href="/admin/permissions" className="text-[#4876FF] underline">
                    Permissions
                </Link>
            </div>
            <RolePermissionForm groups={groups} />
        </Layout>
    );
}
