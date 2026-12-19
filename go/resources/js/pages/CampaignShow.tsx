import { Link } from '@inertiajs/react';
import Layout, { Pagination, cardClass } from '../components/Layout';
import type { Campaign, Paginator, SmsMessage } from '../types';
import { taka } from '../types';

interface Props {
    campaign: Campaign;
    messages: Paginator<SmsMessage>;
}

export default function CampaignShow({ campaign, messages }: Props) {
    return (
        <Layout title={campaign.name ? `Campaign — ${campaign.name}` : `Campaign #${campaign.id}`}>
            <div className={`${cardClass} mb-6`}>
                <p className="text-sm text-slate-600">
                    Sender: {campaign.sender_label}{campaign.masking ? ' (masking)' : ''} · {campaign.recipient_count} recipients ·{' '}
                    {campaign.segments} segment ({campaign.encoding}) · Cost {taka(campaign.total_cost_paisa)} · {campaign.status}
                </p>
                <p className="mt-3 whitespace-pre-wrap">{campaign.body}</p>
                <Link href="/campaigns" className="mt-3 inline-block text-sm text-[#4876FF] underline">← Back to Manage Campaigns</Link>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">Number</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">DLR</th>
                            <th className="px-4 py-2">Cost</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{m.recipient}</td>
                                <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${m.status === 'approved' || m.status === 'completed' || m.status === 'delivered' || m.status === 'sent' || m.status === 'active' ? 'bg-emerald-100 text-emerald-800' : m.status === 'rejected' || m.status === 'failed' || m.status === 'cancelled' || m.status === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{m.status}</span></td>
                                <td className="px-4 py-2">{m.dlr_status ?? '—'}</td>
                                <td className="px-4 py-2">{taka(m.cost_paisa)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={messages.prev_page_url} next={messages.next_page_url} />
        </Layout>
    );
}
