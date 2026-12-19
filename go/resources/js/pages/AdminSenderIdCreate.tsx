import { Link } from '@inertiajs/react';
import Layout from '../components/Layout';
import AdminSenderIdForm from '../components/AdminSenderIdForm';
import type { SmsGateway, User } from '../types';

export default function AdminSenderIdCreate({ users, gateways }: { users: User[]; gateways: SmsGateway[] }) {
    return (
        <Layout title="Create Senderid">
            <div className="mb-4 text-sm">
                <Link href="/admin/sender-ids" className="text-[#4876FF] underline">
                    ← Manage Senderids
                </Link>
            </div>
            <p className="mb-4 max-w-3xl text-sm text-slate-600">
                Create a Sender ID for any customer. Setting Status to Active approves it immediately.
            </p>
            <AdminSenderIdForm users={users} gateways={gateways} />
        </Layout>
    );
}
