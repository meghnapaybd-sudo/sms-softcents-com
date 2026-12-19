import { Link } from '@inertiajs/react';
import Layout from '../components/Layout';
import AdminCampaignGroupForm from '../components/AdminCampaignGroupForm';
import type { CampaignGroup } from '../components/AdminCampaignGroupForm';
import type { User } from '../types';

export default function AdminCampaignGroupEdit({ group, users }: { group: CampaignGroup; users: User[] }) {
    return (
        <Layout title={`Edit Campaign: ${group.name}`}>
            <div className="mb-4 text-sm">
                <Link href="/admin/campaign-groups" className="text-[#4876FF] underline">
                    ← Campaign Groups
                </Link>
            </div>
            <AdminCampaignGroupForm group={group} users={users} />
        </Layout>
    );
}
