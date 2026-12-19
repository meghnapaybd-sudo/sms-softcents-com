import { Form, Link } from '@inertiajs/react';
import Layout, { cardClass } from '../components/Layout';
import type { Campaign, PlanSubscribe, Recharge, SenderId, SenderIp, SmsMessage, Transaction, User } from '../types';
import { taka } from '../types';

interface ShowUser extends User {
    company_name?: string | null;
    allow_api?: boolean;
    created_at?: string;
}

interface Props {
    user: ShowUser;
    parent?: User | null;
    downline: User[];
    sender_ids: SenderId[];
    transactions: Transaction[];
    messages: SmsMessage[];
    campaigns: Campaign[];
    stats: Record<string, number>;
    role_label: string;
    subscribes?: PlanSubscribe[];
    recharges?: Recharge[];
    sender_ips?: SenderIp[];
    gateway_names?: Record<string, string>;
}

function Stat({ label, value }: { label: string; value: string }) {
    return (
        <div className={cardClass}>
            <p className="text-sm text-slate-500">{label}</p>
            <p className="mt-1 text-xl font-bold">{value}</p>
        </div>
    );
}

export default function AdminUserShow({
    user,
    parent,
    downline,
    sender_ids,
    transactions,
    messages,
    campaigns,
    stats,
    role_label,
    subscribes,
    recharges,
    sender_ips,
    gateway_names,
}: Props) {
    const gatewayName = (id?: number | null) =>
        id ? (gateway_names?.[String(id)] ?? `#${id}`) : '—';
    return (
        <Layout title={`Customer Overview: ${user.name}`}>
            <div className="mb-4 flex flex-wrap gap-3 text-sm">
                <Link href="/admin/users" className="text-[#4876FF] underline">
                    ← Back to User List
                </Link>
                <Link href={`/admin/users/${user.id}/edit`} className="text-[#4876FF] underline">
                    Edit User / Permission
                </Link>
                <Link href="/admin/sender-ids/create" className="text-[#4876FF] underline">
                    Create Senderid
                </Link>
                {user.role !== 'admin' && user.role !== 'superadmin' && (
                    <Form action={`/admin/users/${user.id}/login-as`} method="post">
                        <button type="submit" className="inline-flex items-center gap-1 rounded border border-[#4876FF] px-2 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                            <svg viewBox="0 0 24 24" className="h-3.5 w-3.5" fill="none" stroke="currentColor" strokeWidth="2"><path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"/><path d="m10 17 5-5-5-5"/><path d="M15 12H3"/></svg>
                            Login As
                        </button>
                    </Form>
                )}
            </div>

            <div className="mb-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
                <Stat label="Current Balance" value={taka(user.balance_paisa)} />
                <Stat label="Downline Users" value={String(stats.downline ?? downline.length)} />
                <Stat label="Sender IDs" value={String(stats.sender_ids ?? sender_ids.length)} />
                <Stat label="SMS Messages" value={String(stats.messages ?? messages.length)} />
            </div>

            <section className={`${cardClass} mb-6`}>
                <h2 className="mb-3 font-semibold">Account Information</h2>
                <dl className="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
                    <div>
                        <dt className="text-slate-500">Name</dt>
                        <dd>{user.name}</dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Email</dt>
                        <dd className="break-all">{user.email}</dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Phone</dt>
                        <dd>{user.phone ?? '—'}</dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Username</dt>
                        <dd>{user.username ?? '—'}</dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Company</dt>
                        <dd>{user.company_name ?? '—'}</dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Role</dt>
                        <dd>
                            {role_label} ({user.role})
                        </dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Status</dt>
                        <dd><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${(user.status ?? 'active') === 'active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{user.status ?? 'active'}</span></dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Parent Reseller</dt>
                        <dd>
                            {parent ? (
                                <Link href={`/admin/users/${parent.id}`} className="text-[#4876FF] underline">
                                    {parent.name} ({parent.role}) — {parent.email}
                                </Link>
                            ) : (
                                'None (Direct Under Super Admin)'
                            )}
                        </dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">Masking / Non-Masking Rate</dt>
                        <dd>
                            {user.masking_rate_paisa ?? 0} / {user.non_masking_rate_paisa ?? 0} paisa per SMS
                        </dd>
                    </div>
                    <div>
                        <dt className="text-slate-500">API</dt>
                        <dd>{user.allow_api === false ? 'API Disabled' : 'API Enabled'}</dd>
                    </div>
                </dl>
            </section>

            <section className={`${cardClass} mb-6`}>
                <h2 className="mb-3 font-semibold">Downline ({stats.downline ?? downline.length})</h2>
                {downline.length === 0 ? (
                    <p className="text-sm text-slate-500">No users under this account.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[640px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                <tr>
                                    <th className="px-2 py-2">Name</th>
                                    <th className="px-2 py-2">Email</th>
                                    <th className="px-2 py-2">Role</th>
                                    <th className="px-2 py-2">Balance</th>
                                    <th className="px-2 py-2">Status</th>
                                </tr>
                            </thead>
                            <tbody>
                                {downline.map((u) => (
                                    <tr key={u.id} className="border-b border-slate-100">
                                        <td className="px-2 py-2">
                                            <Link href={`/admin/users/${u.id}`} className="text-[#4876FF] underline">
                                                {u.name}
                                            </Link>
                                        </td>
                                        <td className="px-2 py-2">{u.email}</td>
                                        <td className="px-2 py-2">{u.role}</td>
                                        <td className="px-2 py-2">{taka(u.balance_paisa)}</td>
                                        <td className="px-2 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${(u.status ?? 'active') === 'active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{u.status ?? 'active'}</span></td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>

            <section className={`${cardClass} mb-6`}>
                <h2 className="mb-3 font-semibold">Sender IDs ({stats.sender_ids ?? sender_ids.length})</h2>
                {sender_ids.length === 0 ? (
                    <p className="text-sm text-slate-500">No sender IDs assigned to this account.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[640px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                <tr>
                                    <th className="px-2 py-2">SL.</th>
                                    <th className="px-2 py-2">Sender ID</th>
                                    <th className="px-2 py-2">Type</th>
                                    <th className="px-2 py-2">SMS Gateway</th>
                                    <th className="px-2 py-2">Custom Rate</th>
                                    <th className="px-2 py-2">Status</th>
                                </tr>
                            </thead>
                            <tbody>
                                {sender_ids.map((s, i) => (
                                    <tr key={s.id} className="border-b border-slate-100">
                                        <td className="px-2 py-2">{i + 1}</td>
                                        <td className="px-2 py-2">
                                            <Link href={`/admin/sender-ids/${s.id}/edit`} className="font-medium text-[#4876FF] underline">
                                                {s.name}
                                            </Link>
                                            {s.is_default ? ' · default' : ''}
                                        </td>
                                        <td className="px-2 py-2">{s.masking ? 'Masking' : 'Non-Masking'}</td>
                                        <td className="px-2 py-2">{gatewayName(s.gateway_id)}</td>
                                        <td className="px-2 py-2">
                                            {taka(s.masking ? (user.masking_rate_paisa ?? 0) : (user.non_masking_rate_paisa ?? 0))}
                                        </td>
                                        <td className="px-2 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(s.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(s.status).toLowerCase() === 'pending' || String(s.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{s.status}</span></td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>

            <div className="grid gap-6 lg:grid-cols-2">
                <section className={cardClass}>
                    <h2 className="mb-3 font-semibold">Recent Transactions ({stats.transactions ?? transactions.length})</h2>
                    {transactions.length === 0 ? (
                        <p className="text-sm text-slate-500">No transactions found.</p>
                    ) : (
                        <div className="overflow-x-auto"><table className="w-full min-w-[640px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                <tr>
                                    <th className="px-2 py-2">Date</th>
                                    <th className="px-2 py-2">Type</th>
                                    <th className="px-2 py-2">Amount</th>
                                    <th className="px-2 py-2">Balance After</th>
                                </tr>
                            </thead>
                            <tbody>
                                {transactions.map((t) => (
                                    <tr key={t.id} className="border-b border-slate-100">
                                        <td className="px-2 py-2">{String(t.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                        <td className="px-2 py-2">{t.type}</td>
                                        <td className="px-2 py-2">{taka(t.amount_paisa)}</td>
                                        <td className="px-2 py-2">{taka(t.balance_after_paisa)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table></div>
                    )}
                </section>

                <section className={cardClass}>
                    <h2 className="mb-3 font-semibold">Recent SMS ({stats.messages ?? messages.length})</h2>
                    {messages.length === 0 ? (
                        <p className="text-sm text-slate-500">No SMS logs recorded yet for this user.</p>
                    ) : (
                        <div className="overflow-x-auto"><table className="w-full min-w-[640px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                <tr>
                                    <th className="px-2 py-2">Number</th>
                                    <th className="px-2 py-2">Contents</th>
                                    <th className="px-2 py-2">Status</th>
                                    <th className="px-2 py-2">Cost</th>
                                </tr>
                            </thead>
                            <tbody>
                                {messages.map((m) => (
                                    <tr key={m.id} className="border-b border-slate-100 align-top">
                                        <td className="px-2 py-2">{m.recipient}</td>
                                        <td className="max-w-56 truncate px-2 py-2">{m.body}</td>
                                        <td className="px-2 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(m.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(m.status).toLowerCase() === 'pending' || String(m.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{m.status}</span></td>
                                        <td className="px-2 py-2">{taka(m.cost_paisa)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table></div>
                    )}
                </section>
            </div>

            <section className={`${cardClass} mt-6`}>
                <h2 className="mb-3 font-semibold">Recent Campaigns ({stats.campaigns ?? campaigns.length})</h2>
                {campaigns.length === 0 ? (
                    <p className="text-sm text-slate-500">No campaigns found.</p>
                ) : (
                    <div className="overflow-x-auto"><table className="w-full min-w-[640px] text-left text-sm">
                        <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                            <tr>
                                <th className="px-2 py-2">Campaign</th>
                                <th className="px-2 py-2">Sender</th>
                                <th className="px-2 py-2">Recipients</th>
                                <th className="px-2 py-2">Cost</th>
                                <th className="px-2 py-2">Status</th>
                                <th className="px-2 py-2">Date</th>
                            </tr>
                        </thead>
                        <tbody>
                            {campaigns.map((c) => (
                                <tr key={c.id} className="border-b border-slate-100">
                                    <td className="px-2 py-2">#{c.id}</td>
                                    <td className="px-2 py-2">{c.sender_label}</td>
                                    <td className="px-2 py-2">{c.recipient_count}</td>
                                    <td className="px-2 py-2">{taka(c.total_cost_paisa)}</td>
                                    <td className="px-2 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(c.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(c.status).toLowerCase() === 'pending' || String(c.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{c.status}</span></td>
                                    <td className="px-2 py-2">{String(c.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table></div>
                )}
            </section>

            <section className={`${cardClass} mt-6`}>
                <h2 className="mb-3 font-semibold">Subscriptions ({subscribes?.length ?? 0})</h2>
                {!subscribes || subscribes.length === 0 ? (
                    <p className="text-sm text-slate-500">No subscriptions found.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[640px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                <tr>
                                    <th className="px-2 py-2">Invoice No.</th>
                                    <th className="px-2 py-2">Plan</th>
                                    <th className="px-2 py-2">Price</th>
                                    <th className="px-2 py-2">Total SMS</th>
                                    <th className="px-2 py-2">Expires</th>
                                    <th className="px-2 py-2">Status</th>
                                    <th className="px-2 py-2">Subscribed At</th>
                                </tr>
                            </thead>
                            <tbody>
                                {subscribes.map((s) => (
                                    <tr key={s.id} className="border-b border-slate-100">
                                        <td className="px-2 py-2">{s.invoice_no ?? '—'}</td>
                                        <td className="px-2 py-2">{s.plan?.title ?? '—'}</td>
                                        <td className="px-2 py-2">{taka(s.price_paisa)}</td>
                                        <td className="px-2 py-2">{s.total_sms ?? '—'}</td>
                                        <td className="px-2 py-2 whitespace-nowrap">{s.will_expire ? String(s.will_expire).slice(0, 10) : '—'}</td>
                                        <td className="px-2 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(s.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(s.status).toLowerCase() === 'pending' || String(s.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{s.status}</span></td>
                                        <td className="px-2 py-2">{String(s.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>

            <section className={`${cardClass} mt-6`}>
                <h2 className="mb-3 font-semibold">Recharges ({recharges?.length ?? 0})</h2>
                {!recharges || recharges.length === 0 ? (
                    <p className="text-sm text-slate-500">No recharges found.</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[640px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                                <tr>
                                    <th className="px-2 py-2">Invoice No.</th>
                                    <th className="px-2 py-2">Amount</th>
                                    <th className="px-2 py-2">Payment Gateway</th>
                                    <th className="px-2 py-2">Status</th>
                                    <th className="px-2 py-2">Date</th>
                                </tr>
                            </thead>
                            <tbody>
                                {recharges.map((r) => (
                                    <tr key={r.id} className="border-b border-slate-100">
                                        <td className="px-2 py-2">{r.invoice_no}</td>
                                        <td className="px-2 py-2">{taka(r.amount_paisa)}</td>
                                        <td className="px-2 py-2">{gatewayName(r.gateway_id)}</td>
                                        <td className="px-2 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${['active','approved','delivered','completed','subscribed','published'].includes(String(r.status).toLowerCase()) ? 'bg-green-100 text-green-700' : String(r.status).toLowerCase() === 'pending' || String(r.status).toLowerCase() === 'open' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'}`}>{r.status}</span></td>
                                        <td className="px-2 py-2">{String(r.created_at ?? '').slice(0, 16).replace('T', ' ')}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>

            <section className={`${cardClass} mt-6`}>
                <h2 className="mb-3 font-semibold">Whitelisted IPs ({sender_ips?.length ?? 0})</h2>
                {!sender_ips || sender_ips.length === 0 ? (
                    <p className="text-sm text-slate-500">No whitelisted IPs found.</p>
                ) : (
                    <ul className="flex flex-wrap gap-2 text-sm">
                        {sender_ips.map((ip) => (
                            <li key={ip.id} className="rounded bg-[#ecf1f9] px-2.5 py-1.5">
                                {ip.ip_address} <span className="text-slate-500">{ip.status ? 'Active' : 'Inactive'}{ip.note ? ` · ${ip.note}` : ''}</span>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </Layout>
    );
}
