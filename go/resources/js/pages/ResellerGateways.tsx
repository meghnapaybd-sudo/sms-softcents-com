import { Form, Link } from '@inertiajs/react';
import { Fragment, useState } from 'react';
import Layout, { cardClass, imageUrl } from '../components/Layout';
import { Badge, BalanceLine, Icon, PageHead, greenButtonClass, outlineBtn, taka } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import { GatewayForm } from '../components/ResellerGatewayForm';
import type { GatewayRow } from '../components/ResellerGatewayForm';

function GatewayTable({ gateways, editable, drivers }: {
    gateways: GatewayRow[];
    editable: boolean;
    drivers: string[];
}) {
    const [editing, setEditing] = useState<number | null>(null);
    return (
        <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white shadow-sm">
            <table className="w-full min-w-[780px] text-left text-sm">
                <thead className="border-b border-slate-200 bg-slate-100">
                    <tr>
                        <th className="px-4 py-2 whitespace-nowrap">#</th>
                        <th className="px-4 py-2 whitespace-nowrap">Logo</th>
                        <th className="px-4 py-2 whitespace-nowrap">Gateway Name</th>
                        <th className="px-4 py-2 whitespace-nowrap">Type</th>
                        <th className="px-4 py-2 whitespace-nowrap">Fee / Charge %</th>
                        <th className="px-4 py-2 whitespace-nowrap">Status</th>
                        {editable && <th className="px-4 py-2 whitespace-nowrap">Actions</th>}
                    </tr>
                </thead>
                <tbody>
                    {gateways.map((g, i) => {
                        const logo = imageUrl(g.image);
                        return (
                            <Fragment key={g.id}>
                                <tr className="border-b border-slate-100 align-top">
                                    <td className="px-4 py-2">{i + 1}</td>
                                    <td className="px-4 py-2">
                                        {logo
                                            ? <img src={logo} alt={`${g.name} logo`} className="h-9 max-w-20 object-contain" />
                                            : <span className="inline-flex h-9 w-9 items-center justify-center rounded bg-slate-100 text-slate-500"><Icon name="wallet" /></span>}
                                    </td>
                                    <td className="px-4 py-2"><strong>{g.name}</strong>
                                        {g.instructions && <><br /><span className="text-xs text-slate-500">{g.instructions}</span></>}
                                        {(g.phone_required || g.accept_img) && (
                                            <><br />
                                                {g.phone_required && <Badge tone="amber">Phone required</Badge>}{' '}
                                                {g.accept_img && <Badge tone="slate">Screenshot allowed</Badge>}
                                            </>
                                        )}
                                    </td>
                                    <td className="px-4 py-2">
                                        <Badge tone={g.is_manual ? 'slate' : 'blue'}>
                                            {g.is_manual ? 'Manual / Mobile Banking' : `${g.driver} · Automated API`}
                                        </Badge>
                                        <br /><span className="text-xs text-slate-500">{g.mode}</span>
                                    </td>
                                    <td className="px-4 py-2">
                                        {((g.charge_percent_x100 ?? 0) / 100).toFixed(2)}%
                                        {g.charge_paisa > 0 && <><br /><span className="text-xs text-slate-500">+ {taka(g.charge_paisa)} flat</span></>}
                                    </td>
                                    <td className="px-4 py-2">
                                        <Badge tone={g.status ? 'green' : 'red'}>{g.status ? 'active' : 'inactive'}</Badge>
                                    </td>
                                    {editable && (
                                        <td className="px-4 py-2">
                                            <div className="flex flex-wrap gap-2">
                                                <button type="button" className={`${outlineBtn} border-[#4876FF] text-[#4876FF]`}
                                                    onClick={() => setEditing(editing === g.id ? null : g.id)}>
                                                    <Icon name="edit" className="h-3.5 w-3.5" />
                                                    {editing === g.id ? 'Close' : 'Edit'}
                                                </button>
                                                <Form action={`/reseller/gateways/${g.id}`} method="delete"
                                                    onBefore={() => confirm(`Delete the ${g.name} gateway? Customers will no longer see it.`)}>
                                                    <button type="submit" className={`${outlineBtn} border-red-400 text-red-700`}>Delete</button>
                                                </Form>
                                            </div>
                                        </td>
                                    )}
                                </tr>
                                {editable && editing === g.id && (
                                    <tr className="border-b border-slate-100 bg-slate-50">
                                        <td colSpan={7} className="px-4 py-4">
                                            <div className="max-w-xl">
                                                <h3 className="mb-3 font-semibold">Edit Gateway — {g.name}</h3>
                                                <GatewayForm action={`/reseller/gateways/${g.id}`} method="put"
                                                    drivers={drivers} gateway={g} submitLabel="Update Gateway" />
                                            </div>
                                        </td>
                                    </tr>
                                )}
                            </Fragment>
                        );
                    })}
                    {gateways.length === 0 && (
                        <tr>
                            <td colSpan={editable ? 7 : 6} className="px-4 py-8 text-slate-500"><div className="sticky left-4 w-[calc(100vw-6rem)] max-w-xl text-center sm:mx-auto">
                                <p className="mb-1 font-semibold">No gateways yet.</p>
                                <p className="mb-3 text-sm">Add your bKash, Nagad, Rocket or Bank account so your customers can recharge balance online!</p>
                                {editable && (
                                    <Link href="/reseller/gateways/create" className={greenButtonClass}>
                                        + Add Your First Gateway
                                    </Link>
                                )}
                                </div>
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </div>
    );
}

export default function ResellerGateways(props: ResellerPageProps & {
    gateways: GatewayRow[];
    system_gateways: GatewayRow[];
    drivers: string[];
}) {
    return (
        <Layout title="Manage Gateways">
            <div className={cardClass}>
            <PageHead icon="card" title="Payment Gateways">
                <Link href="/reseller/gateways/create" className={greenButtonClass}>+ Add Payment Gateway</Link>
            </PageHead>
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <p className="mb-4 max-w-3xl text-sm text-slate-600">
                Configure your personal/merchant bKash, Nagad, Rocket, Bank accounts or automated gateways.
                When your customers recharge, they will pay directly to your gateways.
            </p>
            <h2 className="mb-3 font-semibold">My Gateways</h2>
            <GatewayTable gateways={props.gateways} editable drivers={props.drivers} />
            </div>
            {props.system_gateways.length > 0 && (
                <div className={`${cardClass} mt-8`}>
                    <h2 className="mb-1 font-semibold">System Gateways</h2>
                    <p className="mb-3 text-sm text-slate-600">Admin gateways — view only, they cannot be edited here.</p>
                    <GatewayTable gateways={props.system_gateways} editable={false} drivers={props.drivers} />
                </div>
            )}
        </Layout>
    );
}
