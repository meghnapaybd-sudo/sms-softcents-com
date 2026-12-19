import { Form, Link } from '@inertiajs/react';
import Layout, { Pagination } from '../components/Layout';
import type { Paginator } from '../types';
import { payload, type NotificationRow } from './Notifications';

const ranges: [string, string][] = [
    ['', 'Today'], ['daily', 'Last 7 Days'], ['weekly', 'Last 7 Days (weekly)'],
    ['15_days', 'Last 15 Days'], ['monthly', 'Last Month'], ['yearly', 'Last Year'],
];

export default function AdminNotifications({ notifications, search }: {
    notifications: Paginator<NotificationRow>; search: string;
}) {
    return (
        <Layout title="Notifications">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                {ranges.map(([value, label]) => (
                    <Link key={value} href={`/admin/notifications${value ? `?search=${value}` : ''}`}
                        className={`text-sm underline ${search === value ? 'font-bold text-[#4876FF]' : 'text-slate-600'}`}>
                        {label}
                    </Link>
                ))}
                <Form action="/admin/notifications/read-all" method="post">
                    <button type="submit" className="text-sm text-[#4876FF] underline">Mark all as read</button>
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[900px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2">SL</th><th className="px-4 py-2">Message</th>
                            <th className="px-4 py-2">User</th><th className="px-4 py-2">Created At</th>
                            <th className="px-4 py-2">Read At</th><th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {notifications.data.map((n, i) => {
                            const p = payload(n);
                            return (
                                <tr key={n.id} className={`border-b border-slate-100 align-top ${n.read_at ? '' : 'bg-emerald-50 font-medium'}`}>
                                    <td className="px-4 py-2">{i + 1}</td>
                                    <td className="px-4 py-2">
                                        <div>{p.title ?? n.type}</div>
                                        {p.message && <div className="text-slate-600">{p.message}</div>}
                                    </td>
                                    <td className="px-4 py-2">{n.notifiable_id}</td>
                                    <td className="px-4 py-2 whitespace-nowrap">{String(n.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                    <td className="px-4 py-2 whitespace-nowrap">{n.read_at ? String(n.read_at).slice(0, 16).replace('T', ' ') : '—'}</td>
                                    <td className="px-4 py-2">
                                        <Link href={`/admin/notifications/${n.id}`} className="text-[#4876FF] underline">View</Link>
                                    </td>
                                </tr>
                            );
                        })}
                        {notifications.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No notifications in this period.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={notifications.prev_page_url} next={notifications.next_page_url} />
        </Layout>
    );
}
