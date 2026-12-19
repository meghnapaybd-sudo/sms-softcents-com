import { Form, router } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { GatewayType, SenderId, SmsGateway } from '../types';

interface Props {
    gateways: SmsGateway[];
    types: GatewayType[];
    senders: SenderId[];
    drivers: string[];
    gateway_name: string;
}

function GatewayFields({ gateway, types, drivers }: { gateway?: SmsGateway; types: GatewayType[]; drivers: string[] }) {
    return (
        <>
            <label className="block text-sm">Gateway Name *<input name="name" required defaultValue={gateway?.name ?? ''} placeholder="Gateway Name" className={inputClass} /></label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <select name="driver" required defaultValue={gateway?.driver ?? ''} className={inputClass}>
                    <option value="">Select Driver</option>
                    {drivers.map((d) => (
                        <option key={d} value={d}>{d}</option>
                    ))}
                </select>
                <select name="type_id" defaultValue={gateway?.type_id ?? ''} className={inputClass}>
                    <option value="">Gateway Type (Optional)</option>
                    {types.map((t) => (
                        <option key={t.id} value={t.id}>{t.name}</option>
                    ))}
                </select>
            </div>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                <input name="priority" type="number" defaultValue={gateway?.priority ?? 0} placeholder="Priority" className={inputClass} />
                <input name="masking_rate_paisa" type="number" min="0" defaultValue={gateway?.masking_rate_paisa ?? 0} placeholder="Masking rate (paisa)" className={inputClass} />
                <input name="non_masking_rate_paisa" type="number" min="0" defaultValue={gateway?.non_masking_rate_paisa ?? 0} placeholder="Non-masking rate (paisa)" className={inputClass} />
            </div>
            <label className="block text-sm">Namespace (Optional)<input name="namespace" defaultValue={gateway?.namespace ?? ''} placeholder="Namespace (Optional)" className={inputClass} /></label>
            <textarea
                name="params"
                rows={3}
                defaultValue={gateway?.params_sanitized ?? ''}
                placeholder={'Params JSON — credentials only as env:VAR_NAME references, e.g. {"api_key":"env:WHITEINFOBD_API_KEY"}'}
                className={inputClass}
            />
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" name="status" value="true" defaultChecked={gateway?.status ?? true} /> Active
            </label>
        </>
    );
}

