import { Form } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import { taka } from '../types';

type Row = Record<string, string | number | null>;

interface Filters {
    search?: string;
    from?: string;
    to?: string;
    status?: string;
    source?: string;
    operator?: string;
    sender?: string;
}

interface Props {
    report: string;
    rows: Row[];
    summary: Record<string, unknown>;
    filters?: Filters;
    balance_paisa?: number;
}

const TITLES: Record<string, string> = {
    expenses: 'Expense Summary',
    analytics: 'Advanced Analytics',
    advanced: 'Advanced Analytics',
    quick: 'Quick SMS Report',
    group: 'Group SMS Report',
    campaign: 'Campaigns SMS Report',
    subscription: 'Subscriptions Report',
    recharge: 'Recharges Report',
    transactions: 'Transactions Report',
};

const COLUMN_TITLES: Record<string, string> = {
    id: 'SL',
    user: 'User Name',
    user_id: 'User',
    ip_address: 'Source IP',
    campaign_id: 'Campaign',
    sender: 'Caller ID',
    recipient: 'Recipient Number',
    body: 'Content',
    source: 'Channel',
    operator: 'Operator',
    encoding: 'SMS Type',
    segments: 'SMS Count',
    cost_paisa: 'Cost',
    status: 'Status',
    created_at: 'Submit Time',
    plan: 'Plan Name',
    invoice_no: 'Invoice No',
    price_paisa: 'Price',
    total_sms: 'Total SMS',
    will_expire: 'Will Expire',
    amount_paisa: 'Amount',
    balance_after_paisa: 'Balance After',
    type: 'Type',
    reference: 'Reference',
    description: 'Description',
};

const MESSAGE_REPORTS = ['quick', 'group', 'campaign', 'expenses', 'analytics', 'advanced'];
const OPERATOR_LABELS: Record<string, string> = {
    gp: 'Grameenphone (GP)',
    bl: 'Banglalink (BL)',
    robi: 'Robi',
    teletalk: 'Teletalk',
    other: 'Other',
};

function iso(d: Date): string {
    return d.toISOString().slice(0, 10);
}

function presetRange(preset: string): [string, string] {
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    switch (preset) {
        case 'today':
            return [iso(today), iso(today)];
        case 'yesterday': {
            const y = new Date(today);
            y.setDate(y.getDate() - 1);
            return [iso(y), iso(y)];
        }
        case 'last7': {
            const from = new Date(today);
            from.setDate(from.getDate() - 6);
            return [iso(from), iso(today)];
        }
        case 'this-month':
            return [iso(new Date(now.getFullYear(), now.getMonth(), 1)), iso(today)];
        case 'last-month':
            return [
                iso(new Date(now.getFullYear(), now.getMonth() - 1, 1)),
                iso(new Date(now.getFullYear(), now.getMonth(), 0)),
            ];
        default:
            return ['', ''];
    }
}

const PRESETS: [string, string][] = [
    ['today', 'Today'],
    ['yesterday', 'Yesterday'],
    ['last7', 'Last 7 Days'],
    ['this-month', 'This Month'],
    ['last-month', 'Last Month'],
    ['all', 'All Time'],
];

