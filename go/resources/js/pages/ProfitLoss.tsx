import { Link } from '@inertiajs/react';
import Layout, { cardClass } from '../components/Layout';

interface Row {
    user_id: number; name: string; email: string;
    messages: number; segments: number; cost_paisa: number; profit_paisa: number;
}
interface Props {
    rows: Row[]; preset: string; from: string; to: string;
    total_profit_paisa: number; total_cost_paisa: number;
}
const presets = ['today', 'yesterday', 'last_7_days', 'last_month', 'all_time'];

export default function ProfitLoss({ rows, preset, from, to, total_profit_paisa, total_cost_paisa }: Props) {
    return (
        <Layout title="Profit / Loss Report">
            <p className="mb-4 text-sm text-slate-600">{from} → {to} · মোট profit <strong>৳{(total_profit_paisa / 100).toFixed(2)}</strong> · downline cost ৳{(total_cost_paisa / 100).toFixed(2)}</p>
            <div className="mb-6 flex flex-wrap gap-2 text-sm">
                {presets.map((p) => (
                    <Link key={p} href={`/reseller/profit-loss?preset=${p}`}
                        className={`rounded border px-3 py-1.5 ${p === preset ? 'border-emerald-600 bg-emerald-50' : 'border-slate-300 bg-white'}`}>{p}</Link>
                ))}
            </div>
            <div className={cardClass}>
                <table className="w-full text-left text-sm">
                    <thead><tr className="border-b"><th className="py-2">User</th><th>Messages</th><th>Segments</th><th>Cost</th><th>Profit</th></tr></thead>
                    <tbody>
                        {rows.map((row) => (
                            <tr key={row.user_id} className="border-b border-slate-100">
                                <td className="py-2">{row.name}<br /><span className="text-slate-500">{row.email}</span></td>
                                <td>{row.messages}</td><td>{row.segments}</td>
                                <td>৳{(row.cost_paisa / 100).toFixed(2)}</td>
                                <td className="font-medium text-emerald-700">৳{(row.profit_paisa / 100).toFixed(2)}</td>
                            </tr>
                        ))}
                        {rows.length === 0 && <tr><td colSpan={5} className="py-6 text-center text-slate-500">এই সময়ে downline SMS নেই।</td></tr>}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