export default function AdminSmsGateways({ gateways, types, senders, drivers, gateway_name }: Props) {
    const [selected, setSelected] = useState<number[]>([]);
    const [assignSenders, setAssignSenders] = useState<number[]>([]);
    const [assignGateway, setAssignGateway] = useState(0);
    const [balance, setBalance] = useState<Record<number, string>>({});
    const [search, setSearch] = useState('');
    const visibleGateways = gateways.filter(
        (g) => !search || `${g.name} ${g.driver}`.toLowerCase().includes(search.toLowerCase()),
    );
    const checkAllBalances = async () => {
        try {
            const res = await fetch('/admin/sms-gateways/balances/all', { headers: { Accept: 'application/json' } });
            const data = await res.json();
            const rows = (data.data ?? data.balances ?? data.results ?? []) as Record<string, unknown>[];
            setBalance((prev) => {
                const next = { ...prev };
                for (const row of rows) {
                    const id = Number(row.id ?? row.gateway_id);
                    if (id) next[id] = String(row.formatted ?? row.message ?? row.balance ?? '');
                }
                return next;
            });
        } catch {
            /* per-gateway Balance check remains available */
        }
    };
    const toggle = (id: number) =>
        setSelected((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));

    const checkBalance = async (id: number) => {
        setBalance((prev) => ({ ...prev, [id]: 'Checking…' }));
        try {
            const res = await fetch(`/admin/sms-gateways/${id}/balance`, { headers: { Accept: 'application/json' } });
            const data = await res.json();
            setBalance((prev) => ({
                ...prev,
                [id]: data.success ? `${data.formatted ?? ''} ${data.message ?? ''}`.trim() : `Failed: ${data.message ?? res.status}`,
            }));
        } catch {
            setBalance((prev) => ({ ...prev, [id]: 'Failed: network error' }));
        }
    };

    return (
        <Layout title="SMS Gateways">
            <p className="mb-4 text-sm text-slate-600">
                Current env selection: <strong>{gateway_name}</strong>. If a Sender ID has an assigned gateway, that driver is used; mock/live-flag rules remain fail-closed. Never write credentials here — only <code>env:VAR_NAME</code> references.
            </p>

            <div className="mb-3 flex flex-wrap items-center gap-2">
                <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search..." className={`${inputClass} min-w-56 flex-1 basis-full sm:w-auto sm:basis-auto`} />
                <button type="button" onClick={checkAllBalances} className={buttonClass}>Check Live Balances</button>
            </div>
            <div className="mb-3 flex items-center gap-3">
                <h2 className="font-semibold">SMS Gateways &amp; Live Balance</h2>
                <button
                    type="button"
                    disabled={selected.length === 0}
                    onClick={() => router.post('/admin/sms-gateways/delete-all', { ids: selected })}
                    className="text-sm text-red-600 underline disabled:opacity-40"
                >
                    Delete Selected ({selected.length})
                </button>
            </div>
            <div className="overflow-x-auto rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-[#f3f7ff]">
                        <tr>
                            <th className="px-4 py-2"></th>
                            <th className="px-4 py-2">SL.</th>
                            <th className="px-4 py-2">Name</th>
                            <th className="px-4 py-2">Gateway Type</th>
                            <th className="px-4 py-2">Priority</th>
                            <th className="px-4 py-2">Purchase Rate (NM / M)</th>
                            <th className="px-4 py-2">Live Balance</th>
                            <th className="px-4 py-2">Status</th>
                            <th className="px-4 py-2">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {visibleGateways.map((g, i) => (
                            <tr key={g.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" checked={selected.includes(g.id)} onChange={() => toggle(g.id)} />
                                </td>
                                <td className="px-4 py-2">{i + 1}</td>
                                <td className="px-4 py-2">
                                    <strong>{g.name}</strong>
                                    <span className="block text-slate-500">{g.driver}</span>
                                    <details className="mt-1">
                                        <summary className="cursor-pointer text-[#4876FF] underline">Edit</summary>
                                        <Form action={`/admin/sms-gateways/${g.id}`} method="put" className="mt-2 w-full max-w-80 space-y-2">
                                            {({ errors, processing }) => (
                                                <>
                                                    <GatewayFields gateway={g} types={types} drivers={drivers} />
                                                    {Object.values(errors).map((e) => (
                                                        <span key={e} className="block text-sm text-red-600">{e}</span>
                                                    ))}
                                                    <button type="submit" disabled={processing} className={buttonClass}>Update</button>
                                                </>
                                            )}
                                        </Form>
                                    </details>
                                </td>
                                <td className="px-4 py-2">{types.find((t) => t.id === g.type_id)?.name ?? g.driver}</td>
                                <td className="px-4 py-2">{g.priority}</td>
                                <td className="px-4 py-2">
                                    ৳{(g.non_masking_rate_paisa / 100).toFixed(4)} / ৳{(g.masking_rate_paisa / 100).toFixed(4)}
                                    <span className="block text-xs text-slate-400">{g.sender_count ?? 0} sender</span>
                                </td>
                                <td className="px-4 py-2">
                                    {g.last_balance_status ?? '—'}
                                    {g.last_balance_paisa != null && <span className="block text-slate-500">৳{(g.last_balance_paisa / 100).toFixed(2)}</span>}
                                    {balance[g.id] && <span className="block text-slate-600">{balance[g.id]}</span>}
                                </td>
                                <td className="px-4 py-2 whitespace-nowrap"><span className={`rounded-full px-2 py-0.5 text-xs font-medium ${g.status ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'}`}>{g.status ? 'Active' : 'Inactive'}</span></td>
                                <td className="px-4 py-2">
                                    <div className="flex flex-col items-start gap-1">
                                        <button type="button" onClick={() => checkBalance(g.id)} className="text-[#4876FF] underline">Balance check</button>
                                        <button type="button" onClick={() => router.post(`/admin/sms-gateways/${g.id}/toggle-status`)} className="text-slate-600 underline">
                                            {g.status ? 'Make Inactive' : 'Make Active'}
                                        </button>
                                        <button type="button" onClick={() => router.delete(`/admin/sms-gateways/${g.id}`)} className="text-red-600 underline">Delete</button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                        {visibleGateways.length === 0 && (
                            <tr><td colSpan={9} className="px-4 py-6 text-center text-slate-500">No gateways found — env selection is in use.</td></tr>
                        )}
                    </tbody>
                </table>
            </div>

            <div className="mt-6 mb-8 grid gap-6 lg:grid-cols-2">
                <div className={cardClass}>
                    <h2 className="mb-3 font-semibold">Add New Gateway</h2>
                    <Form action="/admin/sms-gateways" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <GatewayFields types={types} drivers={drivers} />
                                {Object.values(errors).map((e) => (
                                    <span key={e} className="block text-sm text-red-600">{e}</span>
                                ))}
                                <button type="submit" disabled={processing} className="inline-flex min-h-11 items-center justify-center rounded bg-green-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:min-h-0 sm:py-2">+ Create Gateway</button>
                            </>
                        )}
                    </Form>
                </div>

                <div className={cardClass}>
                    <h2 className="mb-3 font-semibold">Assign Gateway to Sender ID</h2>
                    <div className="space-y-3">
                        <select
                            multiple
                            size={8}
                            className={inputClass}
                            value={assignSenders.map(String)}
                            onChange={(e) => setAssignSenders(Array.from(e.target.selectedOptions, (o) => Number(o.value)))}
                        >
                            {senders.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {s.name} — {s.user?.email ?? s.user_id} ({s.status})
                                    {s.gateway_id ? ` [gateway #${s.gateway_id}]` : ''}
                                </option>
                            ))}
                        </select>
                        <select
                            className={inputClass}
                            value={assignGateway}
                            onChange={(e) => setAssignGateway(Number(e.target.value))}
                        >
                            <option value={0}>Unassigned (default gateway)</option>
                            {gateways.map((g) => (
                                <option key={g.id} value={g.id}>{g.name} ({g.driver})</option>
                            ))}
                        </select>
                        <button
                            type="button"
                            disabled={assignSenders.length === 0}
                            onClick={() => router.post('/admin/sender-ids/assign-gateway', { ids: assignSenders, gateway_id: assignGateway })}
                            className={buttonClass}
                        >
                            Assign ({assignSenders.length})
                        </button>
                    </div>
                </div>
            </div>

        </Layout>
    );
}
