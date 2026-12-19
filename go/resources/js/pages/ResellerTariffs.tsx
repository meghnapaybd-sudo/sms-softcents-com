import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import Layout, { Pagination, buttonClass, cardClass } from '../components/Layout';
import { Badge, BalanceLine, Icon, PageHead, PageInfo, SearchBar, StatusBadge, outlineBtn, rate, taka } from '../components/ResellerChild';
import type { ResellerPageProps } from '../components/ResellerChild';
import type { Paginator, User } from '../types';


export default function ResellerTariffs(props: ResellerPageProps & {
    children: Paginator<User>; search?: string; role_filter?: string;
    ssp_count?: number; customer_count?: number;
}) {
    const [selected, setSelected] = useState<number[]>([]);
    const [bulkOpen, setBulkOpen] = useState(false);
    const margin = (child?: number, own?: number) => {
        const diff = (child ?? 0) - (own ?? 0);
        return (
            <span className={diff >= 0 ? 'text-emerald-700' : 'text-red-700'}>
                {diff >= 0 ? '↑' : '↓'} margin {rate(diff)}
            </span>
        );
    };
    const toggle = (id: number) =>
        setSelected((s) => (s.includes(id) ? s.filter((x) => x !== id) : [...s, id]));
    const allIds = props.children.data.map((c) => c.id);
    const tabs: Array<[string, string, number]> = [
        ['', 'All Downlines', (props.ssp_count ?? 0) + (props.customer_count ?? 0)],
        ...(props.role !== 'ssp' ? [['ssp', 'Sub-Resellers', props.ssp_count ?? 0] as [string, string, number]] : []),
        ['customer', 'Customers', props.customer_count ?? 0],
    ];
    const cards: Array<[string, string, string]> = [
        ['tags', 'My Buying Rate (Non-Masking)', rate(props.non_masking_rate_paisa)],
        ['tags', 'My Buying Rate (Masking)', rate(props.masking_rate_paisa)],
        ['wallet', 'My Wallet Balance', taka(props.balance_paisa)],
        ...(props.role !== 'ssp'
            ? [['sitemap', 'Sub-Resellers', String(props.ssp_count ?? 0)] as [string, string, string]]
            : []),
        ['users', props.role === 'ssp' ? 'Total Customers' : 'Direct Customers', String(props.customer_count ?? 0)],
    ];
    return (
        <Layout title="Tariff Management">
            <PageHead icon="tags" title={props.role === 'ssp' ? 'Customer Tariff Management' : 'Tariff Management'} />
            <BalanceLine role={props.role} balance_paisa={props.balance_paisa} />
            <div className={`mb-6 grid grid-cols-2 gap-3 ${props.role === 'ssp' ? 'lg:grid-cols-4' : 'lg:grid-cols-5'}`}>
                {cards.map(([icon, label, value]) => (
                    <div key={label} className={`${cardClass} min-w-0`}>
                        <p className="flex items-center gap-1 text-xs tracking-wide text-slate-500 uppercase">
                            <Icon name={icon} className="h-3.5 w-3.5" /> {label}
                        </p>
                        <p className="mt-1 text-xl font-bold">{value}</p>
                    </div>
                ))}
            </div>
            <div className={cardClass}>
            <div className="mb-3 flex flex-wrap gap-2">
                {tabs.map(([value, label, count]) => (
                    <Link key={value || 'all'}
                        href={value ? `/reseller/tariffs?role=${value}` : '/reseller/tariffs'}
                        className={`rounded-full border px-3 py-1.5 text-sm font-semibold ${(props.role_filter ?? '') === value
                            ? 'border-[#4876FF] bg-[#4876FF] text-white'
                            : 'border-slate-300 bg-white text-slate-700'}`}>
                        {label} <Badge tone={(props.role_filter ?? '') === value ? 'blue' : 'slate'}>{count}</Badge>
                    </Link>
                ))}
            </div>
            <SearchBar action="/reseller/tariffs" search={props.search} clearHref="/reseller/tariffs"
                placeholder="Search downlines by name, username, email, phone...">
                <input type="hidden" name="role" value={props.role_filter ?? ''} />
            </SearchBar>
            <div className="mb-3 flex flex-wrap items-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm">
                <strong>Multiple Tariff</strong>
                <Badge tone="blue">{selected.length} selected</Badge>
                <button type="button" className={`${outlineBtn} border-slate-300`}
                    onClick={() => setSelected(allIds)}>Select All</button>
                <button type="button" className={`${outlineBtn} border-slate-300`}
                    onClick={() => setSelected([])}>Clear</button>
                <button type="button" disabled={selected.length === 0}
                    className={`${outlineBtn} border-[#4876FF] text-[#4876FF] disabled:opacity-40`}
                    onClick={() => setBulkOpen(!bulkOpen)}>
                    Set Tariff for Selected
                </button>
            </div>
            {bulkOpen && selected.length > 0 && (
                <div className={`${cardClass} mb-4 max-w-xl`}>
                    <h3 className="mb-2 font-semibold">Set Tariff for {selected.length} selected</h3>
                    <p className="mb-3 text-sm text-amber-700">
                        Warning: a rate below your buying rate means a loss on every SMS
                        (NM {rate(props.non_masking_rate_paisa)} · M {rate(props.masking_rate_paisa)})।
                    </p>
                    <Form action="/reseller/tariffs/bulk" method="post" className="flex flex-wrap items-end gap-2"
                        onBefore={() => confirm(`Update tariff for ${selected.length} selected accounts?`)}>
                        {({ errors, processing }) => (
                            <>
                                {selected.map((id) => (
                                    <input key={id} type="hidden" name="child_ids[]" value={id} />
                                ))}
                                <label className="text-sm">Non-Masking Rate (paisa)
                                    <input name="non_masking_rate_paisa" type="number" min="0" required
                                        defaultValue={props.non_masking_rate_paisa} className="mt-1 block w-36 rounded border border-slate-300 px-2 py-1.5" />
                                </label>
                                <label className="text-sm">Masking Rate (paisa)
                                    <input name="masking_rate_paisa" type="number" min="0" required
                                        defaultValue={props.masking_rate_paisa} className="mt-1 block w-36 rounded border border-slate-300 px-2 py-1.5" />
                                </label>
                                <button type="submit" disabled={processing} className={buttonClass}>Save Tariff</button>
                                <button type="button" className={`${outlineBtn} border-slate-300`}
                                    onClick={() => setBulkOpen(false)}>Cancel</button>
                                {errors.child_ids && <span className="w-full text-sm text-red-600">{errors.child_ids}</span>}
                            </>
                        )}
                    </Form>
                </div>
            )}
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white shadow-sm">
                <table className="w-full min-w-[980px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr>
                            <th className="px-4 py-2 whitespace-nowrap">
                                <input type="checkbox" aria-label="Select all"
                                    checked={allIds.length > 0 && selected.length === allIds.length}
                                    onChange={(e) => setSelected(e.target.checked ? allIds : [])} />
                            </th>
                            <th className="px-4 py-2 whitespace-nowrap">SL</th>
                            <th className="px-4 py-2 whitespace-nowrap">Account / Name</th>
                            <th className="px-4 py-2 whitespace-nowrap">Role / Type</th>
                            <th className="px-4 py-2 whitespace-nowrap">Non-Masking Rate &amp; Margin</th>
                            <th className="px-4 py-2 whitespace-nowrap">Masking Rate &amp; Margin</th>
                            <th className="px-4 py-2 whitespace-nowrap">Balance</th>
                            <th className="px-4 py-2 whitespace-nowrap">Status</th>
                            <th className="px-4 py-2 whitespace-nowrap">Action</th>
                        </tr>
                    </thead>
                    <tbody>
                        {props.children.data.map((c, i) => (
                            <tr key={c.id} className="border-b border-slate-100 align-top">
                                <td className="px-4 py-2">
                                    <input type="checkbox" aria-label={`Select ${c.name}`}
                                        checked={selected.includes(c.id)}
                                        onChange={() => toggle(c.id)} />
                                </td>
                                <td className="px-4 py-2">{(props.children.current_page - 1) * props.children.per_page + i + 1}</td>
                                <td className="px-4 py-2"><strong>{c.name}</strong>
                                    {c.username && <><br /><span className="text-slate-500">@{c.username}</span></>}
                                    <br /><span className="text-slate-500">{c.email}</span></td>
                                <td className="px-4 py-2">
                                    <Badge tone={c.role === 'ssp' ? 'amber' : 'blue'}>
                                        {c.role === 'ssp' ? 'Sub Reseller' : 'Customer'}
                                    </Badge>
                                </td>
                                <td className="px-4 py-2">{rate(c.non_masking_rate_paisa)}<br />
                                    <span className="text-xs">{margin(c.non_masking_rate_paisa, props.non_masking_rate_paisa)}</span></td>
                                <td className="px-4 py-2">{rate(c.masking_rate_paisa)}<br />
                                    <span className="text-xs">{margin(c.masking_rate_paisa, props.masking_rate_paisa)}</span></td>
                                <td className="px-4 py-2">{taka(c.balance_paisa)}</td>
                                <td className="px-4 py-2"><StatusBadge status={c.status} /></td>
                                <td className="px-4 py-2">
                                    <Form action={`/reseller/children/${c.id}/rate`} method="put" className="flex flex-wrap items-center gap-1">
                                        <label className="flex items-center gap-1 text-xs font-semibold text-slate-500">NM
                                            <input name="non_masking_rate_paisa" type="number" min="0" required
                                                defaultValue={c.non_masking_rate_paisa ?? 0} aria-label="Non-masking rate paisa" title="Non-masking rate (paisa)" className="w-20 rounded border border-slate-300 px-2 py-1.5 text-sm font-normal text-slate-900" />
                                        </label>
                                        <label className="flex items-center gap-1 text-xs font-semibold text-slate-500">M
                                            <input name="masking_rate_paisa" type="number" min="0" required
                                                defaultValue={c.masking_rate_paisa ?? 0} aria-label="Masking rate paisa" title="Masking rate (paisa)" className="w-20 rounded border border-slate-300 px-2 py-1.5 text-sm font-normal text-slate-900" />
                                        </label>
                                        <button type="submit" className={`${outlineBtn} border-[#4876FF] text-[#4876FF]`}>
                                            <Icon name="tags" className="h-3.5 w-3.5" /> Set Tariff
                                        </button>
                                    </Form>
                                    <span className="text-xs text-slate-500">Enter NM / M rate in paisa</span>
                                </td>
                            </tr>
                        ))}
                        {props.children.data.length === 0 && (
                            <tr><td colSpan={9} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">No downline accounts found.</span></td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <PageInfo page={props.children} />
            <Pagination prev={props.children.prev_page_url} next={props.children.next_page_url} />
            </div>
        </Layout>
    );
}
