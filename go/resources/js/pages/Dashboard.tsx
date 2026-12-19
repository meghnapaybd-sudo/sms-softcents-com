import { Link } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import Layout, { imageUrl } from '../components/Layout';
import type { Campaign, Paginator } from '../types';
import { taka } from '../types';

/*
 * Dashboard — exactly matching the old PHP panel (different by role):
 * admin / SP / SSP / customer each sees their own old dashboard —
 * filter bar (admin+customer), stat card, gateway balance (admin),
 * line chart "Sms history statistics", doughnut "SMS Report", and
 * the recent list. All figures come from backend DB calculations; the
 * filter and year select actually change the data via JSON endpoints.
 */

export type DashboardRole = 'admin' | 'sp' | 'ssp' | 'customer';

export interface RecentMessage {
    id: number;
    sender: string;
    number: string;
    source: string;
    contents: string;
    charge_paisa: number;
    status: string;
    status_label: string;
    user_name: string;
    username: string;
    created_at: string;
}

export interface RecentCustomer {
    id: number;
    name: string;
    username: string;
    email: string;
    image: string;
    plan_title: string;
    plan_duration: string;
    will_expire: string | null;
    created_at: string;
}

export interface GatewayBalance {
    id: number;
    name: string;
    last_balance_paisa: number | null;
    last_balance_status: string;
}

export interface DashboardData {
    role: DashboardRole;
    filter: string;
    filter_label: string;
    balance_paisa: number;
    tariff: { non_masking_paisa: number; masking_paisa: number };
    stats: Record<string, number>;
    chart_labels: string[];
    chart_data: number[];
    chart_title: string;
    sms_overview: { delivered: number; failed: number; pending: number; total: number };
    recent_messages?: RecentMessage[];
    recent_customers?: RecentCustomer[];
    gateways?: GatewayBalance[];
    notice?: { title?: string; description?: string; status?: number | string | boolean };
    today: string;
    today_label: string;
    year: number;
}

interface Props {
    dashboard: DashboardData;
    balance_paisa: number;
    campaigns: Paginator<Campaign>;
    stats: Record<string, number>;
}

export default function Dashboard({ dashboard }: Props) {
    const title =
        dashboard.role === 'sp'
            ? 'Service Provider Dashboard'
            : dashboard.role === 'ssp'
              ? 'Sub Service Provider Dashboard'
              : 'Dashboard';
    return (
        <Layout title={title} hideTitle>
            <DashboardContent initial={dashboard} />
        </Layout>
    );
}

function endpoints(role: DashboardRole) {
    if (role === 'admin') {
        return {
            data: '/admin/dashboard/data',
            statistics: '/admin/dashboard/yearly-statistics',
            overview: '/admin/dashboard/users-overview',
        };
    }
    if (role === 'sp' || role === 'ssp') {
        return {
            data: '/reseller/dashboard/data',
            statistics: '/reseller/dashboard/yearly-statistics',
            overview: '/reseller/dashboard/users-overview',
        };
    }
    return {
        data: '/dashboard/data',
        statistics: '/dashboard/yearly-statistics',
        overview: '/dashboard/users-overview',
    };
}

async function getJSON<T>(url: string): Promise<T> {
    const res = await fetch(url, { headers: { Accept: 'application/json' } });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    return (await res.json()) as T;
}

