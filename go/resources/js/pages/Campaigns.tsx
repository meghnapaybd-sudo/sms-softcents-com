import Layout, { Pagination } from '../components/Layout';
import type { Campaign, Paginator } from '../types';
import { CampaignTable } from './Dashboard';

export default function Campaigns({ campaigns }: { campaigns: Paginator<Campaign> }) {
    return (
        <Layout title="Campaigns">
            <CampaignTable campaigns={campaigns.data} />
            <Pagination prev={campaigns.prev_page_url} next={campaigns.next_page_url} />
        </Layout>
    );
}
