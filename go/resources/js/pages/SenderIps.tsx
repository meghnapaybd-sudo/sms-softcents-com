import { Form } from '@inertiajs/react';
import Layout, { Pagination, buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Paginator, SenderIp } from '../types';

export default function SenderIps({ ips }: { ips: Paginator<SenderIp> }) {
    return (
        <Layout title="IP Whitelist">
            <div className={`${cardClass} mb-8 max-w-md`}>
                <h2 className="mb-3 font-semibold">নতুন IP যোগ করুন</h2>
                <Form action="/sender-ips" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="ip_address" required placeholder="যেমন: 103.10.20.30" className={inputClass} />
                            {errors.ip_address && <span className="text-sm text-red-600">{errors.ip_address}</span>}
                            <input name="note" placeholder="নোট (ঐচ্ছিক)" className={inputClass} />
                            <button type="submit" disabled={processing} className={buttonClass}>Whitelist-এ যোগ করুন</button>
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-50">
                        <tr>
                            <th className="px-4 py-2">IP Address</th>
                            <th className="px-4 py-2">নোট</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2"></th>
                        </tr>
                    </thead>
                    <tbody>
                        {ips.data.map((ip) => (
                            <tr key={ip.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{ip.ip_address}</td>
                                <td className="px-4 py-2">{ip.note}</td>
                                <td className="px-4 py-2">{ip.status ? 'Active' : 'Inactive'}</td>
                                <td className="px-4 py-2">
                                    <div className="flex gap-3">
                                        <Form action={`/sender-ips/${ip.id}/toggle-status`} method="post">
                                            <button type="submit" className="text-emerald-700 underline">{ip.status ? 'বন্ধ করুন' : 'চালু করুন'}</button>
                                        </Form>
                                        <Form action={`/sender-ips/${ip.id}`} method="delete">
                                            <button type="submit" className="text-red-600 underline">মুছুন</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {ips.data.length === 0 && (
                            <tr><td colSpan={4} className="px-4 py-6 text-center text-slate-500">কোনো IP whitelist করা নেই।</td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <Pagination prev={ips.prev_page_url} next={ips.next_page_url} />
        </Layout>
    );
}
