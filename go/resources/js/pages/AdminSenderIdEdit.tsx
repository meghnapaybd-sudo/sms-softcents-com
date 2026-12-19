import { Link } from '@inertiajs/react';
import Layout from '../components/Layout';
import AdminSenderIdForm from '../components/AdminSenderIdForm';
import type { SenderId, SmsGateway, User } from '../types';

interface Props {
    sender: SenderId;
    owner?: User | null;
    users: User[];
    gateways: SmsGateway[];
}

export default function AdminSenderIdEdit({ sender, owner, users, gateways }: Props) {
    return (
        <Layout title={`Edit Senderid: ${sender.name}`}>
            <div className="mb-4 text-sm">
                <Link href="/admin/sender-ids" className="text-[#4876FF] underline">
                    ← Manage Senderids
                </Link>
            </div>
            {owner && (
                <p className="mb-4 max-w-3xl rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                    Warning: Currently Assigned! This Sender ID is currently assigned to <strong>{owner.name}</strong> ({owner.email}). Change the Customer dropdown to reassign it to another customer.
                </p>
            )}
            <AdminSenderIdForm sender={sender} users={users} gateways={gateways} />
        </Layout>
    );
}
