import { Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import { Badge, Icon, PageHead, outlineBtn, rate, taka } from '../components/ResellerChild';
import type { User } from '../types';

interface Row {
    user_id: number; name: string; email: string; username?: string; role?: string;
    messages: number; segments: number;
    sales_paisa: number; cost_paisa: number; profit_paisa: number;
}
interface RouteRow { route: string; sales_paisa: number; cost_paisa: number; profit_paisa: number }
interface DailyRow { date: string; sales_paisa: number; profit_paisa: number }
interface OperatorRow { operator: string; total: number; delivered: number; failed: number; cost_paisa: number }
interface Props {
    rows: Row[]; preset?: string; from: string; to: string;
    from_date?: string; to_date?: string;
    total_profit_paisa: number; total_cost_paisa: number; sales_paisa: number;
    margin_percent: number; recharges_paisa: number; liability_paisa: number;
    profit_estimated?: boolean;
    routes: RouteRow[]; daily: DailyRow[]; operators: OperatorRow[];
    filter_users: User[];
    filters: { account_id: number; operator: string; route: string };
    masking_rate_paisa?: number; non_masking_rate_paisa?: number;
}
const presets: Array<[string, string]> = [
    ['today', 'Today'], ['yesterday', 'Yesterday'], ['last_7_days', 'Last 7 Days'],
    ['this_month', 'This Month'], ['last_month', 'Last Month'], ['all_time', 'All Time'],
];

export default function ProfitLoss(props: Props) {
    const exportQs = new URLSearchParams();
    if (props.preset) exportQs.set('preset', props.preset);
    if (props.from_date) exportQs.set('from_date', props.from_date);
    if (props.to_date) exportQs.set('to_date', props.to_date);
    const kpis: Array<[string, string]> = [
        ['Downline Sales', taka(props.sales_paisa)],
        ['Cost to Admin', taka(props.total_cost_paisa)],
        ['Net Profit', taka(props.total_profit_paisa)],
        ['Profit Margin', `${props.margin_percent.toFixed(1)}%`],
        ['Recharges (approved)', taka(props.recharges_paisa)],
        ['Liability (downline balance)', taka(props.liability_paisa)],
    ];
    const maxDaily = Math.max(1, ...props.daily.map((d) => d.sales_paisa));
    const maxOperator = Math.max(1, ...props.operators.map((o) => o.total));
    return (
        <Layout title="Profit & Loss Report">
            <PageHead icon="chart" title="Profit & Loss">
                <span className="flex flex-wrap gap-2">
                    <a href={`/reseller/profit-loss/export?${exportQs.toString()}`}
                        className={`${outlineBtn} border-emerald-600 bg-white text-emerald-700`}>
                        <Icon name="download" className="h-3.5 w-3.5" /> Export CSV
                    </a>
                    <button type="button" onClick={() => window.print()}
                        className={`${outlineBtn} border-slate-300 bg-white text-slate-700`}>
                        <Icon name="print" className="h-3.5 w-3.5" /> Print
                    </button>
                </span>
            </PageHead>
            <p className="mb-4 text-sm text-slate-600">
                {props.from} → {props.to}
                {' · '}My buying rate: NM {rate(props.non_masking_rate_paisa)} · M {rate(props.masking_rate_paisa)}
                {props.profit_estimated
                    ? ' · With filters applied, Net Profit is a calculated (sales − cost) estimate.'
                    : ' · Net Profit is exact from the ledger (reseller_profit).'}
            </p>
            <div className="mb-4 flex flex-wrap gap-2 text-sm">
                {presets.map(([value, label]) => (
                    <Link key={value} href={`/reseller/profit-loss?preset=${value}`}
                        className={`rounded-full border px-3 py-1.5 font-semibold ${value === props.preset
                            ? 'border-[#4876FF] bg-[#4876FF] text-white'
                            : 'border-slate-300 bg-white text-slate-700'}`}>{label}</Link>
                ))}
            </div>
            <form action="/reseller/profit-loss" method="get" className={`${cardClass} mb-6 flex flex-wrap items-end gap-2`}>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">From
                    <input type="date" name="from_date" defaultValue={props.from_date ?? ''} className={inputClass} />
                </label>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">To
                    <input type="date" name="to_date" defaultValue={props.to_date ?? ''} className={inputClass} />
                </label>
                <label className="min-w-[180px] flex-1 text-sm">Downline Account
                    <select name="account_id" defaultValue={props.filters.account_id || ''} className={inputClass}>
                        <option value="">All Downline</option>
                        {props.filter_users.map((u) => (
                            <option key={u.id} value={u.id}>{u.name} ({u.role})</option>
                        ))}
                    </select>
                </label>
                <label className="min-w-[180px] flex-1 text-sm">Operator / Gateway
                    <input name="operator" defaultValue={props.filters.operator} placeholder="gateway name" className={inputClass} />
                </label>
                <label className="min-w-[150px] flex-1 text-sm sm:max-w-44">Route Type
                    <select name="route" defaultValue={props.filters.route} className={inputClass}>
                        <option value="">All Routes</option>
                        <option value="non_masking">Non-Masking</option>
                        <option value="masking">Masking</option>
                    </select>
                </label>
                <button type="submit" className={buttonClass}>Filter</button>
                <Link href="/reseller/profit-loss" className={`${outlineBtn} border-slate-300 bg-white px-4 py-2.5 text-sm text-slate-700 sm:py-2`}>
                    Reset
                </Link>
            </form>
            <div className="mb-8 grid grid-cols-2 gap-3 lg:grid-cols-6">
                {kpis.map(([label, value]) => (
                    <div key={label} className={`${cardClass} min-w-0`}>
                        <p className="text-xs tracking-wide text-slate-500 uppercase">{label}</p>
                        <p className="mt-1 text-lg font-bold break-words sm:text-xl">{value}</p>
                    </div>
                ))}
            </div>
            <div className="mb-8 grid gap-4 lg:grid-cols-2">
                <div className={`${cardClass} min-w-0`}>
                    <h2 className="mb-3 font-semibold">Route Financials</h2>
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[520px] text-left text-sm">
                            <thead><tr className="border-b border-slate-200 bg-slate-100">
                                <th className="px-3 py-2 whitespace-nowrap">Route</th><th className="px-3 py-2 whitespace-nowrap">Sales</th>
                                <th className="px-3 py-2 whitespace-nowrap">Cost</th><th className="px-3 py-2 whitespace-nowrap">Net Profit</th>
                            </tr></thead>
                            <tbody>
                                {props.routes.map((r) => (
                                    <tr key={r.route} className="border-b border-slate-100">
                                        <td className="px-3 py-2">
                                            <Badge tone={r.route === 'masking' ? 'blue' : 'slate'}>
                                                {r.route === 'masking' ? 'Masking' : 'Non-Masking'}
                                            </Badge>
                                        </td>
                                        <td className="px-3 py-2">{taka(r.sales_paisa)}</td>
                                        <td className="px-3 py-2">{taka(r.cost_paisa)}</td>
                                        <td className="px-3 py-2 font-medium text-emerald-700">{taka(r.profit_paisa)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
                <div className={`${cardClass} min-w-0`}>
                    <h2 className="mb-3 font-semibold">Daily Financial Flow (sales)</h2>
                    {props.daily.length === 0
                        ? <p className="text-sm text-slate-500">No downline SMS in this period.</p>
                        : (
                            <div className="space-y-1.5">
                                {props.daily.slice(-14).map((d) => (
                                    <div key={d.date} className="flex items-center gap-2 text-xs">
                                        <span className="w-20 shrink-0 text-slate-500">{d.date}</span>
                                        <span className="h-4 min-w-0 flex-1 rounded bg-[#4876FF]"
                                            style={{ maxWidth: `${Math.max(2, (d.sales_paisa / maxDaily) * 55)}%` }} />
                                        <span className="shrink-0 whitespace-nowrap">{taka(d.sales_paisa)} · profit {taka(d.profit_paisa)}</span>
                                    </div>
                                ))}
                            </div>
                        )}
                </div>
            </div>
            {props.operators.length > 0 && (
                <div className={`${cardClass} mb-8`}>
                    <h2 className="mb-3 font-semibold">Operator Profit Breakdown (traffic / sales)</h2>
                    <div className="space-y-1.5">
                        {props.operators.map((o) => (
                            <div key={o.operator} className="flex flex-wrap items-center gap-2 text-xs">
                                <span className="w-32 shrink-0 font-semibold">{o.operator}</span>
                                <span className="h-4 min-w-16 flex-1 rounded bg-emerald-500"
                                    style={{ maxWidth: `${Math.max(8, (o.total / maxOperator) * 40)}%` }} />
                                <span>{o.total} SMS · delivered {o.delivered} · failed {o.failed} · sales {taka(o.cost_paisa)}</span>
                            </div>
                        ))}
                    </div>
                </div>
            )}
            <div className={cardClass}>
                <h2 className="mb-3 font-semibold">Top Accounts</h2>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[760px] text-left text-sm">
                        <thead><tr className="border-b border-slate-200 bg-slate-100">
                            <th className="px-3 py-2 whitespace-nowrap">User</th><th className="px-3 py-2 whitespace-nowrap">Messages</th>
                            <th className="px-3 py-2 whitespace-nowrap">Segments</th><th className="px-3 py-2 whitespace-nowrap">Sales</th>
                            <th className="px-3 py-2 whitespace-nowrap">Cost</th><th className="px-3 py-2 whitespace-nowrap">Profit</th>
                        </tr></thead>
                        <tbody>
                            {props.rows.map((row) => (
                                <tr key={row.user_id} className="border-b border-slate-100">
                                    <td className="px-3 py-2"><strong>{row.name}</strong>
                                        {row.username && <span className="text-slate-500"> @{row.username}</span>}
                                        <br /><span className="text-slate-500">{row.email}</span></td>
                                    <td className="px-3 py-2">{row.messages}</td>
                                    <td className="px-3 py-2">{row.segments}</td>
                                    <td className="px-3 py-2">{taka(row.sales_paisa)}</td>
                                    <td className="px-3 py-2">{taka(row.cost_paisa)}</td>
                                    <td className="px-3 py-2 font-medium text-emerald-700">{taka(row.profit_paisa)}</td>
                                </tr>
                            ))}
                            {props.rows.length === 0 && (
                                <tr><td colSpan={6} className="px-3 py-6 text-slate-500"><span className="sticky left-3 inline-block">No downline SMS in this period.</span></td></tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </Layout>
    );
}
