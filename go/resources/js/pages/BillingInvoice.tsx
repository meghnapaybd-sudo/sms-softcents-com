import { Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass } from '../components/Layout';

interface Invoice {
    kind: 'recharge' | 'subscriber';
    id: number;
    invoice_no: string;
    status: string;
    amount: string;
    amount_paisa: number;
    customer_name?: string;
    customer_email?: string;
    customer_phone?: string | null;
    plan_title?: string;
    total_sms?: number;
    will_expire?: string | null;
    notes?: string | null;
    created_at: string;
    admin?: boolean;
}

export default function BillingInvoice({ invoice }: { invoice: Invoice }) {
    const prefix = invoice.admin ? '/admin/billing' : '/billing';
    const printBase = invoice.kind === 'recharge'
        ? `${prefix}/recharges/${invoice.id}/print`
        : `${prefix}/subscribers/${invoice.id}/print`;
    const rows: [string, string][] = [
        ['Invoice No', invoice.invoice_no],
        ['Customer', invoice.customer_name ?? ''],
        ['Email', invoice.customer_email ?? ''],
        ['Phone', invoice.customer_phone ?? ''],
        ['Plan', invoice.plan_title ?? ''],
        ['Status', invoice.status],
        ['Amount', invoice.amount],
        ['Total SMS', invoice.total_sms ? String(invoice.total_sms) : ''],
        ['Will Expire', invoice.will_expire ? invoice.will_expire.slice(0, 10) : ''],
        ['Date', invoice.created_at?.slice(0, 16).replace('T', ' ') ?? ''],
        ['Notes', invoice.notes ?? ''],
    ];
    return (
        <Layout title={invoice.kind === 'recharge' ? 'Recharge Invoice' : 'Plan Subscription Invoice'}>
            <div className={`${cardClass} max-w-xl`}>
                <h2 className="mb-1 font-semibold">SOFTCENTS SYSTEMS</h2>
                <p className="mb-4 text-sm text-slate-600">{invoice.invoice_no}</p>
                <table className="w-full min-w-0 text-left text-sm">
                    <tbody>
                        {rows.filter(([, v]) => v !== '').map(([label, value]) => (
                            <tr key={label} className="border-b border-slate-100">
                                <td className="py-2 pr-4 font-medium text-slate-600">{label}</td>
                                <td className="py-2">{value}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <div className="mt-4 flex flex-wrap gap-3">
                    <a href={printBase} target="_blank" rel="noreferrer" className={buttonClass}>⎙ Print Invoice</a>
                    <Link href="/billing" className="inline-flex items-center rounded border border-slate-300 px-4 py-2 text-sm">← Back to Billing</Link>
                </div>
            </div>
        </Layout>
    );
}