export function DashboardContent({ initial }: { initial: DashboardData }) {
    const [data, setData] = useState(initial);
    const [filter, setFilter] = useState(initial.filter || 'today');
    const [startDate, setStartDate] = useState(initial.today);
    const [endDate, setEndDate] = useState(initial.today);
    const [loading, setLoading] = useState(false);
    const [chartOverride, setChartOverride] = useState<{
        labels: string[];
        values: number[];
        title: string;
        period: string;
    } | null>(null);
    const [overviewOverride, setOverviewOverride] = useState<{
        delivered: number;
        failed: number;
        period: string;
    } | null>(null);
    const [noticeOpen, setNoticeOpen] = useState(true);
    const urls = endpoints(data.role);
    const filtered = data.role === 'admin' || data.role === 'customer';

    const applyFilter = useCallback(
        async (next: string, start?: string, end?: string) => {
            setFilter(next);
            setLoading(true);
            try {
                const params = new URLSearchParams({ filter: next });
                if (next === 'custom' && start) {
                    params.set('start_date', start);
                    if (end) params.set('end_date', end);
                }
                const fresh = await getJSON<DashboardData>(`${urls.data}?${params.toString()}`);
                setData((prev) => ({ ...prev, ...fresh }));
                setChartOverride(null);
                setOverviewOverride(null);
            } catch {
                // Keep showing the last good numbers on a failed refresh.
            } finally {
                setLoading(false);
            }
        },
        [urls.data],
    );

    const applyYear = useCallback(
        async (year: string) => {
            try {
                const res = await getJSON<{
                    sms: { month: string; total_items: number }[];
                }>(`${urls.statistics}?year=${year}`);
                const months = [
                    'January', 'February', 'March', 'April', 'May', 'June',
                    'July', 'August', 'September', 'October', 'November', 'December',
                ];
                const values = months.map(
                    (m) => res.sms.find((row) => row.month === m)?.total_items ?? 0,
                );
                const total = values.reduce((a, b) => a + b, 0);
                setChartOverride({
                    labels: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
                    values,
                    title: `Yearly SMS Statistics (${year}): ${total}`,
                    period: year,
                });
            } catch {
                /* keep current chart */
            }
        },
        [urls.statistics],
    );

    const applyOverviewYear = useCallback(
        async (year: string) => {
            try {
                const res = await getJSON<{ success_sms: number; canceled_sms: number }>(
                    `${urls.overview}?year=${year}`,
                );
                setOverviewOverride({
                    delivered: res.success_sms ?? 0,
                    failed: res.canceled_sms ?? 0,
                    period: year,
                });
            } catch {
                /* keep current chart */
            }
        },
        [urls.overview],
    );

    const period = data.filter_label;
    const chart = chartOverride ?? {
        labels: data.chart_labels,
        values: data.chart_data,
        title: data.chart_title,
        period: filtered ? period : String(data.year),
    };
    const overview = overviewOverride ?? {
        delivered: data.sms_overview.delivered,
        failed: data.sms_overview.failed,
        period: filtered ? period : String(data.year),
    };
    const notice = data.notice;
    const showNotice =
        noticeOpen &&
        data.role === 'customer' &&
        !!notice &&
        (notice.status === 1 || notice.status === '1' || notice.status === true) &&
        !!(notice.title || notice.description);

    return (
        <div className={`min-w-0 max-w-full ${loading ? 'opacity-60 transition-opacity' : 'transition-opacity'}`}>
            {filtered && (
                <FilterBar
                    filter={filter}
                    label={period}
                    startDate={startDate}
                    endDate={endDate}
                    onPreset={(f) => void applyFilter(f)}
                    onStart={setStartDate}
                    onEnd={setEndDate}
                    onCustom={() => void applyFilter('custom', startDate, endDate)}
                />
            )}

            <StatCards data={data} />

            {data.role === 'admin' && data.gateways && data.gateways.length > 0 && (
                <GatewayBalances gateways={data.gateways} />
            )}

            {(data.role === 'sp' || data.role === 'ssp') && <QuickActions role={data.role} />}

            <div className="grid min-w-0 grid-cols-1 gap-6 lg:grid-cols-12">
                <div className="min-w-0 lg:col-span-7 xl:col-span-8">
                    <ChartCard
                        title="Sms history statistics"
                        headerClass="bg-[#ffe3ed]"
                        period={chart.period}
                        year={data.year}
                        onYear={(y) => void applyYear(y)}
                    >
                        <LineChart labels={chart.labels} values={chart.values} title={chart.title} />
                    </ChartCard>
                </div>
                <div className="min-w-0 lg:col-span-5 xl:col-span-4">
                    <ChartCard
                        title="SMS Report"
                        headerClass="bg-[#1aff2326]"
                        period={overview.period}
                        year={data.year}
                        onYear={(y) => void applyOverviewYear(y)}
                    >
                        <DonutChart delivered={overview.delivered} failed={overview.failed} />
                    </ChartCard>
                </div>
                <div className="min-w-0 lg:col-span-12">
                    {data.role === 'admin' ? (
                        <RecentCustomersTable rows={data.recent_customers ?? []} period={period} />
                    ) : (
                        <RecentMessagesTable data={data} period={filtered ? period : null} />
                    )}
                </div>
            </div>

            {showNotice && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
                    <div className="w-full max-w-lg rounded-lg bg-white p-6 shadow-xl">
                        <h2 className="text-lg font-semibold text-[#101828]">Important Notice</h2>
                        {notice?.title && <h3 className="my-3 text-base font-semibold">{notice.title}</h3>}
                        {notice?.description && <p className="mb-3 text-sm text-slate-600">{notice.description}</p>}
                        <div className="text-right">
                            <button
                                type="button"
                                onClick={() => setNoticeOpen(false)}
                                className="rounded-md bg-[#4876FF] px-4 py-1.5 text-sm font-medium text-white"
                            >
                                Agree
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

/* ---------------- Filter bar (PHP dashboard-filter-bar) ---------------- */

function FilterBar({
    filter,
    label,
    startDate,
    endDate,
    onPreset,
    onStart,
    onEnd,
    onCustom,
}: {
    filter: string;
    label: string;
    startDate: string;
    endDate: string;
    onPreset: (f: string) => void;
    onStart: (v: string) => void;
    onEnd: (v: string) => void;
    onCustom: () => void;
}) {
    const presets: [string, string][] = [
        ['today', 'Today'],
        ['yesterday', 'Yesterday'],
        ['last_7_days', '7 Days'],
        ['this_month', 'This Month'],
        ['all_time', 'All Time'],
    ];
    return (
        <div className="mb-4 mt-2 rounded-lg bg-white px-4 py-3 shadow-sm">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex flex-wrap items-center gap-2 pt-1">
                    <span className="text-sm font-bold text-[#101828]">
                        <svg viewBox="0 0 24 24" className="mr-1 inline h-4 w-4 text-[#4876FF]" fill="currentColor" aria-hidden="true">
                            <path d="M3 5h18l-7 8v5l-4 2v-7L3 5z" />
                        </svg>
                        Filter Data:
                    </span>
                    <span className="rounded border border-blue-200 bg-blue-50 px-2 py-0.5 text-[11.5px] font-semibold text-[#4876FF]">
                        {label}
                    </span>
                </div>
                <div className="flex w-full flex-col items-stretch gap-2 sm:w-auto sm:items-end">
                    <div className="flex w-full flex-nowrap overflow-hidden rounded-md border border-[#4876FF] sm:w-auto" role="group">
                        {presets.map(([value, text]) => (
                            <button
                                key={value}
                                type="button"
                                onClick={() => onPreset(value)}
                                className={
                                    filter === value
                                        ? 'flex-1 whitespace-nowrap bg-[#4876FF] px-1.5 py-1.5 text-[11px] font-medium text-white sm:flex-none sm:px-3 sm:py-1 sm:text-xs'
                                        : 'flex-1 whitespace-nowrap bg-white px-1.5 py-1.5 text-[11px] font-medium text-[#4876FF] hover:bg-blue-50 sm:flex-none sm:px-3 sm:py-1 sm:text-xs'
                                }
                            >
                                {text}
                            </button>
                        ))}
                    </div>
                    <div className="flex w-full items-center gap-1 sm:w-auto">
                        <input
                            type="date"
                            value={startDate}
                            onChange={(e) => onStart(e.target.value)}
                            className="h-[34px] min-w-0 flex-1 rounded border border-slate-300 px-2 text-[11.5px] sm:h-[30px] sm:w-[140px] sm:flex-none"
                            aria-label="Start date"
                        />
                        <span className="text-sm text-slate-500">-</span>
                        <input
                            type="date"
                            value={endDate}
                            onChange={(e) => onEnd(e.target.value)}
                            className="h-[34px] min-w-0 flex-1 rounded border border-slate-300 px-2 text-[11.5px] sm:h-[30px] sm:w-[140px] sm:flex-none"
                            aria-label="End date"
                        />
                        <button
                            type="button"
                            onClick={onCustom}
                            title="Apply Custom Range"
                            className="h-[30px] rounded bg-[#4876FF] px-2.5 text-sm font-bold text-white"
                        >
                            ✓
                        </button>
                    </div>
                </div>
            </div>
        </div>
    );
}

/* ---------------- Stat cards (PHP couter-box) ---------------- */

const ICONS: Record<string, string> = {
    money: 'M2 7a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z',
    crown: 'm3 18 1.5-9L9 13l3-7 3 7 4.5-4L21 18zM4 21h16',
    user: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z',
    users: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8',
    shield: 'M12 22s8-3.6 8-10V5l-8-3-8 3v7c0 6.4 8 10 8 10zM9 12l2 2 4-4',
    shapes: 'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z',
    chat: 'M21 12a8 8 0 0 1-8 8H4l2-3a8 8 0 1 1 15-5z',
    list: 'M8 6h13M8 12h13M8 18h13M3.5 6h.01M3.5 12h.01M3.5 18h.01',
    gift: 'M20 12v9H4v-9M2 7h20v5H2zM12 21V7M12 7a3 3 0 1 1 3-3c0 2-3 3-3 3zM12 7a3 3 0 1 0-3-3c0 2 3 3 3 3z',
    flag: 'M5 21V4h11l-2 4 2 4H5',
    card: 'M3 7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2zM3 10h18',
    doc: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M9 13h6M9 17h6',
    bulb: 'M9 18h6M10 22h4M12 2a7 7 0 0 0-4 12.7c.6.5 1 1.4 1 2.3h6c0-.9.4-1.8 1-2.3A7 7 0 0 0 12 2z',
    headset: 'M4 13a8 8 0 0 1 16 0M3 16a2 2 0 0 1 2-2h1v6H5a2 2 0 0 1-2-2zM21 16a2 2 0 0 0-2-2h-1v6h1a2 2 0 0 0 2-2zM20 20a3 3 0 0 1-3 2h-3',
    wallet: 'M21 12V7H5a2 2 0 0 1 0-4h14v4M3 5v14a2 2 0 0 0 2 2h16v-5M18 12a2 2 0 0 0 0 4h4v-4z',
};

// PHP style.css nth-child icon backgrounds, in card order.
const ICON_BG = ['#edd9ff', '#e1dfff', '#ffe9de', '#cbffeb', '#ddecff', '#fde7fc', '#ddecff', '#cbffeb', '#edd9ff', '#ffe9de'];

interface CardDef {
    value: string;
    label: string;
    icon: string;
    bg?: string;
}

export function fmtTaka(paisa: number): string {
    return `৳${(paisa / 100).toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

function fmtNum(n: number): string {
    return (n ?? 0).toLocaleString('en-US');
}

function cardsFor(data: DashboardData): CardDef[] {
    const s = data.stats;
    const recharge = fmtTaka(s.recharge_amount_paisa ?? 0);
    switch (data.role) {
        case 'admin':
            return [
                { value: recharge, label: 'Recharge Amount', icon: 'flag', bg: '#ffe3ed' },
                { value: fmtNum(s.subcribers), label: 'Plan Subscribes', icon: 'users', bg: '#ffe9de' },
                { value: fmtNum(s.customers), label: 'Total Customers', icon: 'user', bg: '#edd9ff' },
                { value: fmtNum(s.plans), label: 'Total Plans', icon: 'shield', bg: '#cbffeb' },
                { value: fmtNum(s.api_gateways), label: 'Api Gateways', icon: 'shapes', bg: '#d9fbe8' },
                { value: fmtNum(s.andriod_gateways), label: 'Andriod Gateways', icon: 'crown', bg: '#ddecff' },
                { value: fmtNum(s.total_sms), label: 'Total Sms', icon: 'shield', bg: '#ddecff' },
                { value: fmtNum(s.pending_sms), label: 'Pending Sms', icon: 'chat', bg: '#e1dfff' },
                { value: fmtNum(s.success_sms), label: 'Success Sms', icon: 'list', bg: '#cbffeb' },
                { value: fmtNum(s.canceled_sms), label: 'Failed Sms', icon: 'gift', bg: '#ffe9de' },
            ];
        case 'sp':
            return [
                { value: fmtTaka(data.balance_paisa), label: 'My Balance', icon: 'card' },
                { value: fmtNum(s.ssps), label: 'Sub Resellers', icon: 'crown' },
                { value: fmtNum(s.customers), label: 'Direct Customers', icon: 'user' },
                { value: recharge, label: 'Recharge Amount', icon: 'flag' },
                { value: fmtNum(s.total_downline), label: 'Total Downline', icon: 'users' },
                { value: fmtNum(s.total_sms), label: 'Total Sms', icon: 'doc' },
                { value: fmtNum(s.today_sms), label: 'Today Sms', icon: 'gift' },
                { value: fmtNum(s.success_sms), label: 'Success Sms', icon: 'bulb' },
                { value: fmtNum(s.pending_sms), label: 'Pending Sms', icon: 'headset' },
                { value: fmtNum(s.canceled_sms), label: 'Failed Sms', icon: 'shapes' },
            ];
        case 'ssp':
            return [
                { value: fmtTaka(data.balance_paisa), label: 'My Balance', icon: 'card' },
                { value: fmtNum(s.customers), label: 'My Customers', icon: 'user' },
                { value: recharge, label: 'Recharge Amount', icon: 'flag' },
                { value: fmtNum(s.total_sms), label: 'Total Sms', icon: 'doc' },
                { value: fmtNum(s.today_sms), label: 'Today Sms', icon: 'gift' },
                { value: fmtNum(s.success_sms), label: 'Success Sms', icon: 'bulb' },
                { value: fmtNum(s.pending_sms), label: 'Pending Sms', icon: 'headset' },
                { value: fmtNum(s.canceled_sms), label: 'Failed Sms', icon: 'shapes' },
            ];
        default:
            return [
                { value: fmtTaka(data.balance_paisa), label: 'Your Balance', icon: 'money' },
                {
                    value: `৳${(data.tariff.non_masking_paisa / 100).toFixed(2)} / ৳${(data.tariff.masking_paisa / 100).toFixed(2)}`,
                    label: 'Tariff Rate (NM / M)',
                    icon: 'crown',
                },
                { value: recharge, label: 'Recharge Amount', icon: 'flag' },
                { value: fmtNum(s.total_sms), label: 'Total Sms', icon: 'doc' },
                { value: fmtNum(s.pending_sms), label: 'Pending Sms', icon: 'headset' },
                { value: fmtNum(s.success_sms), label: 'Success Sms', icon: 'bulb' },
                { value: fmtNum(s.canceled_sms), label: 'Failed Sms', icon: 'gift' },
                { value: fmtNum(s.groups), label: 'Total Groups', icon: 'users' },
                { value: fmtNum(s.contacts), label: 'Total Contacts', icon: 'user' },
                { value: fmtNum(s.templates), label: 'Total Templates', icon: 'bulb' },
            ];
    }
}

function StatCard({ card, index }: { card: CardDef; index: number }) {
    return (
        <div className="flex items-center rounded-xl bg-white p-3 shadow-[0_4px_24px_rgba(195,208,228,0.3)] sm:p-[15px]">
            <div
                className="mr-2 flex h-9 w-9 shrink-0 sm:h-[45px] sm:w-[45px] items-center justify-center rounded-[10px]"
                style={{ backgroundColor: card.bg ?? ICON_BG[index % ICON_BG.length] }}
            >
                <svg
                    viewBox="0 0 24 24"
                    className="h-6 w-6 text-[#344054]"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.7"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    aria-hidden="true"
                >
                    <path d={ICONS[card.icon] ?? ICONS.doc} />
                </svg>
            </div>
            <div className="min-w-0">
                <h5 className="truncate text-base font-semibold leading-6 text-[#101828] sm:text-xl sm:leading-[30px]">{card.value}</h5>
                <p className="text-xs leading-5 text-[#344054] sm:text-sm sm:leading-[22px]">{card.label}</p>
            </div>
        </div>
    );
}

function StatCards({ data }: { data: DashboardData }) {
    const cards = cardsFor(data);
    const cols = data.role === 'ssp' ? 'xl:grid-cols-4' : 'xl:grid-cols-5';
    return (
        <div className={`mb-[30px] mt-2 grid grid-cols-2 gap-2.5 sm:gap-[15px] lg:grid-cols-3 ${cols}`}>
            {cards.map((card, i) => (
                <StatCard key={card.label} card={card} index={i} />
            ))}
        </div>
    );
}

/* ---------------- Admin gateway live balances ---------------- */

function GatewayBalances({ gateways }: { gateways: GatewayBalance[] }) {
    const [live, setLive] = useState<Record<number, { formatted?: string; success?: boolean }>>({});
    const [refreshing, setRefreshing] = useState(false);
    const started = useRef(false);

    const refresh = useCallback(async () => {
        setRefreshing(true);
        try {
            const res = await getJSON<{
                data: { gateway_id: number; formatted?: string; success?: boolean }[];
            }>('/admin/sms-gateways/balances/all');
            const map: Record<number, { formatted?: string; success?: boolean }> = {};
            for (const row of res.data ?? []) {
                map[row.gateway_id] = { formatted: row.formatted, success: row.success };
            }
            setLive(map);
        } catch {
            // Honest fallback: keep DB last balance / "—", never invent.
        } finally {
            setRefreshing(false);
        }
    }, []);

    // PHP auto-refreshes gateway balances on dashboard load.
    useEffect(() => {
        if (!started.current) {
            started.current = true;
            void refresh();
        }
    }, [refresh]);

    const icons = ['card', 'flag', 'shapes', 'crown', 'doc', 'gift'];
    return (
        <div className="mb-[30px]">
            <div className="mb-5 flex flex-wrap items-center justify-between gap-2">
                <h4 className="text-lg font-bold text-[#101828]">
                    <svg viewBox="0 0 24 24" className="mr-2 inline h-5 w-5 text-[#4876FF]" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                        <path d={ICONS.wallet} />
                    </svg>
                    SMS Gateways Live Balances
                </h4>
                <div className="flex items-center gap-2">
                    <button
                        type="button"
                        onClick={() => void refresh()}
                        className="rounded-md border border-[#4876FF] px-3 py-1 text-sm font-medium text-[#4876FF] hover:bg-blue-50"
                    >
                        <span className={refreshing ? 'inline-block animate-spin' : 'inline-block'}>↻</span> Refresh
                    </button>
                    <Link
                        href="/admin/sms-gateways"
                        className="rounded-md bg-[#4876FF] px-3.5 py-1 text-sm font-medium text-white"
                    >
                        All Gateways →
                    </Link>
                </div>
            </div>
            <div className="grid grid-cols-2 gap-2.5 sm:gap-[15px] lg:grid-cols-3 xl:grid-cols-4">
                {gateways.map((g, i) => {
                    const row = live[g.id];
                    const value =
                        row?.formatted ??
                        (g.last_balance_paisa != null ? fmtTaka(g.last_balance_paisa) : '—');
                    const status =
                        row && row.success === false
                            ? 'Offline'
                            : g.last_balance_status || 'Active';
                    return (
                        <div key={g.id} className="flex items-center rounded-xl bg-white p-3 shadow-[0_4px_24px_rgba(195,208,228,0.3)] sm:p-[15px]">
                            <div
                                className="mr-2 flex h-9 w-9 shrink-0 sm:h-[45px] sm:w-[45px] items-center justify-center rounded-[10px]"
                                style={{ backgroundColor: ICON_BG[i % ICON_BG.length] }}
                            >
                                <svg viewBox="0 0 24 24" className="h-6 w-6 text-[#344054]" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                                    <path d={ICONS[icons[i % icons.length]]} />
                                </svg>
                            </div>
                            <div className="min-w-0">
                                <h5 className="truncate text-base font-semibold leading-6 text-[#101828] sm:text-xl sm:leading-[30px]">{value}</h5>
                                <p className="truncate text-sm leading-[22px] text-[#344054]">
                                    {g.name}{' '}
                                    <span className={status === 'Offline' ? 'text-red-500' : 'text-emerald-600'}>
                                        · {status}
                                    </span>
                                </p>
                            </div>
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

/* ---------------- SP/SSP quick actions ---------------- */

function QuickActions({ role }: { role: 'sp' | 'ssp' }) {
    const primary =
        'rounded-md bg-[#4876FF] px-3.5 py-1.5 text-sm font-medium text-white';
    const outline =
        'rounded-md border border-[#4876FF] px-3.5 py-1.5 text-sm font-medium text-[#4876FF] hover:bg-blue-50';
    const muted =
        'rounded-md border border-slate-300 px-3.5 py-1.5 text-sm font-medium text-slate-600 hover:bg-slate-50';
    const info =
        'rounded-md border border-cyan-500 px-3.5 py-1.5 text-sm font-medium text-cyan-600 hover:bg-cyan-50';
    return (
        <div className="mb-5 flex flex-wrap items-center justify-between gap-2">
            <h4 className="text-lg font-bold text-[#101828]">
                <svg viewBox="0 0 24 24" className="mr-2 inline h-5 w-5 text-amber-500" fill="currentColor" aria-hidden="true"><path d="M13 2 4 14h6l-1 8 9-12h-6l1-8z" /></svg>
                {role === 'sp' ? 'Quick Management Actions' : 'Quick Actions'}
            </h4>
            <div className="flex flex-wrap items-center gap-2">
                {role === 'sp' && (
                    <Link href="/reseller/sub-resellers/create" className={primary}>+ New SSP</Link>
                )}
                <Link href="/reseller/customers/create" className={role === 'sp' ? outline : primary}>
                    + New Customer
                </Link>
                {role === 'sp' && (
                    <Link href="/reseller/sub-resellers" className={muted}>All SSPs</Link>
                )}
                <Link href="/reseller/customers" className={muted}>All Customers</Link>
                <Link href="/reseller/gateways" className={muted}>Payment Gateways</Link>
                <Link href="/reseller/white-label" className={info}>White Label</Link>
            </div>
        </div>
    );
}

/* ---------------- Charts (own SVG, no CDN) ---------------- */

function ChartCard({
    title,
    headerClass,
    period,
    year,
    onYear,
    children,
}: {
    title: string;
    headerClass: string;
    period: string;
    year: number;
    onYear: (y: string) => void;
    children: React.ReactNode;
}) {
    const years: number[] = [];
    for (let y = year; y >= 2022; y--) years.push(y);
    return (
        <div className="mb-[30px] min-w-0 max-w-full overflow-hidden rounded-xl bg-white shadow-[0_1px_2px_rgba(12,26,75,0.24),0_3px_8px_-1px_rgba(71,50,50,0.05)]">
            <div className={`flex flex-wrap items-center justify-between gap-2 px-5 py-2.5 ${headerClass}`}>
                <div className="flex flex-wrap items-center gap-2">
                    <h4 className="text-base font-semibold text-[#101828]">{title}</h4>
                    <span className="rounded border border-blue-200 bg-blue-50 px-2 py-0.5 text-[11px] text-[#4876FF]">
                        {period}
                    </span>
                </div>
                <select
                    defaultValue={String(year)}
                    onChange={(e) => onYear(e.target.value)}
                    className="rounded border border-slate-300 bg-white px-2 py-1 text-sm"
                    aria-label={`${title} year`}
                >
                    {years.map((y) => (
                        <option key={y} value={y}>{y}</option>
                    ))}
                </select>
            </div>
            <div className="min-w-0 p-4">{children}</div>
        </div>
    );
}

function LineChart({ labels, values, title }: { labels: string[]; values: number[]; title: string }) {
    const W = 720;
    const H = 300;
    const padL = 44;
    const padR = 12;
    const padT = 34;
    const padB = 30;
    const max = Math.max(1, ...values);
    const niceMax = Math.ceil(max / 4) * 4 || 4;
    const x = (i: number) =>
        padL + (values.length <= 1 ? 0 : (i * (W - padL - padR)) / (values.length - 1));
    const y = (v: number) => padT + (1 - v / niceMax) * (H - padT - padB);
    const points = values.map((v, i) => `${x(i)},${y(v)}`).join(' ');
    const area = `${padL},${H - padB} ${points} ${x(values.length - 1)},${H - padB}`;
    // Hourly (24) shows every 2nd label like the old panel; others thin out.
    const step = labels.length > 16 ? 2 : labels.length > 10 ? Math.ceil(labels.length / 10) : 1;
    return (
        <svg viewBox={`0 0 ${W} ${H}`} className="block h-auto w-full max-w-full" role="img" aria-label={title}>
            <defs>
                <linearGradient id="dash-area" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="#4876FF" stopOpacity="0.85" />
                    <stop offset="100%" stopColor="#3282F1" stopOpacity="0" />
                </linearGradient>
            </defs>
            <circle cx={W / 2 - 130} cy={14} r={5} fill="#4876FF" />
            <text x={W / 2 - 120} y={18} fontSize={13} fill="#344054">{title}</text>
            {[0, 1, 2, 3, 4].map((i) => {
                const v = (niceMax / 4) * i;
                return (
                    <g key={i}>
                        <line x1={padL} x2={W - padR} y1={y(v)} y2={y(v)} stroke="#e5e7eb" strokeWidth={1} />
                        <text x={padL - 6} y={y(v) + 4} fontSize={11} fill="#667085" textAnchor="end">
                            {Math.round(v)}
                        </text>
                    </g>
                );
            })}
            {values.length > 0 && <polygon points={area} fill="url(#dash-area)" />}
            {values.length > 0 && (
                <polyline points={points} fill="none" stroke="#4876FF" strokeWidth={2} strokeLinejoin="round" />
            )}
            {values.map((v, i) => (
                <circle key={i} cx={x(i)} cy={y(v)} r={2.5} fill="#4876FF">
                    <title>{`${labels[i]}: ${v}`}</title>
                </circle>
            ))}
            {labels.map((label, i) =>
                i % step === 0 ? (
                    <text key={i} x={x(i)} y={H - 8} fontSize={11} fill="#667085" textAnchor="middle">
                        {label}
                    </text>
                ) : null,
            )}
        </svg>
    );
}

function DonutChart({ delivered, failed }: { delivered: number; failed: number }) {
    const total = delivered + failed;
    const r = 80;
    const c = 2 * Math.PI * r;
    const deliveredLen = total > 0 ? (delivered / total) * c : 0;
    const failedLen = total > 0 ? (failed / total) * c : 0;
    return (
        <div>
            <div className="mb-1 flex flex-wrap items-center justify-center gap-x-5 gap-y-1 text-[13px] text-[#344054]">
                <span>
                    <span className="mr-1.5 inline-block h-2.5 w-2.5 rounded-full bg-[#2CE78D]" />
                    SMS Delivered: {fmtNum(delivered)}
                </span>
                <span>
                    <span className="mr-1.5 inline-block h-2.5 w-2.5 rounded-full bg-[#4876FF]" />
                    SMS Failed: {fmtNum(failed)}
                </span>
            </div>
            <svg viewBox="0 0 240 240" className="mx-auto w-full max-w-[280px]" role="img" aria-label="SMS Report">
                <circle cx={120} cy={120} r={r} fill="none" stroke="#e5e7eb" strokeWidth={30} />
                {deliveredLen > 0 && (
                    <circle
                        cx={120} cy={120} r={r} fill="none" stroke="#2CE78D" strokeWidth={30}
                        strokeDasharray={`${deliveredLen} ${c - deliveredLen}`}
                        transform="rotate(-90 120 120)"
                    >
                        <title>{`SMS Delivered: ${delivered}`}</title>
                    </circle>
                )}
                {failedLen > 0 && (
                    <circle
                        cx={120} cy={120} r={r} fill="none" stroke="#4876FF" strokeWidth={30}
                        strokeDasharray={`${failedLen} ${c - failedLen}`}
                        strokeDashoffset={-deliveredLen}
                        transform="rotate(-90 120 120)"
                    >
                        <title>{`SMS Failed: ${failed}`}</title>
                    </circle>
                )}
            </svg>
        </div>
    );
}

/* ---------------- Recent tables ---------------- */

function TableCard({
    title,
    period,
    action,
    children,
}: {
    title: string;
    period: string | null;
    action?: React.ReactNode;
    children: React.ReactNode;
}) {
    return (
        <div className="mb-[30px] min-w-0 max-w-full overflow-hidden rounded-xl bg-white shadow-[0_1px_2px_rgba(12,26,75,0.24),0_3px_8px_-1px_rgba(71,50,50,0.05)]">
            <div className="flex flex-wrap items-center justify-between gap-2 bg-[#ffa31a26] px-5 py-2.5">
                <div className="flex flex-wrap items-center gap-2">
                    <h4 className="text-base font-semibold text-[#101828]">{title}</h4>
                    {period && (
                        <span className="rounded border border-blue-200 bg-blue-50 px-2 py-0.5 text-[11px] text-[#4876FF]">
                            {period}
                        </span>
                    )}
                </div>
                {action}
            </div>
            <div className="p-4">
                <div className="overflow-x-auto rounded-lg border border-slate-200">{children}</div>
            </div>
        </div>
    );
}

const thClass = 'border-b border-slate-300 bg-slate-200 px-4 py-2.5 text-left text-sm font-semibold text-[#101828]';
const tdClass = 'border-b border-slate-100 px-4 py-2.5 text-sm text-[#344054]';

function fmtDate(iso: string | null): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    return d.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' }).replace(/ /g, ' ');
}

function timeAgo(iso: string): string {
    const then = new Date(iso).getTime();
    if (Number.isNaN(then)) return 'N/A';
    const sec = Math.max(0, Math.floor((Date.now() - then) / 1000));
    if (sec < 60) return 'just now';
    const min = Math.floor(sec / 60);
    if (min < 60) return `${min} minute${min === 1 ? '' : 's'} ago`;
    const hr = Math.floor(min / 60);
    if (hr < 24) return `${hr} hour${hr === 1 ? '' : 's'} ago`;
    const day = Math.floor(hr / 24);
    if (day < 30) return `${day} day${day === 1 ? '' : 's'} ago`;
    const month = Math.floor(day / 30);
    if (month < 12) return `${month} month${month === 1 ? '' : 's'} ago`;
    const year = Math.floor(month / 12);
    return `${year} year${year === 1 ? '' : 's'} ago`;
}

function StatusBadge({ label }: { label: string }) {
    const cls =
        label === 'Success'
            ? 'bg-emerald-500 text-white'
            : label === 'Pending'
              ? 'bg-amber-400 text-slate-900'
              : 'bg-red-500 text-white';
    return <span className={`rounded px-2 py-0.5 text-xs font-semibold ${cls}`}>{label}</span>;
}

function RecentCustomersTable({ rows, period }: { rows: RecentCustomer[]; period: string }) {
    return (
        <TableCard title="New Registered Customers" period={period}>
            <table className="w-full min-w-[640px]">
                <thead>
                    <tr>
                        <th className={thClass}>SL</th>
                        <th className={thClass}>Image</th>
                        <th className={thClass}>Name</th>
                        <th className={thClass}>Email</th>
                        <th className={thClass}>Plan (Duration)</th>
                        <th className={thClass}>Expire Date</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map((u, i) => {
                        const img = imageUrl(u.image || null);
                        return (
                            <tr key={u.id}>
                                <td className={tdClass}>{i + 1}</td>
                                <td className={tdClass}>
                                    {img ? (
                                        <img src={img} alt="" className="h-10 w-10 rounded-full object-cover" />
                                    ) : (
                                        <span className="flex h-10 w-10 items-center justify-center rounded-full bg-[#e1dfff] font-semibold text-[#4876FF]">
                                            {(u.name || '?').charAt(0).toUpperCase()}
                                        </span>
                                    )}
                                </td>
                                <td className={tdClass}>
                                    <div className="font-bold capitalize text-[#101828]">{u.name}</div>
                                    {u.username && (
                                        <small className="font-mono text-[#4876FF]">@{u.username}</small>
                                    )}
                                </td>
                                <td className={tdClass}>{u.email}</td>
                                <td className={tdClass}>
                                    {u.plan_title} (<small>{u.plan_duration}</small>)
                                </td>
                                <td className={tdClass}>{fmtDate(u.will_expire)}</td>
                            </tr>
                        );
                    })}
                    {rows.length === 0 && (
                        <tr>
                            <td colSpan={6} className="px-4 py-6 text-center text-sm text-slate-500">
                                No customers registered in this period
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </TableCard>
    );
}

function RecentMessagesTable({ data, period }: { data: DashboardData; period: string | null }) {
    const rows = data.recent_messages ?? [];
    if (data.role === 'customer') {
        return (
            <TableCard title="Recent Messages" period={period}>
                <table className="w-full min-w-[720px]">
                    <thead>
                        <tr>
                            <th className={thClass}>SL.</th>
                            <th className={thClass}>Senderid ID</th>
                            <th className={thClass}>Number</th>
                            <th className={thClass}>Source</th>
                            <th className={thClass}>Contents</th>
                            <th className={thClass}>Created At</th>
                            <th className={thClass}>Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((m, i) => (
                            <tr key={m.id}>
                                <td className={tdClass}>{i + 1}</td>
                                <td className={tdClass}>{m.sender}</td>
                                <td className={tdClass}>{m.number}</td>
                                <td className={tdClass}>
                                    {m.source.toLowerCase() === 'api' ? (
                                        <span className="rounded bg-cyan-400 px-2 py-1 text-[11px] font-semibold text-slate-900">&lt;/&gt; API</span>
                                    ) : (
                                        <span className="rounded bg-[#4876FF] px-2 py-1 text-[11px] font-semibold text-white">Web</span>
                                    )}
                                </td>
                                <td className={tdClass}>
                                    {m.contents.length > 25 ? `${m.contents.slice(0, 25)}...` : m.contents}
                                </td>
                                <td className={tdClass}>{fmtDate(m.created_at)}</td>
                                <td className={tdClass}><StatusBadge label={m.status_label} /></td>
                            </tr>
                        ))}
                        {rows.length === 0 && (
                            <tr>
                                <td colSpan={7} className="px-4 py-6 text-center text-sm text-slate-500">
                                    No recent messages found
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </TableCard>
        );
    }
    const isSp = data.role === 'sp';
    return (
        <TableCard
            title={isSp ? 'Recent Downline SMS Activity' : 'Recent Customer SMS Activity'}
            period={null}
            action={
                <Link
                    href="/reseller/traffic-reports"
                    className="rounded-md border border-[#4876FF] px-3.5 py-1 text-sm font-medium text-[#4876FF] hover:bg-blue-50"
                >
                    View All Activity →
                </Link>
            }
        >
            <table className="w-full min-w-[720px]">
                <thead>
                    <tr>
                        <th className={thClass}>SL</th>
                        <th className={thClass}>{isSp ? 'User' : 'Customer'}</th>
                        <th className={thClass}>Recipient</th>
                        <th className={thClass}>Message</th>
                        <th className={thClass}>Charge</th>
                        <th className={thClass}>Status</th>
                        <th className={thClass}>Time</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map((m, i) => (
                        <tr key={m.id}>
                            <td className={tdClass}>{i + 1}</td>
                            <td className={tdClass}>
                                <strong className="text-[#101828]">{m.user_name || 'User'}</strong>
                                <br />
                                <small className="text-slate-500">@{m.username}</small>
                            </td>
                            <td className={tdClass}>{m.number}</td>
                            <td className={`${tdClass} max-w-[250px] truncate`}>{m.contents}</td>
                            <td className={tdClass}>{fmtTaka(m.charge_paisa)}</td>
                            <td className={tdClass}><StatusBadge label={m.status_label} /></td>
                            <td className={tdClass}>{timeAgo(m.created_at)}</td>
                        </tr>
                    ))}
                    {rows.length === 0 && (
                        <tr>
                            <td colSpan={7} className="px-4 py-6 text-center text-sm text-slate-500">
                                No SMS activity recorded yet.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </TableCard>
    );
}

/* Kept for compatibility with earlier imports. */
export function CampaignTable({ campaigns }: { campaigns: Campaign[] }) {
    if (campaigns.length === 0) {
        return <p className="text-sm text-slate-600">No campaign yet.</p>;
    }
    return (
        <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
            <table className="w-full min-w-[720px] text-left text-sm">
                <thead className="border-b border-slate-300 bg-slate-200">
                    <tr>
                        <th className="px-4 py-2">ID</th>
                        <th className="px-4 py-2">Sender</th>
                        <th className="px-4 py-2">Message</th>
                        <th className="px-4 py-2">recipients</th>
                        <th className="px-4 py-2">Segment</th>
                        <th className="px-4 py-2">Cost</th>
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
                            <td className="px-4 py-2"><span className="rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-800">{c.status}</span></td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
