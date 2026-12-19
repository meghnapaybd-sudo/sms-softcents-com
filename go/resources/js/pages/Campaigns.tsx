import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Campaign, CampaignList, Paginator } from '../types';
import { taka } from '../types';

interface Props {
    campaigns: Paginator<Campaign>;
    recipient_lists?: CampaignList[];
    search?: string;
    status?: string;
    source?: string;
}

const STATUSES = ['', 'queued', 'sending', 'completed', 'failed', 'cancelled'];
const SOURCES: [string, string][] = [
    ['', 'All types'],
    ['web', 'Quick SMS'],
    ['group', 'Group SMS'],
    ['file', 'Bulk SMS'],
    ['campaign', 'Campaign'],
    ['api', 'API'],
];

export default function Campaigns({ campaigns, recipient_lists = [], search = '', status = '', source = '' }: Props) {
    return (
        <Layout title="Manage Campaigns">
            <h2 className="mb-3 text-lg font-bold">Campaigns Messages (Recipient Lists)</h2>
            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Add Campaigns</summary>
                <div className="mt-3 max-w-2xl rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/campaign-lists" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required placeholder="Campaign Name" className={inputClass} />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                            <textarea name="numbers" required rows={4} placeholder="Numbers — separate by comma or new line" className={inputClass} />
                            {errors.numbers && <span className="text-sm text-red-600">{errors.numbers}</span>}
                            <select name="status" defaultValue="active" className={inputClass} aria-label="Status">
                                <option value="active">Active</option>
                                <option value="deactive">Deactive</option>
                            </select>
                            <button type="submit" disabled={processing} className={buttonClass}>Add Campaigns</button>
                        </>
                    )}
                </Form>
                </div>
            </details>
            <div className="mb-10 overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">Campaign Name</th>
                            <th className="px-4 py-2">Total Numbers</th>
                            <th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Send Sms</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {recipient_lists.map((list, i) => (
                            <tr key={list.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2 font-medium">{list.name}</td>
                                <td className="px-4 py-2">{list.total_numbers}</td>
                                <td className="px-4 py-2">{new Date(list.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">
                                    <span className={`rounded-full px-2 py-0.5 text-xs ${list.status ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-700'}`}>
                                        {list.status ? 'Active' : 'Deactive'}
                                    </span>
                                </td>
                                <td className="px-4 py-2">
                                    <Link href={`/campaigns/create?list=${list.id}`} className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">➤ Send Sms</Link>
                                </td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-wrap gap-3">
                                        <Link href={`/campaign-lists/${list.id}/edit`} title="Edit" aria-label="Edit campaign list" className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">✎ Edit</Link>
                                        <Form action={`/campaign-lists/${list.id}`} method="delete">
                                            <button type="submit" title="Delete" aria-label="Delete" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {recipient_lists.length === 0 && (
                            <tr><td colSpan={7} className="px-4 py-6 text-center text-slate-500">No recipient list yet — create one with Add Campaigns.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>

            <h2 className="mb-3 text-lg font-bold">Sent Campaigns (Send Records)</h2>
            <div className={`${cardClass} mb-6`}>
                <Form action="/campaigns" method="get" className="flex flex-wrap items-end gap-3">
                    {({ processing }) => (
                        <>
                            <label className="min-w-48 flex-1 text-sm">
                                Search
                                <input name="search" defaultValue={search} placeholder="Search..." className={inputClass} />
                            </label>
                            <label className="text-sm">
                                Status
                                <select name="status" defaultValue={status} className={inputClass}>
                                    {STATUSES.map((s) => (
                                        <option key={s} value={s}>
                                            {s === '' ? 'All statuses' : s}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <label className="text-sm">
                                Type
                                <select name="source" defaultValue={source} className={inputClass}>
                                    {SOURCES.map(([v, label]) => (
                                        <option key={v} value={v}>
                                            {label}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Filter
                            </button>
                            <Link href="/campaigns/create" className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">
                                + Create Campaign
                            </Link>
                        </>
                    )}
                </Form>
            </div>

            {campaigns.data.length === 0 ? (
                <p className={`${cardClass} text-sm text-slate-600`}>No campaign found.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                    <table className="w-full min-w-[720px] text-left text-sm">
                        <thead className="border-b border-slate-300 bg-slate-200">
                            <tr>
                                <th className="px-4 py-2">ID</th>
                                <th className="px-4 py-2">Campaign Name</th>
                                <th className="px-4 py-2">Sender</th>
                                <th className="px-4 py-2">Message</th>
                                <th className="px-4 py-2">recipients</th>
                                <th className="px-4 py-2">Segment</th>
                                <th className="px-4 py-2">Cost</th>
                                <th className="px-4 py-2">Status</th>
                                <th className="px-4 py-2">Time</th>
                                <th className="px-4 py-2">Action</th>
                            </tr>
                        </thead>
                        <tbody>
                            {campaigns.data.map((c) => (
                                <tr key={c.id} className="border-b border-slate-100">
                                    <td className="px-4 py-2">
                                        <Link href={`/campaigns/${c.id}`} className="text-[#4876FF] underline">
                                            #{c.id}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-2">{c.name ?? '—'}</td>
                                    <td className="px-4 py-2">
                                        {c.sender_label}
                                        {c.masking ? ' (masking)' : ''}
                                    </td>
                                    <td className="max-w-xs truncate px-4 py-2">{c.body}</td>
                                    <td className="px-4 py-2">{c.recipient_count}</td>
                                    <td className="px-4 py-2">
                                        {c.segments} ({c.encoding})
                                    </td>
                                    <td className="px-4 py-2">{taka(c.total_cost_paisa)}</td>
                                    <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${c.status === 'completed' ? 'bg-emerald-100 text-emerald-800' : c.status === 'failed' || c.status === 'cancelled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{c.status}</span></td>
                                    <td className="px-4 py-2">{new Date(c.created_at).toLocaleString()}</td>
                                    <td className="px-4 py-2">
                                        <div className="flex flex-wrap gap-2">
                                            {c.status === 'queued' && (
                                                <Form action={`/campaigns/${c.id}/cancel`} method="post">
                                                    <button type="submit" className="inline-flex items-center gap-1 rounded-full border border-amber-300 px-2.5 py-1 text-xs font-medium text-amber-700 hover:bg-amber-50">
                                                        ✕ Cancel
                                                    </button>
                                                </Form>
                                            )}
                                            <Form action={`/campaigns/${c.id}`} method="delete">
                                                <button type="submit" className="text-red-600 underline">
                                                    Delete
                                                </button>
                                            </Form>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
            <Pagination prev={campaigns.prev_page_url} next={campaigns.next_page_url} />
        </Layout>
    );
}
