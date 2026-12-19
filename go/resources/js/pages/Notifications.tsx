import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass } from '../components/Layout';
import type { Paginator } from '../types';

export interface NotificationRow {
    id: string; type: string; data: string; read_at?: string | null; created_at: string;
    notifiable_id?: number;
}

// Older rows stored Bangla notification text; show the English wording
// (new rows are created in English) so the panel stays English-only.
const LEGACY_TEXT: [RegExp, string][] = [
    [/Recharge অনুমোদিত/g, 'Recharge approved'],
    [/Sender ID অনুমোদিত/g, 'Sender ID approved'],
    [/আপনার recharge অনুমোদিত হয়েছে: (.+?) balance যোগ হয়েছে।/g, 'Your recharge has been approved: $1 has been added to your balance.'],
    [/আপনার Sender ID (.+?) অনুমোদিত হয়েছে।/g, 'Your Sender ID $1 has been approved.'],
    [/আপনার ticket (.+?)-এ নতুন reply এসেছে।/g, 'You have a new reply on ticket $1.'],
    [/আপনার SMS balance কম: (.+?)। Recharge করুন।/g, 'Your SMS balance is low: $1. Please recharge.'],
];

function english(text?: string): string | undefined {
    if (!text) return text;
    return LEGACY_TEXT.reduce((out, [pattern, replacement]) => out.replace(pattern, replacement), text);
}

export function payload(row: NotificationRow): { title?: string; message?: string; url?: string } {
    try {
        const parsed = JSON.parse(row.data) as { title?: string; message?: string; url?: string };
        return { ...parsed, title: english(parsed.title), message: english(parsed.message) };
    } catch { return {}; }
}

export default function Notifications({ notifications, unread, unreadOnly }: {
    notifications: Paginator<NotificationRow>; unread: number; unreadOnly: boolean;
}) {
    return (
        <Layout title="Notifications">
            <div className={`${cardClass} mb-4 flex flex-wrap items-center gap-3`}>
                <span className="text-sm text-slate-600">unread: <strong>{unread}</strong></span>
                <Form action="/notifications" method="get" className="flex flex-wrap items-center gap-2">
                    <label className="flex items-center gap-1 text-sm">
                        <input name="unread" type="checkbox" value="1" defaultChecked={unreadOnly} /> Unread only
                    </label>
                    <button type="submit" className={`${buttonClass} ml-2`}>View</button>
                </Form>
                <Form action="/notifications/read-all" method="post">
                    <button type="submit" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">✓ Mark All Read</button>
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr><th className="px-4 py-2">Notification</th><th className="px-4 py-2">Status</th><th className="px-4 py-2">Time</th><th className="px-4 py-2">Action</th></tr>
                    </thead>
                    <tbody>
                        {notifications.data.map((n) => {
                            const p = payload(n);
                            return (
                                <tr key={n.id} className={`border-b border-slate-100 align-top ${n.read_at ? '' : 'bg-emerald-50 font-medium'}`}>
                                    <td className="px-4 py-2">
                                        <div>{p.title ?? n.type}</div>
                                        {p.message && <div className="text-slate-600">{p.message}</div>}
                                    </td>
                                    <td className="px-4 py-2"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${n.read_at ? 'bg-slate-200 text-slate-700' : 'bg-emerald-600 text-white'}`}>{n.read_at ? 'Read' : 'New'}</span></td>
                                    <td className="px-4 py-2 whitespace-nowrap">{new Date(n.created_at).toLocaleString()}</td>
                                    <td className="px-4 py-2">
                                        <Form action={`/notifications/${n.id}/read`} method="post">
                                            <button type="submit" className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">{p.url ? 'Open →' : '✓ Mark Read'}</button>
                                        </Form>
                                    </td>
                                </tr>
                            );
                        })}
                        {notifications.data.length === 0 && (
                            <tr><td colSpan={4} className="px-4 py-6 text-center text-slate-500">No notification found.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={notifications.prev_page_url} next={notifications.next_page_url} />
        </Layout>
    );
}
