import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SenderIp } from '../types';

export default function SenderIps({ ips, search = '', current_ip, mode }: {
    ips: Paginator<SenderIp>;
    search?: string;
    current_ip?: string;
    mode?: string;
}) {
    const offset = (ips.current_page - 1) * ips.per_page;
    const enforced = mode === 'enforced';
    return (
        <Layout title="IP Whitelist">
            <div className={`mb-6 rounded-lg border px-4 py-3 text-sm ${enforced ? 'border-amber-200 bg-amber-50 text-amber-900' : 'border-sky-200 bg-sky-50 text-sky-900'}`}>
                <p>
                    Your current IP: <strong>{current_ip ?? '—'}</strong> · Mode:{' '}
                    <strong>{enforced ? 'Enforced (API works only from whitelisted IPs)' : 'Unrestricted (no active whitelist, API works from any IP)'}</strong>
                </p>
                {current_ip && (
                    <Form action="/sender-ips" method="post" className="mt-2">
                        <input type="hidden" name="ip_address" value={current_ip} />
                        <input type="hidden" name="note" value="My current IP" />
                        <button type="submit" className={buttonClass}>
                            Whitelist My Current IP ({current_ip})
                        </button>
                    </Form>
                )}
            </div>

            <details className="mb-4">
                <summary className="inline-flex min-h-11 cursor-pointer items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 sm:min-h-0 sm:py-2">+ Add IP / CIDR</summary>
                <div className="mt-3 max-w-md rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5">
                <Form action="/sender-ips" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="ip_address" required placeholder="e.g. 103.10.20.30 or 103.10.20.0/24" className={inputClass} />
                            {errors.ip_address && <span className="text-sm text-red-600">{errors.ip_address}</span>}
                            <input name="note" placeholder="Note (optional)" className={inputClass} />
                            <button type="submit" disabled={processing} className={buttonClass}>Add to Whitelist</button>
                        </>
                    )}
                </Form>
                </div>
            </details>

            <Form action="/sender-ips" method="get" className={`${cardClass} mb-4 flex flex-wrap gap-2`}>
                <input name="search" defaultValue={search} placeholder="Search by IP or note" className={`${inputClass} min-w-48 flex-1`} />
                <button type="submit" className={buttonClass}>Search</button>
            </Form>

            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white shadow-sm">
                <table className="w-full min-w-[720px] text-left text-sm">
                    <thead className="border-b border-slate-300 bg-slate-200">
                        <tr>
                            <th className="px-4 py-2">SL</th>
                            <th className="px-4 py-2">IP Address / Subnet</th>
                            <th className="px-4 py-2">Note</th>
                            <th className="px-4 py-2">Added Date</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {ips.data.map((ip, i) => (
                            <tr key={ip.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{offset + i + 1}</td>
                                <td className="px-4 py-2 font-medium">
                                    {ip.ip_address}
                                    {current_ip === ip.ip_address && (
                                        <span className="ml-2 rounded-full bg-sky-100 px-2 py-0.5 text-xs text-sky-800">current</span>
                                    )}
                                </td>
                                <td className="px-4 py-2">{ip.note}</td>
                                <td className="px-4 py-2">{new Date(ip.created_at).toLocaleString()}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/sender-ips/${ip.id}/toggle-status`} method="post">
                                        <button
                                            type="submit"
                                            role="switch"
                                            aria-checked={ip.status}
                                            title={ip.status ? 'Active — click to deactivate' : 'Inactive — click to activate'}
                                            className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${ip.status ? 'bg-emerald-500' : 'bg-slate-300'}`}
                                        >
                                            <span className={`inline-block h-5 w-5 rounded-full bg-white shadow transition-transform ${ip.status ? 'translate-x-5' : 'translate-x-0.5'}`} />
                                        </button>
                                        <span className={`ml-2 rounded-full px-2 py-0.5 text-xs font-medium ${ip.status ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-700'}`}>{ip.status ? 'Active' : 'Inactive'}</span>
                                    </Form>
                                </td>
                                <td className="px-4 py-2">
                                    <Form action={`/sender-ips/${ip.id}`} method="delete">
                                        <button type="submit" title="Delete" aria-label="Delete IP" className="inline-flex items-center gap-1 rounded-full border border-red-300 px-2.5 py-1 text-xs font-medium text-red-600 hover:bg-red-50">✕ Delete</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {ips.data.length === 0 && (
                            <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">No IP whitelisted yet.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={ips.prev_page_url} next={ips.next_page_url} />
        </Layout>
    );
}
