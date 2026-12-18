import { Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass } from '../components/Layout';
import type { Campaign, Paginator } from '../types';
import { taka } from '../types';

interface Props {
    balance_paisa: number;
    campaigns: Paginator<Campaign>;
    stats: { messages_sent: number; delivered: number; contacts: number };
}

export default function Dashboard({ balance_paisa, campaigns, stats }: Props) {
    return (
        <Layout title="Dashboard">
            <div className="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">ব্যালেন্স</p>
                    <p className="mt-1 text-2xl font-bold">{taka(balance_paisa)}</p>
                </div>
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">পাঠানো SMS</p>
                    <p className="mt-1 text-2xl font-bold">{stats.messages_sent}</p>
                </div>
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">Delivered</p>
                    <p className="mt-1 text-2xl font-bold">{stats.delivered}</p>
                </div>
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">Contacts</p>
                    <p className="mt-1 text-2xl font-bold">{stats.contacts}</p>
                </div>
            </div>
            <Link href="/send" className={buttonClass}>নতুন SMS পাঠান</Link>
            <h2 className="mb-3 mt-8 text-lg font-bold">সাম্প্রতিক Campaign</h2>
            <CampaignTable campaigns={campaigns.data} />
            <Pagination prev={campaigns.prev_page_url} next={campaigns.next_page_url} />
        </Layout>
    );
}

export function CampaignTable({ campaigns }: { campaigns: Campaign[] }) {
    if (campaigns.length === 0) {
        return <p className="text-sm text-slate-600">এখনো কোনো campaign নেই।</p>;
    }
    return (
        <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
            <table className="w-full text-left text-sm">
                <thead className="border-b border-slate-200 bg-slate-50">
                    <tr>
                        <th className="px-4 py-2">ID</th>
                        <th className="px-4 py-2">Sender</th>
                        <th className="px-4 py-2">Message</th>
                        <th className="px-4 py-2">প্রাপক</th>
                        <th className="px-4 py-2">Segment</th>
                        <th className="px-4 py-2">খরচ</th>
                        <th className="px-4 py-2">Status</th>
                    </tr>
                </thead>
                <tbody>
                    {campaigns.map((c) => (
                        <tr key={c.id} className="border-b border-slate-100">
                            <td className="px-4 py-2">
                                <Link href={`/campaigns/${c.id}`} className="text-emerald-700 underline">#{c.id}</Link>
                            </td>
                            <td className="px-4 py-2">{c.sender_label}{c.masking ? ' (masking)' : ''}</td>
                            <td className="max-w-xs truncate px-4 py-2">{c.body}</td>
                            <td className="px-4 py-2">{c.recipient_count}</td>
                            <td className="px-4 py-2">{c.segments} ({c.encoding})</td>
                            <td className="px-4 py-2">{taka(c.total_cost_paisa)}</td>
                            <td className="px-4 py-2">{c.status}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
