import { Form, Link } from '@inertiajs/react';
import { Pagination, buttonClass, cardClass, inputClass } from './Layout';
import type { Paginator, User } from '../types';

/* Shared pieces for the separate SP/SSP pages (Create/Manage Sub
 * Resellers, Create/Manage Customers, Tariff Management), mirroring
 * the PHP sp/ssp ssps + customers + tariffs screens: FontAwesome-style
 * menu icons (inline SVG), M/NM rate badges, status badges and small
 * outline action buttons. */

export interface ResellerPageProps {
    actor_id?: number;
    role: string;
    balance_paisa: number;
    masking_rate_paisa: number;
    non_masking_rate_paisa: number;
}

export const taka = (paisa: number) => `৳${(paisa / 100).toFixed(2)}`;
export const rate = (paisa?: number) => `৳${((paisa ?? 0) / 100).toFixed(2)}`;

/** Old-panel style icons (PHP sidebar FontAwesome names). */
const iconPaths: Record<string, string> = {
    sitemap: 'M9 3h6v4H9zM4 17h6v4H4zM14 17h6v4h-6zM12 7v4m0 0H7v6m5-6h5v6',
    users: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75',
    tags: 'M12 2H2v10l9.29 9.29a1 1 0 0 0 1.42 0l8.58-8.58a1 1 0 0 0 0-1.42L12 2zM7 7h.01',
    money: 'M2 6a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2zM12 12m-3 0a3 3 0 1 0 6 0 3 3 0 1 0-6 0',
    card: 'M2 8.5h20M2 6a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2z',
    satellite: 'M13 7a4 4 0 0 1 4 4M16.5 3.5a9 9 0 0 1 4 4M5 19l-2 2M8.5 15.5 3 21M12 12l-4.5 4.5L12 21l4.5-4.5zM17 3l4 4-3 3-4-4z',
    chart: 'M3 3v18h18M7 15l4-6 4 3 5-8',
    cog: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19 12a7 7 0 0 0-.1-1.2l2-1.6-2-3.4-2.4 1a7 7 0 0 0-2-1.2L14 3h-4l-.5 2.6a7 7 0 0 0-2 1.2l-2.4-1-2 3.4 2 1.6A7 7 0 0 0 5 12c0 .4 0 .8.1 1.2l-2 1.6 2 3.4 2.4-1a7 7 0 0 0 2 1.2L10 21h4l.5-2.6a7 7 0 0 0 2-1.2l2.4 1 2-3.4-2-1.6c.06-.4.1-.8.1-1.2z',
    plane: 'M22 2 11 13M22 2l-7 20-4-9-9-4z',
    edit: 'M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5z',
    login: 'M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4M10 17l5-5-5-5M15 12H3',
    wallet: 'M21 12V7H5a2 2 0 0 1 0-4h14v4M3 5v14a2 2 0 0 0 2 2h16v-5M18 12a2 2 0 0 0 0 4h4v-4z',
    download: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3',
    print: 'M6 9V2h12v7M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2M6 14h12v8H6z',
    receipt: 'M4 2v20l2-1 2 1 2-1 2 1 2-1 2 1 2-1 2 1V2l-2 1-2-1-2 1-2-1-2 1-2-1-2 1zM8 7h8M8 11h8M8 15h5',
};

export function Icon({ name, className = 'h-4 w-4' }: { name: string; className?: string }) {
    return (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"
            strokeLinecap="round" strokeLinejoin="round" className={className} aria-hidden="true">
            <path d={iconPaths[name] ?? iconPaths.cog} />
        </svg>
    );
}

export function PageHead({ icon, title, children }: {
    icon: string; title: string; children?: React.ReactNode;
}) {
    return (
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
            <h2 className="flex items-center gap-2 text-lg font-bold">
                <span className="inline-flex h-8 w-8 items-center justify-center rounded bg-[#4876FF]/10 text-[#4876FF]">
                    <Icon name={icon} />
                </span>
                {title}
            </h2>
            {children}
        </div>
    );
}

