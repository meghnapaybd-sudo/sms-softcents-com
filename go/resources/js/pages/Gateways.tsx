import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { Gateway } from '../types';

export default function Gateways({ gateways, mock_enabled, is_admin }: {
    gateways: Gateway[]; mock_enabled: boolean; is_admin: boolean;
}) {
    return (
        <Layout title="Payment Gateways">
            {!mock_enabled && (
                <p className="mb-4 rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                    Online payment এখনো live নয় — শুধু structure তৈরি। Live করতে credential ও অনুমোদন লাগবে।
                </p>
            )}
            <div className={`${cardClass} mb-8 max-w-xl`}>
                <h2 className="mb-3 font-semibold">নতুন Gateway {is_admin ? '(system)' : '(আপনার)'}</h2>
                <Form action="/gateways" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <input name="name" required placeholder="নাম (যেমন bKash)" className={inputClass} />
                            <select name="driver" className={inputClass} defaultValue="bkash">
                                <option value="bkash">bKash</option>
                                <option value="piprapay">PipraPay</option>
                                <option value="sslcommerz">SSLCommerz</option>
                                <option value="manual">Manual</option>
                                <option value="mock">Mock (test)</option>
                            </select>
                            {errors.driver && <span className="text-sm text-red-600">{errors.driver}</span>}
                            <div className="flex gap-2">
                                <select name="mode" className={inputClass} defaultValue="sandbox">
                                    <option value="sandbox">Sandbox</option>
                                    <option value="live">Live</option>
                                </select>
                                <input name="charge_paisa" type="number" min="0" placeholder="Charge (paisa)" className={inputClass} />
                            </div>
                            <input name="config_ref" placeholder="Credential env var-এর নাম (secret নয়)" className={inputClass} />
                            <label className="flex items-center gap-2 text-sm">
                                <input type="checkbox" name="status" value="true" defaultChecked /> Active
                            </label>
                            <button type="submit" disabled={processing} className={buttonClass}>তৈরি করুন</button>
                        </>
                    )}
                </Form>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b bg-slate-50"><tr><th className="px-4 py-2">Name</th><th>Driver</th><th>Mode</th><th>Charge</th><th>Owner</th><th></th></tr></thead>
                    <tbody>
                        {gateways.map((g) => (
                            <tr key={g.id} className="border-b border-slate-100">
                                <td className="px-4 py-2">{g.name}</td><td>{g.driver}</td><td>{g.mode}</td>
                                <td>৳{(g.charge_paisa / 100).toFixed(2)}</td>
                                <td>{g.user_id ? 'Reseller' : 'System'}</td>
                                <td className="px-4 py-2">
                                    <Form action={`/gateways/${g.id}`} method="delete">
                                        <button type="submit" className="text-red-600 underline">মুছুন</button>
                                    </Form>
                                </td>
                            </tr>
                        ))}
                        {gateways.length === 0 && <tr><td colSpan={6} className="px-4 py-6 text-center text-slate-500">কোনো gateway নেই।</td></tr>}
                    </tbody>
                </table>
            </div>
        </Layout>
    );
}