export default function ReportNamed({ report, rows, summary, filters = {}, balance_paisa }: Props) {
    const [preset, setPreset] = useState('all');
    const [from, setFrom] = useState(filters.from ?? '');
    const [to, setTo] = useState(filters.to ?? '');
    const [detail, setDetail] = useState<Row | null>(null);
    const isMessage = MESSAGE_REPORTS.includes(report);
    const path = typeof window !== 'undefined' ? window.location.pathname : '';

    const columns = useMemo(() => {
        if (rows.length === 0) return [];
        const keys = Object.keys(rows[0]);
        // PHP column order for message reports; SL first, drop user_id.
        const preferred = ['id', 'user', 'recipient', 'body', 'sender', 'encoding', 'segments', 'cost_paisa', 'status', 'operator', 'source', 'created_at', 'ip_address'];
        const ordered = preferred.filter((k) => keys.includes(k));
        return [...ordered, ...keys.filter((k) => !ordered.includes(k) && k !== 'user_id' && k !== 'campaign_id')];
    }, [rows]);

    const byStatus = (summary.by_status ?? {}) as Record<string, number>;
    const byOperator = (summary.by_operator ?? {}) as Record<string, Record<string, number>>;
    const total = Number(summary.total ?? rows.length);
    const delivered = byStatus.delivered ?? 0;
    const failed = (byStatus.failed ?? 0) + (byStatus.undelivered ?? 0);
    const pending = (byStatus.queued ?? 0) + (byStatus.sent ?? 0);
    const spent = Number(summary.cost_paisa ?? summary.amount_paisa ?? 0);
    const sla = typeof summary.delivery_rate === 'number' ? Math.round(summary.delivery_rate * 100) : null;

    const kpis: [string, string][] = isMessage
        ? [
              ['Total SMS', String(total)],
              ['Delivered', String(delivered)],
              ...(sla !== null ? [['Delivered SLA', `${sla}%`] as [string, string]] : []),
              ['Failed', String(failed)],
              ['Pending', String(pending)],
              ['Total Spent', taka(spent)],
              ...(balance_paisa !== undefined ? [['Wallet Balance', taka(balance_paisa)] as [string, string]] : []),
          ]
        : [
              ['Total', String(total)],
              ['Amount', taka(Number(summary.amount_paisa ?? 0))],
              ...(summary.approved_paisa !== undefined
                  ? [['Approved', taka(Number(summary.approved_paisa))] as [string, string]]
                  : []),
              ...(summary.credits_paisa !== undefined
                  ? [
                        ['Credits', taka(Number(summary.credits_paisa))] as [string, string],
                        ['Debits', taka(Math.abs(Number(summary.debits_paisa ?? 0)))] as [string, string],
                    ]
                  : []),
          ];

    const exportQuery = new URLSearchParams(
        Object.entries({ ...filters, from, to }).filter(([, v]) => v) as [string, string][],
    ).toString();

    const cell = (col: string, value: Row[string]) => {
        if (value === null || value === undefined || value === '') return '—';
        if (col.endsWith('_paisa')) return taka(Number(value));
        if (col === 'source') return value === 'web' ? 'Web' : value === 'api' ? 'API' : String(value);
        if (col === 'operator') return OPERATOR_LABELS[String(value)] ?? String(value);
        return String(value);
    };

    return (
        <Layout title={TITLES[report] ?? `Report — ${report}`}>
            <div className="mb-4 flex flex-wrap gap-2">
                {PRESETS.map(([value, label]) => (
                    <button
                        key={value}
                        type="button"
                        onClick={() => {
                            setPreset(value);
                            const [f, t] = presetRange(value);
                            setFrom(f);
                            setTo(t);
                        }}
                        className={`rounded-md border px-3 py-1.5 text-sm ${preset === value ? 'border-[#4876FF] bg-[#4876FF] text-white' : 'border-slate-300 bg-white'}`}
                    >
                        {label}
                    </button>
                ))}
                <span className="ml-auto flex gap-3 text-sm">
                    <a href={`${path}/export${exportQuery ? `?${exportQuery}` : ''}`} className="inline-flex items-center gap-1 rounded-full border border-emerald-300 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50">
                        Export CSV
                    </a>
                    <button type="button" onClick={() => window.print()} className="inline-flex items-center gap-1 rounded-full border border-[#4876FF] px-2.5 py-1 text-xs font-medium text-[#4876FF] hover:bg-blue-50">
                        ⎙ Print
                    </button>
                </span>
            </div>

            <Form action={path} method="get" className={`${cardClass} mb-6 flex flex-wrap items-end gap-3`}>
                {({ processing }) => (
                    <>
                        <label className="min-w-40 flex-1 text-sm">
                            Search
                            <input name="search" defaultValue={filters.search ?? ''} placeholder="Search..." className={inputClass} />
                        </label>
                        <label className="text-sm">
                            From
                            <input name="from" type="date" value={from} onChange={(e) => setFrom(e.target.value)} className={`${inputClass} sm:w-40`} />
                        </label>
                        <label className="text-sm">
                            To
                            <input name="to" type="date" value={to} onChange={(e) => setTo(e.target.value)} className={`${inputClass} sm:w-40`} />
                        </label>
                        {isMessage && (
                            <>
                                <label className="text-sm">
                                    Sender ID
                                    <input name="sender" defaultValue={filters.sender ?? ''} placeholder="Sender ID" className={`${inputClass} sm:w-32`} />
                                </label>
                                <label className="text-sm">
                                    Operator
                                    <select name="operator" defaultValue={filters.operator ?? ''} className={`${inputClass} sm:w-36`}>
                                        <option value="">All operators</option>
                                        <option value="gp">GP</option>
                                        <option value="bl">BL</option>
                                        <option value="robi">Robi</option>
                                        <option value="teletalk">Teletalk</option>
                                    </select>
                                </label>
                                <label className="text-sm">
                                    Source
                                    <select name="source" defaultValue={filters.source ?? ''} className={`${inputClass} sm:w-32`}>
                                        <option value="">All</option>
                                        <option value="web">Web</option>
                                        <option value="api">API</option>
                                        <option value="group">Group</option>
                                        <option value="file">Bulk/File</option>
                                        <option value="campaign">Campaign</option>
                                    </select>
                                </label>
                                <label className="text-sm">
                                    Status
                                    <select name="status" defaultValue={filters.status ?? ''} className={`${inputClass} sm:w-36`}>
                                        <option value="">All statuses</option>
                                        {['queued', 'sent', 'delivered', 'failed', 'undelivered', 'cancelled'].map((s) => (
                                            <option key={s} value={s}>{s}</option>
                                        ))}
                                    </select>
                                </label>
                            </>
                        )}
                        <button type="submit" disabled={processing} className={buttonClass}>
                            Filter
                        </button>
                    </>
                )}
            </Form>

            <div className="mb-6 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                {kpis.map(([label, value]) => (
                    <div key={label} className={cardClass}>
                        <p className="text-sm text-slate-500">{label}</p>
                        <p className="mt-1 text-2xl font-bold">{value}</p>
                    </div>
                ))}
            </div>

            {Object.keys(byOperator).length > 0 && (
                <div className="mb-6 overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                    <table className="w-full min-w-[720px] text-left text-sm">
                        <thead className="border-b border-slate-300 bg-slate-200">
                            <tr>
                                <th className="px-4 py-2">Operator</th>
                                <th className="px-4 py-2">Total</th>
                                <th className="px-4 py-2">Delivered</th>
                                <th className="px-4 py-2">Failed</th>
                                <th className="px-4 py-2">Cost</th>
                            </tr>
                        </thead>
                        <tbody>
                            {Object.entries(byOperator).map(([op, v]) => (
                                <tr key={op} className="border-b border-slate-100">
                                    <td className="px-4 py-2">{OPERATOR_LABELS[op] ?? op}</td>
                                    <td className="px-4 py-2">{v.total ?? 0}</td>
                                    <td className="px-4 py-2">{v.delivered ?? 0}</td>
                                    <td className="px-4 py-2">{v.failed ?? 0}</td>
                                    <td className="px-4 py-2">{taka(v.cost_paisa ?? 0)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            {columns.map((col) => (
                                <th key={col} className="px-4 py-2">{COLUMN_TITLES[col] ?? col}</th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((row, i) => (
                            <tr key={i} className="border-b border-slate-100 align-top">
                                {columns.map((col) => (
                                    <td key={col} className="max-w-xs truncate px-4 py-2">
                                        {col === 'id' ? (
                                            i + 1
                                        ) : col === 'body' ? (
                                            <button type="button" onClick={() => setDetail(row)} className="max-w-xs truncate text-left text-[#4876FF] underline">
                                                {cell(col, row[col])}
                                            </button>
                                        ) : col === 'status' ? (
                                            <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${String(row[col] ?? '') === 'approved' || String(row[col] ?? '') === 'completed' || String(row[col] ?? '') === 'delivered' || String(row[col] ?? '') === 'sent' || String(row[col] ?? '') === 'active' ? 'bg-emerald-100 text-emerald-800' : String(row[col] ?? '') === 'rejected' || String(row[col] ?? '') === 'failed' || String(row[col] ?? '') === 'cancelled' || String(row[col] ?? '') === 'canceled' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'}`}>{String(row[col] ?? '')}</span>
                                        ) : (
                                            cell(col, row[col])
                                        )}
                                    </td>
                                ))}
                            </tr>
                        ))}
                        {rows.length === 0 && (
                            <tr>
                                <td colSpan={Math.max(columns.length, 1)} className="px-4 py-6 text-center text-slate-500">
                                    No data in this report.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>

            {detail && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" role="dialog" aria-modal="true">
                    <div className="w-full max-w-lg rounded-lg bg-white p-5 shadow-xl">
                        <h2 className="mb-3 font-semibold">SMS Details</h2>
                        <dl className="space-y-1 text-sm">
                            {[
                                ['Sender ID', cell('sender', detail.sender)],
                                ['Number', cell('recipient', detail.recipient)],
                                ['Source', cell('source', detail.source)],
                                ['SMS Count (parts)', cell('segments', detail.segments)],
                                ['Cost', cell('cost_paisa', detail.cost_paisa)],
                                ['Status', cell('status', detail.status)],
                                ['Date & Time', cell('created_at', detail.created_at)],
                            ].map(([k, v]) => (
                                <div key={k} className="flex justify-between gap-4">
                                    <dt className="text-slate-500">{k}</dt>
                                    <dd className="font-medium">{v}</dd>
                                </div>
                            ))}
                        </dl>
                        <p className="mt-3 rounded bg-slate-50 px-3 py-2 text-sm whitespace-pre-wrap">{String(detail.body ?? '')}</p>
                        <div className="mt-4 flex gap-3">
                            <button
                                type="button"
                                onClick={() => navigator.clipboard?.writeText(String(detail.body ?? ''))}
                                className="rounded-md border border-slate-300 px-4 py-2 text-sm"
                            >
                                Copy
                            </button>
                            <button type="button" onClick={() => setDetail(null)} className={buttonClass}>
                                Close
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </Layout>
    );
}
