import { Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import { Badge, BalanceLine, Icon, PageHead, outlineBtn, taka } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { SmsMessage, User } from '../types';

interface TrafficRow {
    user_id: number;
    name: string;
    email: string;
    username?: string;
    role: string;
    total: number;
    delivered: number;
    failed: number;
    pending: number;
    segments: number;
    cost_paisa: number;
}
interface OperatorRow { operator: string; total: number; delivered: number; failed: number; cost_paisa: number }
type RecentMessage = SmsMessage & { user?: User; gateway_name?: string | null };

const presets: Array<[string, string]> = [
    ['today', 'Today'], ['yesterday', 'Yesterday'], ['last_7_days', 'Last 7 Days'],
    ['this_month', 'This Month'], ['last_month', 'Last Month'], ['all_time', 'All Time'],
];
const statusTone = (s: string) =>
    s === 'delivered' ? 'green' : s === 'failed' || s === 'undelivered' ? 'red'
        : s === 'queued' ? 'amber' : 'slate';

export default function ResellerTraffic(props: ResellerPageProps & {
    from: string;
    to: string;
    preset?: string;
    from_date?: string;
    to_date?: string;
    summary: TrafficRow;
    rows: TrafficRow[];
    recent: RecentMessage[];
    operators?: OperatorRow[];
    daily?: Array<{ date: string; total: number }>;
    unique_recipients?: number;
    filter_users?: User[];
    filters?: { keyword: string; user_id: number; operator: string; status: string; sender_id: string };
}) {
    const s = props.summary;
    const f = props.filters ?? { keyword: '', user_id: 0, operator: '', status: '', sender_id: '' };
    const exportQs = new URLSearchParams();
    if (props.preset) exportQs.set('preset', props.preset);
    if (props.from_date) exportQs.set('from_date', props.from_date);
    if (props.to_date) exportQs.set('to_date', props.to_date);
    if (f.keyword) exportQs.set('keyword', f.keyword);
    if (f.user_id) exportQs.set('user_id', String(f.user_id));
    if (f.operator) exportQs.set('operator', f.operator);
    if (f.status) exportQs.set('status', f.status);
    if (f.sender_id) exportQs.set('sender_id', f.sender_id);
    const cards: Array<[string, string]> = [
        ['Total SMS Sent', `${s.total} (${props.unique_recipients ?? 0} recipients)`],
        ['Delivered SLA', s.total > 0 ? `${((s.delivered / s.total) * 100).toFixed(1)}%` : '—'],
        ['Failed', `${s.failed}${s.total > 0 ? ` (${((s.failed / s.total) * 100).toFixed(1)}%)` : ''}`],
        ['Pending Queue', String(s.pending ?? 0)],
        ['Segments', String(s.segments)],
        ['Total Charged', taka(s.cost_paisa)],
    ];
    const operators = props.operators ?? [];
    const maxOperator = Math.max(1, ...operators.map((o) => o.total));
    return (
        <Layout title="SMS Traffic Reports">
            <PageHead icon="chart" title="SMS Traffic Reports">
                <span className="flex flex-wrap gap-2">
                    <a href={`/reseller/traffic-reports/export?${exportQs.toString()}`}
                        className={`${outlineBtn} border-emerald-600 bg-white text-emerald-700`}>
                        <Icon name="download" className="h-3.5 w-3.5" /> Export CSV
                    </a>
                    <button type="button" onClick={() => window.print()}
                        className={`${outlineBtn} border-slate-300 bg-white text-slate-700`}>
                        <Icon name="print" className="h-3.5 w-3.5" /> Print
                    </button>
                </span>
            </PageHead>
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <p className="mb-4 text-sm text-slate-600">
                SMS traffic for you and your downline ({new Date(props.from).toLocaleDateString()} – {new Date(props.to).toLocaleDateString()})।
            </p>
            <div className="mb-4 flex flex-wrap gap-2 text-sm">
                {presets.map(([value, label]) => (
                    <Link key={value} href={`/reseller/traffic-reports?preset=${value}`}
                        className={`rounded-full border px-3 py-1.5 font-semibold ${value === props.preset
                            ? 'border-[#4876FF] bg-[#4876FF] text-white'
                            : 'border-slate-300 bg-white text-slate-700'}`}>{label}</Link>
                ))}
            </div>
            <form action="/reseller/traffic-reports" method="get" className={`${cardClass} mb-6 flex flex-wrap items-end gap-2`}>
                <label className="min-w-[180px] flex-1 text-sm">Keyword / Number
                    <input name="keyword" defaultValue={f.keyword} placeholder="Recipient number or message" className={inputClass} />
                </label>
                <label className="min-w-[180px] flex-1 text-sm">Downline User
                    <select name="user_id" defaultValue={f.user_id || ''} className={inputClass}>
                        <option value="">All users</option>
                        {(props.filter_users ?? []).map((u) => (
                            <option key={u.id} value={u.id}>{u.name} ({u.role})</option>
                        ))}
                    </select>
                </label>
                <label className="min-w-[180px] flex-1 text-sm">Operator / Gateway
                    <input name="operator" defaultValue={f.operator} placeholder="gateway name" className={inputClass} />
                </label>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">Delivery Status
                    <select name="status" defaultValue={f.status} className={inputClass}>
                        <option value="">All statuses</option>
                        <option value="queued">Queued</option>
                        <option value="sent">Sent</option>
                        <option value="delivered">Delivered</option>
                        <option value="failed">Failed</option>
                        <option value="undelivered">Undelivered</option>
                        <option value="cancelled">Cancelled</option>
                    </select>
                </label>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">Sender ID
                    <input name="sender_id" defaultValue={f.sender_id} placeholder="sender label" className={inputClass} />
                </label>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">From
                    <input type="date" name="from_date" defaultValue={props.from_date ?? ''} className={inputClass} />
                </label>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">To
                    <input type="date" name="to_date" defaultValue={props.to_date ?? ''} className={inputClass} />
                </label>
                <button type="submit" className={buttonClass}>Apply</button>
                <Link href="/reseller/traffic-reports" className={`${outlineBtn} border-slate-300 bg-white px-4 py-2.5 text-sm text-slate-700 sm:py-2`}>
                    Reset
                </Link>
            </form>
            <div className="mb-8 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                {cards.map(([label, value]) => (
                    <div key={label} className={`${cardClass} min-w-0`}>
                        <p className="text-xs tracking-wide text-slate-500 uppercase">{label}</p>
                        <p className="mt-1 text-lg font-bold break-words sm:text-xl">{value}</p>
                    </div>
                ))}
            </div>
            {(props.daily?.length ?? 0) > 0 && (
                <div className={`${cardClass} mb-8`}>
                    <h2 className="mb-3 font-semibold">Traffic Trend (daily)</h2>
                    <div className="space-y-1.5">
                        {props.daily!.slice(-14).map((d) => (
                            <div key={d.date} className="flex items-center gap-2 text-xs">
                                <span className="w-20 shrink-0 text-slate-500">{d.date}</span>
                                <span className="h-4 min-w-0 flex-1 rounded bg-emerald-500"
                                    style={{ maxWidth: `${Math.max(2, (d.total / Math.max(1, ...props.daily!.map((x) => x.total))) * 55)}%` }} />
                                <span className="shrink-0 whitespace-nowrap">{d.total} SMS</span>
                            </div>
                        ))}
                    </div>
                </div>
            )}
            {operators.length > 0 && (
                <>
                    <div className={`${cardClass} mb-4`}>
                        <h2 className="mb-3 font-semibold">Operator Distribution</h2>
                        <div className="space-y-1.5">
                            {operators.map((o) => (
                                <div key={o.operator} className="flex flex-wrap items-center gap-2 text-xs">
                                    <span className="w-32 shrink-0 font-semibold">{o.operator}</span>
                                    <span className="h-4 min-w-16 flex-1 rounded bg-[#4876FF]"
                                        style={{ maxWidth: `${Math.max(8, (o.total / maxOperator) * 40)}%` }} />
                                    <span>{o.total} SMS{s.total > 0 ? ` (${((o.total / s.total) * 100).toFixed(1)}%)` : ''}</span>
                                </div>
                            ))}
                        </div>
                    </div>
                    <div className={`${cardClass} mb-8`}>
                        <h2 className="mb-3 font-semibold">Telco SLA</h2>
                        <div className="overflow-x-auto rounded-lg border border-slate-200">
                        <table className="w-full min-w-[760px] text-left text-sm">
                            <thead className="border-b border-slate-200 bg-slate-100">
                                <tr>
                                    <th className="px-4 py-2 whitespace-nowrap">Operator</th>
                                    <th className="px-4 py-2 whitespace-nowrap">Total</th>
                                    <th className="px-4 py-2 whitespace-nowrap">Delivered</th>
                                    <th className="px-4 py-2 whitespace-nowrap">Failed</th>
                                    <th className="px-4 py-2 whitespace-nowrap">SLA %</th>
                                    <th className="px-4 py-2 whitespace-nowrap">Traffic Share</th>
                                    <th className="px-4 py-2 whitespace-nowrap">Total Cost</th>
                                </tr>
                            </thead>
                            <tbody>
                                {operators.map((o) => (
                                    <tr key={o.operator} className="border-b border-slate-100">
                                        <td className="px-4 py-2"><strong>{o.operator}</strong></td>
                                        <td className="px-4 py-2">{o.total}</td>
                                        <td className="px-4 py-2">{o.delivered}</td>
                                        <td className="px-4 py-2">{o.failed}</td>
                                        <td className="px-4 py-2">{o.total > 0 ? `${((o.delivered / o.total) * 100).toFixed(1)}%` : '—'}</td>
                                        <td className="px-4 py-2">{s.total > 0 ? `${((o.total / s.total) * 100).toFixed(1)}%` : '—'}</td>
                                        <td className="px-4 py-2">{taka(o.cost_paisa)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                        </div>
                    </div>
                </>
            )}
            <div className={`${cardClass} mb-8`}>
                <h2 className="mb-3 font-semibold">Traffic by User (you + downline)</h2>
                <div className="overflow-x-auto rounded-lg border border-slate-200">
                <table className="w-full min-w-[1080px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr>
                            <th className="px-4 py-2 whitespace-nowrap">#</th>
                            <th className="px-4 py-2 whitespace-nowrap">User</th>
                            <th className="px-4 py-2 whitespace-nowrap">Role</th>
                            <th className="px-4 py-2 whitespace-nowrap">Count</th>
                            <th className="px-4 py-2 whitespace-nowrap">Delivered</th>
                            <th className="px-4 py-2 whitespace-nowrap">Failed</th>
                            <th className="px-4 py-2 whitespace-nowrap">Pending</th>
                            <th className="px-4 py-2 whitespace-nowrap">Segments</th>
                            <th className="px-4 py-2 whitespace-nowrap">Traffic Share</th>
                            <th className="px-4 py-2 whitespace-nowrap">Delivery SLA (%)</th>
                            <th className="px-4 py-2 whitespace-nowrap">Total Cost (BDT)</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.rows.map((r, i) => (
                            <tr key={r.user_id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2"><strong>{r.name}</strong>
                                    {r.username && <span className="text-slate-500"> @{r.username}</span>}
                                    <br /><span className="text-slate-500">{r.email}</span></td>
                                <td className="px-4 py-2"><Badge tone="slate">{r.role}</Badge></td>
                                <td className="px-4 py-2">{r.total}</td>
                                <td className="px-4 py-2">{r.delivered}</td>
                                <td className="px-4 py-2">{r.failed}</td>
                                <td className="px-4 py-2">{r.pending ?? 0}</td>
                                <td className="px-4 py-2">{r.segments}</td>
                                <td className="px-4 py-2">{s.total > 0 ? `${((r.total / s.total) * 100).toFixed(1)}%` : '—'}</td>
                                <td className="px-4 py-2">{r.total > 0 ? `${((r.delivered / r.total) * 100).toFixed(1)}%` : '—'}</td>
                                <td className="px-4 py-2">{taka(r.cost_paisa)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                </div>
            </div>
            <div className={cardClass}>
                <h2 className="mb-3 font-semibold">SMS Traffic Log</h2>
                <div className="overflow-x-auto rounded-lg border border-slate-200">
                <table className="w-full min-w-[920px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr>
                            <th className="px-4 py-2 whitespace-nowrap">Date &amp; Time</th>
                            <th className="px-4 py-2 whitespace-nowrap">User</th>
                            <th className="px-4 py-2 whitespace-nowrap">Recipient</th>
                            <th className="px-4 py-2 whitespace-nowrap">Message Preview</th>
                            <th className="px-4 py-2 whitespace-nowrap">Operator</th>
                            <th className="px-4 py-2 whitespace-nowrap">Segments</th>
                            <th className="px-4 py-2 whitespace-nowrap">Cost</th>
                            <th className="px-4 py-2 whitespace-nowrap">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.recent.map((m) => (
                            <tr key={m.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">{new Date(m.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">{m.user?.name ?? '—'}</td>
                                <td className="px-4 py-2">{m.recipient}</td>
                                <td className="max-w-64 px-4 py-2 break-words">{m.body.slice(0, 80)}</td>
                                <td className="px-4 py-2">{m.gateway_name ?? '—'}</td>
                                <td className="px-4 py-2">{m.segments}</td>
                                <td className="px-4 py-2">{taka(m.cost_paisa)}</td>
                                <td className="px-4 py-2"><Badge tone={statusTone(m.status)}>{m.status}</Badge></td>
                            </tr>
                        ))}
                        {props.recent.length === 0 && (
                            <tr><td colSpan={8} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">No SMS in this period.</span></td></tr>
                        )}
                    </tbody>
                </table>
                </div>
            </div>
        </Layout>
    );
}