export function Badge({ tone, children }: {
    tone: 'green' | 'amber' | 'red' | 'blue' | 'slate';
    children: React.ReactNode;
}) {
    const tones = {
        green: 'bg-emerald-100 text-emerald-800',
        amber: 'bg-amber-100 text-amber-800',
        red: 'bg-red-100 text-red-800',
        blue: 'bg-blue-100 text-blue-800',
        slate: 'bg-slate-100 text-slate-700',
    };
    return (
        <span className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-semibold whitespace-nowrap ${tones[tone]}`}>
            {children}
        </span>
    );
}

export function StatusBadge({ status }: { status?: string }) {
    const s = status ?? 'active';
    const tone = s === 'active' ? 'green' : s === 'pending' ? 'amber' : 'red';
    return <Badge tone={tone}>{s}</Badge>;
}

/** M / NM rate badge like the old panel. */
export function RateBadge({ kind, paisa }: { kind: 'M' | 'NM'; paisa?: number }) {
    return (
        <span className="inline-flex items-center gap-1">
            <Badge tone={kind === 'M' ? 'blue' : 'slate'}>{kind}</Badge>
            {rate(paisa)}
        </span>
    );
}

export const outlineBtn =
    'inline-flex min-h-9 items-center gap-1 rounded border px-2.5 py-1 text-xs font-semibold whitespace-nowrap sm:min-h-0';

/** Green create/add button (old panel), blue stays primary. */
export const greenButtonClass =
    'inline-flex min-h-11 items-center justify-center gap-1 rounded bg-emerald-600 px-4 py-2.5 text-sm font-medium whitespace-nowrap text-white hover:bg-emerald-700 disabled:opacity-50 sm:min-h-0 sm:py-2';

/** Always-visible pagination summary (Layout Pagination hides on one page). */
export function PageInfo({ page }: { page: Paginator<unknown> }) {
    const from = page.total === 0 ? 0 : (page.current_page - 1) * page.per_page + 1;
    const to = (page.current_page - 1) * page.per_page + page.data.length;
    return (
        <div className="mt-3 flex flex-wrap items-center justify-between gap-2 text-sm text-slate-500">
            <span>Showing {from} to {to} of {page.total} entries</span>
            <span>Page {page.current_page} of {page.last_page}</span>
        </div>
    );
}

export function BalanceLine({ role, balance_paisa }: { role: string; balance_paisa: number }) {
    return (
        <p className="mb-4 flex flex-wrap items-center gap-2 text-sm text-slate-600">
            <Badge tone="blue">{role.toUpperCase()}</Badge>
            <span className="inline-flex items-center gap-1">
                <Icon name="wallet" /> My Balance: <strong>{taka(balance_paisa)}</strong>
            </span>
        </p>
    );
}

/** Create form for one fixed child role (ssp or customer). */
export function ChildCreateForm({ childRole, label, masking, nonMasking, manageHref }: {
    childRole: 'ssp' | 'customer';
    label: string;
    masking: number;
    nonMasking: number;
    manageHref: string;
}) {
    return (
        <div className={`${cardClass} max-w-xl`}>
            <PageHead icon={childRole === 'ssp' ? 'sitemap' : 'users'} title={label} />
            <Form action="/reseller/children" method="post" className="space-y-3">
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="role" value={childRole} />
                        <label className="block text-sm">Full Name *
                            <input name="name" required placeholder="Enter Full Name" className={inputClass} />
                        </label>
                        {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                        <label className="block text-sm">Username
                            <input name="username" placeholder="Leave blank to auto-generate from email" className={inputClass} />
                        </label>
                        {errors.username && <span className="text-sm text-red-600">{errors.username}</span>}
                        <label className="block text-sm">Email *
                            <input name="email" type="email" required placeholder="Enter Email Address" className={inputClass} />
                        </label>
                        {errors.email && <span className="text-sm text-red-600">{errors.email}</span>}
                        <label className="block text-sm">Phone
                            <input name="phone" placeholder="e.g. 017XXXXXXXX" className={inputClass} />
                        </label>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <label className="block text-sm">Password *
                                <input name="password" type="password" required minLength={6} placeholder="Minimum 6 characters" className={inputClass} />
                            </label>
                            <label className="block text-sm">Confirm Password *
                                <input name="password_confirmation" type="password" required minLength={6} placeholder="Repeat password" className={inputClass} />
                            </label>
                        </div>
                        {errors.password && <span className="text-sm text-red-600">{errors.password}</span>}
                        {errors.password_confirmation && <span className="text-sm text-red-600">{errors.password_confirmation}</span>}
                        {childRole === 'ssp' && (
                            <label className="block text-sm">Company / Brand Name
                                <input name="company_name" placeholder="Optional Company Name" className={inputClass} />
                            </label>
                        )}
                        <div className="grid gap-3 sm:grid-cols-2">
                            <label className="block text-sm">Masking Rate (paisa)
                                <input name="masking_rate_paisa" type="number" min="0" defaultValue={masking || ''} placeholder={String(masking)} className={inputClass} />
                            </label>
                            <label className="block text-sm">Non-Masking Rate (paisa)
                                <input name="non_masking_rate_paisa" type="number" min="0" defaultValue={nonMasking || ''} placeholder={String(nonMasking)} className={inputClass} />
                            </label>
                        </div>
                        <p className="text-xs text-slate-500">Your own rate: masking {rate(masking)} · non-masking {rate(nonMasking)} (100 paisa = ৳1)</p>
                        {errors.role && <span className="text-sm text-red-600">{errors.role}</span>}
                        <div className="flex flex-wrap items-center gap-3">
                            <button type="submit" disabled={processing} className={greenButtonClass}>
                                {childRole === 'ssp' ? 'Create SSP' : 'Create Customer'}
                            </button>
                            <Link href={manageHref} className={`${outlineBtn} border-slate-300 text-slate-700`}>
                                Cancel
                            </Link>
                            <Link href={manageHref} className="inline-flex min-h-11 items-center text-sm text-[#4876FF] underline sm:min-h-0">
                                ← Back to List
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </div>
    );
}


/** Inline rate edit + recharge + status + login-as + edit for one
 * direct child row. Grandchildren (SSP's customers) get Login As
 * only, like the old panel. */
export function ChildActions({ child, direct = true }: { child: User; direct?: boolean }) {
    if (!direct) {
        return (
            <Form action={`/reseller/children/${child.id}/login-as`} method="post">
                <button type="submit" className={`${outlineBtn} border-[#4876FF] bg-[#4876FF] text-white`}>
                    <Icon name="login" className="h-3.5 w-3.5" /> Login As
                </button>
            </Form>
        );
    }
    return (
        <div className="flex flex-col gap-2">
            <Form action={`/reseller/children/${child.id}/rate`} method="put" className="flex flex-wrap items-center gap-1">
                <label className="flex items-center gap-1 text-xs font-semibold text-slate-500">M
                    <input name="masking_rate_paisa" type="number" min="0" required defaultValue={child.masking_rate_paisa ?? 0} aria-label="Masking rate paisa" title="Masking rate (paisa)" className="w-20 rounded border border-slate-300 px-2 py-1.5 text-sm font-normal text-slate-900" />
                </label>
                <label className="flex items-center gap-1 text-xs font-semibold text-slate-500">NM
                    <input name="non_masking_rate_paisa" type="number" min="0" required defaultValue={child.non_masking_rate_paisa ?? 0} aria-label="Non-masking rate paisa" title="Non-masking rate (paisa)" className="w-20 rounded border border-slate-300 px-2 py-1.5 text-sm font-normal text-slate-900" />
                </label>
                <button type="submit" className={`${outlineBtn} border-[#4876FF] text-[#4876FF]`}>
                    <Icon name="tags" className="h-3.5 w-3.5" /> Rate
                </button>
            </Form>
            <Form action={`/reseller/children/${child.id}/recharge`} method="post" className="flex flex-wrap items-center gap-1"
                onBefore={() => confirm(`Update balance for ${child.name}?`)}>
                <input name="amount_paisa" type="number" min="100" required placeholder="Amount (paisa)" aria-label="Recharge amount paisa" className="w-32 rounded border border-slate-300 px-2 py-1.5 text-sm" />
                <select name="type" defaultValue="add" aria-label="Recharge type" className="rounded border border-slate-300 px-2 py-1.5 text-sm">
                    <option value="add">Transfer</option>
                    <option value="deduct">Deduct</option>
                </select>
                <button type="submit" className={`${outlineBtn} border-emerald-600 text-emerald-700`}>
                    <Icon name="money" className="h-3.5 w-3.5" /> Balance
                </button>
            </Form>
            <div className="flex flex-wrap gap-2">
                <Form action={`/reseller/children/${child.id}/login-as`} method="post">
                    <button type="submit" className={`${outlineBtn} border-[#4876FF] bg-[#4876FF] text-white`}>
                        <Icon name="login" className="h-3.5 w-3.5" /> Login As
                    </button>
                </Form>
                <Link href={`/reseller/children/${child.id}/edit`}
                    className={`${outlineBtn} border-slate-400 text-slate-700`}>
                    <Icon name="edit" className="h-3.5 w-3.5" /> Edit
                </Link>
                <Form action={`/reseller/children/${child.id}/status`} method="post"
                    onBefore={() => confirm(child.status === 'active'
                        ? `Suspend ${child.name}?` : `Activate ${child.name}?`)}>
                    <button type="submit" className={`${outlineBtn} ${child.status === 'active' ? 'border-red-400 text-red-700' : 'border-emerald-600 text-emerald-700'}`}>
                        {child.status === 'active' ? 'Suspend' : 'Activate'}
                    </button>
                </Form>
            </div>
        </div>
    );
}

