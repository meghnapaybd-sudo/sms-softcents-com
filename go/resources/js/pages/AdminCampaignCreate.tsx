import { Link } from '@inertiajs/react';
import Layout from '../components/Layout';
import AdminCampaignGroupForm from '../components/AdminCampaignGroupForm';
import type { User } from '../types';

export default function AdminCampaignCreate({ users }: { users: User[] }) {
    return (
        <Layout title="Create Campaign">
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/campaign-groups" className="text-[#4876FF] underline">
                    Campaign Groups
                </Link>
                <Link href="/admin/campaign-requests" className="text-[#4876FF] underline">
                    Campaign Requests
                </Link>
            </div>
            <p className="mb-4 max-w-3xl text-sm text-slate-600">
                Save the campaign name and numbers list. Saving here does not send any SMS or deduct balance.
            </p>
            <AdminCampaignGroupForm users={users} />
        </Layout>
    );
}
