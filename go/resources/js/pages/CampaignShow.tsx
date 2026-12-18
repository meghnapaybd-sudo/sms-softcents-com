import Layout, { Pagination, cardClass } from '../components/Layout';
import type { Campaign, Paginator, SmsMessage } from '../types';
import { taka } from '../types';

interface Props {
    campaign: Campaign;
    messages: Paginator<SmsMessage>;
}

export default function CampaignShow({ campaign, messages }: Props) {
    return (
        <Layout title={`Campaign #${campaign.id}`}>
            <div className={`${cardClass} mb-6`}>
                <p className="text-sm text-slate-600">
                    Sender: {campaign.sender_label}{campaign.masking ? ' (masking)' : ''} · {campaign.recipient_count} প্রাপক ·{' '}
                    {campaign.segments} segment ({campaign.encoding}) · খরচ {taka(campaign.total_cost_paisa)} · {campaign.status}
                </p>
                <p className="mt-3 whitespace-pre-wrap">{campaign.body}</p>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">নম্বর</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">DLR</th>
                            <th className="px-4 py-2">খরচ</th>
                        </tr>
                    </thead>
                    <tbody>
                        {messages.data.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{m.recipient}</td>
                                <td className="px-4 py-2">{m.status}</td>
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