export function SearchBar({ action, search, placeholder, clearHref, children }: {
    action: string;
    search?: string;
    placeholder: string;
    clearHref?: string;
    children?: React.ReactNode;
}) {
    return (
        <form action={action} method="get" className="mb-4 flex flex-wrap items-center gap-2">
            <input name="search" defaultValue={search ?? ''} placeholder={placeholder} className="min-w-0 flex-1 rounded border border-slate-300 bg-white px-3 py-2.5 text-base sm:max-w-sm sm:py-2 sm:text-sm" />
            {children}
            <button type="submit" className={`${buttonClass} shrink-0`}>Search</button>
            {clearHref && (
                <Link href={clearHref} className={`${outlineBtn} shrink-0 border-slate-300 bg-white px-4 py-2.5 text-sm text-slate-700 sm:py-2`}>
                    Clear
                </Link>
            )}
        </form>
    );
}

/** Manage table for one child role (sub-resellers or customers).
 * With hierarchy (SP customers) a scope pill row + Account Hierarchy
 * column appear and SSP-under customers are Login-As only. */
export function ChildManageTable({ children, search, action, emptyText, actorId, hierarchy, scope, parentNames }: {
    children: Paginator<User>;
    search?: string;
    action: string;
    emptyText: string;
    actorId?: number;
    hierarchy?: boolean;
    scope?: string;
    parentNames?: Record<string, string>;
}) {
    const pills: Array<[string, string]> = [
        ['', 'All'], ['direct', 'Direct'], ['ssp', 'Under Sub-Resellers (SSP)'],
    ];
    return (
        <>
            {hierarchy && (
                <div className="mb-3 flex flex-wrap gap-2">
                    {pills.map(([value, label]) => (
                        <Link key={value || 'all'}
                            href={value ? `${action}?scope=${value}` : action}
                            className={`rounded-full border px-3 py-1.5 text-sm font-semibold ${(scope ?? '') === value
                                ? 'border-[#4876FF] bg-[#4876FF] text-white'
                                : 'border-slate-300 bg-white text-slate-700'}`}>
                            {label}
                        </Link>
                    ))}
                </div>
            )}
            <SearchBar action={action} search={search} clearHref={action}
                placeholder="Search by name, username, email, phone..." />
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white shadow-sm">
                <table className="w-full min-w-[920px] text-left text-sm">
                    <thead className="border-b border-slate-200 bg-slate-100">
                        <tr>
                            <th className="px-4 py-2 whitespace-nowrap">#</th>
                            <th className="px-4 py-2 whitespace-nowrap">Name / Username</th>
                            {hierarchy && <th className="px-4 py-2 whitespace-nowrap">Account Hierarchy</th>}
                            <th className="px-4 py-2 whitespace-nowrap">Contact</th>
                            <th className="px-4 py-2 whitespace-nowrap">Balance</th>
                            <th className="px-4 py-2 whitespace-nowrap">Masking Rate</th>
                            <th className="px-4 py-2 whitespace-nowrap">Non-Masking Rate</th>
                            <th className="px-4 py-2 whitespace-nowrap">Status</th>
                            <th className="px-4 py-2 whitespace-nowrap">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {children.data.map((c, i) => {
                            const direct = !hierarchy || actorId === undefined || c.parent_id === actorId;
                            return (
                                <tr key={c.id} className="border-b border-slate-100 align-top">
                                    <td className="px-4 py-2">{(children.current_page - 1) * children.per_page + i + 1}</td>
                                    <td className="px-4 py-2">
                                        <strong>{c.name}</strong>
                                        {c.username && <><br /><span className="text-slate-500">@{c.username}</span></>}
                                        {c.company_name && <><br /><span className="text-xs text-slate-500">{c.company_name}</span></>}
                                    </td>
                                    {hierarchy && (
                                        <td className="px-4 py-2">
                                            {direct
                                                ? <Badge tone="green">Direct</Badge>
                                                : <Badge tone="amber">SSP: {parentNames?.[String(c.parent_id)] ?? `#${c.parent_id}`}</Badge>}
                                        </td>
                                    )}
                                    <td className="px-4 py-2">
                                        <span className="text-slate-600">{c.email}{c.phone ? <><br />{c.phone}</> : null}</span>
                                    </td>
                                    <td className="px-4 py-2">{taka(c.balance_paisa)}</td>
                                    <td className="px-4 py-2"><RateBadge kind="M" paisa={c.masking_rate_paisa} /></td>
                                    <td className="px-4 py-2"><RateBadge kind="NM" paisa={c.non_masking_rate_paisa} /></td>
                                    <td className="px-4 py-2"><StatusBadge status={c.status} /></td>
                                    <td className="px-4 py-2"><ChildActions child={c} direct={direct} /></td>
                                </tr>
                            );
                        })}
                        {children.data.length === 0 && (
                            <tr><td colSpan={hierarchy ? 9 : 8} className="px-4 py-6 text-slate-500"><span className="sticky left-4 inline-block">{emptyText}</span></td></tr>
                        )}
                    </tbody>
                </table>
            </div>
            <PageInfo page={children} />
            <Pagination prev={children.prev_page_url} next={children.next_page_url} />
        </>
    );
}
