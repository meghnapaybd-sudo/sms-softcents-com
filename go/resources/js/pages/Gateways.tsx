import { Form } from '@inertiajs/react';
import Layout, { cardClass, inputClass } from '../components/Layout';
import { Badge, PageHead, greenButtonClass, outlineBtn } from '../components/ResellerChild';
import type { Gateway } from '../types';

function GatewayFields({ gateway }: { gateway?: Gateway }) {
    return (
        <>
            <label className="block text-sm font-medium">Gateway Name
                <input name="name" required defaultValue={gateway?.name ?? ''} placeholder="Name (e.g. bKash)" className={`${inputClass} mt-1`} />
            </label>
            <label className="block text-sm font-medium">Driver
                <select name="driver" className={`${inputClass} mt-1`} defaultValue={gateway?.driver ?? 'bkash'}>
                    <option value="bkash">bKash</option>
                    <option value="piprapay">PipraPay</option>
                    <option value="sslcommerz">SSLCommerz</option>
                    <option value="manual">Manual</option>
                    <option value="mock">Mock (test)</option>
                </select>
            </label>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                <label className="block text-sm font-medium">Gateway Mode
                    <select name="mode" className={`${inputClass} mt-1`} defaultValue={gateway?.mode ?? 'sandbox'}>
                        <option value="sandbox">Sandbox</option>
                        <option value="live">Live</option>
                    </select>
                </label>
                <label className="block text-sm font-medium">Gateway Charge (paisa)
                    <input name="charge_paisa" type="number" min="0" defaultValue={gateway?.charge_paisa ?? ''} placeholder="Charge (paisa)" className={`${inputClass} mt-1`} />
                </label>
                <label className="block text-sm font-medium">Gateway Currency
                    <input name="currency" defaultValue={gateway?.currency ?? 'BDT'} placeholder="BDT" className={`${inputClass} mt-1`} />
                </label>
            </div>
            <label className="block text-sm font-medium">Credential env var name
                <input name="config_ref" placeholder="Credential env var name (not the secret)" className={`${inputClass} mt-1`} />
            </label>
            <div className="flex flex-wrap gap-5">
                <label className="flex items-center gap-2 text-sm">
                    <input type="checkbox" name="status" value="true" defaultChecked={gateway ? gateway.status : true} /> Status (Active)
                </label>
                <label className="flex items-center gap-2 text-sm">
                    <input type="checkbox" name="is_manual" value="true" defaultChecked={gateway?.is_manual ?? false} /> Is Manual
                </label>
            </div>
        </>
    );
}

export default function Gateways({ gateways, online_enabled, is_admin }: {
    gateways: Gateway[]; mock_enabled: boolean; online_enabled?: boolean; is_admin: boolean;
}) {
    return (
        <Layout title="Payment Gateways">
            {!online_enabled && (
                <p className="mb-4 rounded border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900">
                    Online payment is not live yet — only the structure is ready. Credentials and approval are required to go live.
                </p>
            )}
            <div className={`${cardClass} mb-8`}>
                <PageHead icon="card" title="Gateways" />
                <div className="overflow-x-auto rounded-lg border border-slate-200">
                <table className="w-full min-w-[860px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100"><tr><th className="px-4 py-2 whitespace-nowrap">Gateway Name</th><th className="px-4 py-2 whitespace-nowrap">Driver</th><th className="px-4 py-2 whitespace-nowrap">Gateway Mode</th><th className="px-4 py-2 whitespace-nowrap">Gateway Charge</th><th className="px-4 py-2 whitespace-nowrap">Currency</th><th className="px-4 py-2 whitespace-nowrap">Owner</th><th className="px-4 py-2 whitespace-nowrap">Status</th><th className="px-4 py-2 whitespace-nowrap">Actions</th></tr></thead>
                    <tbody>
                        {gateways.map((g) => (
                            <tr key={g.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2"><strong>{g.name}</strong></td>
                                <td className="px-4 py-2"><Badge tone="blue">{g.driver}</Badge></td>
                                <td className="px-4 py-2"><Badge tone="slate">{g.mode}</Badge></td>
                                <td className="px-4 py-2">৳{(g.charge_paisa / 100).toFixed(2)}</td>
                                <td className="px-4 py-2">{g.currency}</td>
                                <td className="px-4 py-2">{g.user_id ? 'Reseller' : 'System'}</td>
                                <td className="px-4 py-2">{g.status
                                    ? <span className="rounded-full bg-green-100 px-2.5 py-0.5 text-xs font-medium text-green-700">Active</span>
                                    : <span className="rounded-full bg-red-100 px-2.5 py-0.5 text-xs font-medium text-red-700">Deactive</span>}</td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-wrap items-start gap-2">
                                        <details>
                                            <summary className="cursor-pointer rounded border border-slate-300 px-3 py-2 text-sm text-[#4876FF]">Edit</summary>
                                            <Form action={`/gateways/${g.id}`} method="put" className="mt-3 w-[min(520px,80vw)] space-y-3 rounded-lg border border-slate-200 bg-[#f9fbff] p-4">
                                                {({ errors, processing }) => (
                                                    <>
                                                        <h3 className="font-semibold">Edit Gateway — {g.name}</h3>
                                                        <GatewayFields gateway={g} />
                                                        {errors.driver && <span className="text-sm text-red-600">{errors.driver}</span>}
                                                        <button type="submit" disabled={processing} className={greenButtonClass}>Save</button>
                                                    </>
                                                )}
                                            </Form>
                                        </details>
                                        <Form action={`/gateways/${g.id}`} method="delete">
                                            <button type="submit" className={`${outlineBtn} border-red-400 text-red-700`}>Delete</button>
                                        </Form>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {gateways.length === 0 && <tr><td colSpan={8} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">No gateways found.</span></td></tr>}
                    </tbody>
                </table>
                </div>
            </div>
            <div className={`${cardClass} max-w-xl`}>
                <PageHead icon="card" title={is_admin ? 'Add New Gateway (System)' : 'Add New Gateway (Yours)'} />
                <Form action="/gateways" method="post" className="space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <GatewayFields />
                            {errors.driver && <span className="text-sm text-red-600">{errors.driver}</span>}
                            <button type="submit" disabled={processing} className={greenButtonClass}>Create Gateway</button>
                        </>
                    )}
                </Form>
            </div>
        </Layout>
    );
}
