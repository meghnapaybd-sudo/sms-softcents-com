import { Form } from '@inertiajs/react';
import Layout, { Pagination, cardClass } from '../components/Layout';
import type { Paginator, SenderId, User } from '../types';
import { taka } from '../types';

interface Props {
    users: Paginator<User>;
    pending_senders: Paginator<SenderId>;
    stats: { customers: number; messages: number; revenue_paisa: number };
}

export default function Admin({ users, pending_senders, stats }: Props) {
    return (
        <Layout title="Admin Overview">
            <div className="mb-8 grid gap-4 sm:grid-cols-3">
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">Customers</p>
                    <p className="mt-1 text-2xl font-bold">{stats.customers}</p>
                </div>
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">মোট SMS</p>
                    <p className="mt-1 text-2xl font-bold">{stats.messages}</p>
                </div>
                <div className={cardClass}>
                    <p className="text-sm text-slate-600">SMS আয় (ledger)</p>
                    <p className="mt-1 text-2xl font-bold">{taka(stats.revenue_paisa)}</p>
                </div>
            </div>

            <h2 className="mb-3 text-lg font-bold">অপেক্ষমাণ Sender ID অনুরোধ</h2>
            <div className="mb-8 overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">Sender ID</th>
                            <th className="px-4 py-2">Customer</th>
                            <th className="px-4 py-2">ধরন</th>
                            <th className="px-4 py-2">সিদ্ধান্ত</th>
                        </tr>
                    </thead>
                    <tbody>
                        {pending_senders.data.map((s) => (
                            <tr key={s.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{s.name}</td>
                                <td className="px-4 py-2">{s.user?.email ?? s.user_id}</td>
                                <td className="px-4 py-2">{s.masking ? 'Masking' : 'Non-masking'}</td>
                                <td className="flex gap-3 px-4 py-2">
                                    <Form action={`/admin/sender-ids/${s.id}/approve`} method="post">
                                        <button type="submit" className="text-emerald-700 underline">Approve</button>
                                    </Form>
                                    <Form action={`/admin/sender-ids/${s.id}/reject`} method="post">
                                        <button type="submit" className="text-red-600 underline">Reject</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={pending_senders.prev_page_url} next={pending_senders.next_page_url} />

            <h2 className="mb-3 mt-8 text-lg font-bold">Users</h2>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">নাম</th>
                            <th className="px-4 py-2">Email</th>
                            <th className="px-4 py-2">Role</th>
                            <th className="px-4 py-2">ব্যালেন্স</th>
                        </tr>
                    </thead>
                    <tbody>
                        {users.data.map((u) => (
                            <tr key={u.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{u.name}</td>
                                <td className="px-4 py-2">{u.email}</td>
                                <td className="px-4 py-2">{u.role}</td>
                                <td className="px-4 py-2">{taka(u.balance_paisa)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <Pagination prev={users.prev_page_url} next={users.next_page_url} />
        </Layout>
    );
}
