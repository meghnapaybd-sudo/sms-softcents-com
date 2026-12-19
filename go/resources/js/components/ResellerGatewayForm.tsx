import { Form, Link } from '@inertiajs/react';
import { buttonClass, imageUrl, inputClass } from './Layout';
import { Icon, greenButtonClass, outlineBtn } from './ResellerChild';
import type { Gateway } from '../types';

export type GatewayRow = Gateway & {
    instructions?: string | null;
    image?: string | null;
    charge_percent_x100?: number;
    phone_required?: boolean;
    accept_img?: boolean;
};

/** Add/edit payment gateway form (PHP sp/ssp gateways create/edit).
 * Credential values are never entered here: config_ref only names the
 * env/vault entry that holds them server-side. */
export function GatewayForm({ action, method, drivers, gateway, submitLabel }: {
    action: string;
    method: 'post' | 'put';
    drivers: string[];
    gateway?: GatewayRow;
    submitLabel: string;
}) {
    const logo = imageUrl(gateway?.image);
    return (
        <Form action={action} method={method} className="space-y-3">
            {({ errors, processing }) => (
                <>
                    <label className="block text-sm">Gateway Name *
                        <input name="name" required defaultValue={gateway?.name ?? ''}
                            placeholder="e.g. bKash Personal, Nagad Merchant, City Bank" className={inputClass} />
                    </label>
                    {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block text-sm">Gateway Type / Driver *
                            <select name="driver" className={inputClass} defaultValue={gateway?.driver ?? 'manual'}>
                                {drivers.map((d) => (
                                    <option key={d} value={d}>
                                        {d === 'manual' ? 'Manual (Mobile Banking / Bank)' : `${d} (Automated API)`}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="block text-sm">Mode
                            <select name="mode" className={inputClass} defaultValue={gateway?.mode ?? 'sandbox'}>
                                <option value="sandbox">Sandbox</option>
                                <option value="live">Live</option>
                            </select>
                        </label>
                    </div>
                    {errors.driver && <span className="text-sm text-red-600">{errors.driver}</span>}
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block text-sm">Transaction Charge / Fee (%)
                            <input name="charge_percent" type="number" min="0" max="100" step="0.01"
                                defaultValue={gateway ? ((gateway.charge_percent_x100 ?? 0) / 100).toFixed(2) : '0'}
                                placeholder="e.g. 1.5 or 0" className={inputClass} />
                            <span className="text-xs text-slate-500">Percentage fee added to customer recharge amount.</span>
                        </label>
                        <label className="block text-sm">Fee / Charge (paisa, flat)
                            <input name="charge_paisa" type="number" min="0"
                                defaultValue={gateway?.charge_paisa ?? 0} placeholder="e.g. 150 or 0" className={inputClass} />
                        </label>
                    </div>
                    {errors.charge_percent && <span className="text-sm text-red-600">{errors.charge_percent}</span>}
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block text-sm">Currency
                            <input name="currency" defaultValue={gateway?.currency ?? 'BDT'} className={inputClass} />
                        </label>
                        <label className="block text-sm">Status *
                            <select name="status" className={inputClass}
                                defaultValue={gateway && !gateway.status ? 'false' : 'true'}>
                                <option value="true">Active</option>
                                <option value="false">Inactive</option>
                            </select>
                        </label>
                    </div>
                    <label className="block text-sm">Gateway Logo / Icon
                        <span className="mt-1 flex items-center gap-3">
                            {logo
                                ? <img src={logo} alt="Gateway logo" className="h-10 max-w-24 object-contain" />
                                : <span className="inline-flex h-10 w-10 items-center justify-center rounded bg-slate-100 text-slate-500"><Icon name="wallet" /></span>}
                            <input name="logo_file" type="file" accept="image/jpeg,image/png,image/gif,image/bmp,image/webp" className={inputClass} />
                        </span>
                        <span className="text-xs text-slate-500">Maximum 2MB. Leave blank to keep the current logo.</span>
                    </label>
                    {errors.logo_file && <span className="text-sm text-red-600">{errors.logo_file}</span>}
                    <fieldset className="rounded-lg border border-slate-200 p-3">
                        <legend className="px-1 text-sm font-semibold">Customer Requirements</legend>
                        <div className="flex flex-wrap gap-6 text-sm">
                            <label className="flex items-center gap-2">
                                <input type="checkbox" name="phone_required" value="true" defaultChecked={gateway?.phone_required ?? false} />
                                Sender Phone Required
                            </label>
                            <label className="flex items-center gap-2">
                                <input type="checkbox" name="accept_img" value="true" defaultChecked={gateway?.accept_img ?? true} />
                                Screenshot Upload Allowed
                            </label>
                            <label className="flex items-center gap-2">
                                <input type="checkbox" name="is_manual" value="true" defaultChecked={gateway?.is_manual ?? false} />
                                Manual gateway
                            </label>
                        </div>
                    </fieldset>
                    <label className="block text-sm">Config Reference (env/vault name, not the secret)
                        <input name="config_ref" placeholder="e.g. BKASH_SP_CREDENTIALS" className={inputClass} />
                        <span className="text-xs text-slate-500">API keys/secrets do not belong here — they stay in the server-side env/vault.</span>
                    </label>
                    <label className="block text-sm">Payment Instructions &amp; Account Details *
                        <textarea name="instructions" rows={3} required defaultValue={gateway?.instructions ?? ''}
                            placeholder="Payment instructions shown to customers (account number, steps, etc.)" className={inputClass} />
                        <span className="text-xs text-slate-500">These instructions will be displayed directly to your customers on their recharge screen.</span>
                    </label>
                    <div className="flex flex-wrap items-center gap-3">
                        <button type="submit" disabled={processing} className={method === 'post' ? greenButtonClass : buttonClass}>{submitLabel}</button>
                        <Link href="/reseller/gateways" className={`${outlineBtn} border-slate-300 text-slate-700`}>
                            Cancel
                        </Link>
                        <Link href="/reseller/gateways" className="inline-flex min-h-11 items-center text-sm text-[#4876FF] underline sm:min-h-0">
                            ← Back to List
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}
