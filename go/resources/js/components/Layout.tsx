import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { User } from '../types';

interface SharedProps {
    name?: string;
    auth?: { user?: User | null };
    impersonator?: { id: number; name: string } | null;
    unread_notifications?: number;
    [key: string]: unknown;
}

/*
 * Panel layout mirrors the legacy PHP panel (Sophia: design + icons like
 * the old panel so customers do not notice the change): black 300px
 * sidebar, white menu text, blue #4876FF hover/active, light #ecf1f9
 * content background, white cards. Menu groups mirror the PHP sidebars
 * (admin / sp / ssp / users) so every old menu item is findable here.
 */

interface NavLink {
    href: string;
    label: string;
    icon: string;
}

interface NavGroup {
    title: string;
    links: NavLink[];
    icon?: string;
    href?: string;
    badge?: string;
}

// Simple stroke icons in the spirit of the old panel's Font Awesome set.
const ICONS: Record<string, string> = {
    dashboard: 'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z',
    sms: 'M21 12a8 8 0 0 1-8 8H4l2-3a8 8 0 1 1 15-5z',
    users: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8',
    money: 'M2 7a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z',
    chart: 'M3 3v18h18M8 17V9M13 17V5M18 17v-7',
    gear: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19 12a7 7 0 0 0-.1-1.2l2-1.6-2-3.4-2.4 1a7 7 0 0 0-2-1.2L14 3h-4l-.5 2.6a7 7 0 0 0-2 1.2l-2.4-1-2 3.4 2 1.6A7 7 0 0 0 5 12c0 .4 0 .8.1 1.2l-2 1.6 2 3.4 2.4-1a7 7 0 0 0 2 1.2L10 21h4l.5-2.6a7 7 0 0 0 2-1.2l2.4 1 2-3.4-2-1.6c.1-.4.1-.8.1-1.2z',
    globe: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20zM2 12h20M12 2a15 15 0 0 1 0 20 15 15 0 0 1 0-20z',
    shield: 'M12 22s8-3.6 8-10V5l-8-3-8 3v7c0 6.4 8 10 8 10z',
    ticket: 'M3 9V7a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v2a3 3 0 0 0 0 6v2a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-2a3 3 0 0 0 0-6z',
    code: 'm8 6-6 6 6 6M16 6l6 6-6 6',
    inbox: 'M22 12h-6l-2 3h-4l-2-3H2M5.5 5.1 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.7 4H7.3a2 2 0 0 0-1.8 1.1z',
    id: 'M2 8a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2zM6 12h4M6 16h8',
    doc: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M9 13h6M9 17h6',
    lock: 'M5 11h14a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2zM7 11V7a5 5 0 0 1 10 0v4',
    bell: 'M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9M10.3 21a2 2 0 0 0 3.4 0',
    list: 'M8 6h13M8 12h13M8 18h13M3.5 6h.01M3.5 12h.01M3.5 18h.01',
    tag: 'M12 2H2v10l9.3 9.3a1 1 0 0 0 1.4 0l8.6-8.6a1 1 0 0 0 0-1.4zM7 7h.01',
    home: 'm3 10 9-7 9 7v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z',
    mail: 'M4 4h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM22 6l-10 7L2 6',
    clock: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20zM12 6v6l4 2',
};

function Icon({ name }: { name: string }) {
    return (
        <svg
            viewBox="0 0 24 24"
            className="h-[18px] w-[18px] shrink-0"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
        >
            <path d={ICONS[name] ?? ICONS.list} />
        </svg>
    );
}

function userGroups(role: User['role']): NavGroup[] {
    const groups: NavGroup[] = [
        {
            title: 'Main Menu',
            links: [
                { href: '/dashboard', label: 'Dashboard', icon: 'dashboard' },
                { href: '/quick-sms', label: 'Quick SMS', icon: 'sms' },
                { href: '/group-sms', label: 'Group SMS', icon: 'users' },
                { href: '/bulk-sms', label: 'Bulk SMS', icon: 'list' },
                { href: '/inbox', label: 'SMS Inbox', icon: 'inbox' },
                { href: '/messages', label: 'Messages', icon: 'sms' },
                { href: '/sender-ids', label: 'Sender IDs', icon: 'id' },
                { href: '/templates', label: 'Templates', icon: 'doc' },
                { href: '/my-tariff', label: 'My Tariff & Rates', icon: 'tag' },
                { href: '/billing', label: 'Recharge Payments', icon: 'money' },
            ],
        },
        {
            title: 'Manage Campaigns',
            links: [
                { href: '/campaigns/create', label: 'Create Campaign', icon: 'sms' },
                { href: '/campaigns', label: 'Manage Campaigns', icon: 'list' },
            ],
        },
        {
            title: 'Contacts Book',
            links: [
                { href: '/contact-groups', label: 'Manage Groups', icon: 'users' },
                { href: '/contacts/create', label: 'Create Contacts', icon: 'users' },
                { href: '/bulk-contacts', label: 'Bulk Contacts', icon: 'list' },
                { href: '/contacts/manage', label: 'Manage Contacts', icon: 'users' },
            ],
        },
        {
            title: 'Reports',
            links: [
                { href: '/queue-monitor', label: 'Live SMS Monitoring', icon: 'clock' },
                { href: '/reports/expenses', label: 'Expense Summary', icon: 'money' },
                { href: '/reports/analytics', label: 'Advanced Analytics', icon: 'chart' },
                { href: '/reports/quick-sms', label: 'Quick Sms Report', icon: 'sms' },
                { href: '/reports/group-sms', label: 'Group Sms Report', icon: 'users' },
                { href: '/reports/campaigns-sms', label: 'Campaigns Sms Report', icon: 'list' },
                { href: '/reports/subscriptions-sms', label: 'Subscriptions Report', icon: 'tag' },
                { href: '/reports/recharges-sms', label: 'Recharges Report', icon: 'money' },
                { href: '/reports/transactions', label: 'Transactions Report', icon: 'list' },
                { href: '/reports', label: 'All SMS Reports', icon: 'chart' },
            ],
        },
        {
            title: 'Support & Developer',
            links: [
                { href: '/tickets', label: 'Support Tickets', icon: 'ticket' },
                { href: '/notifications', label: 'Notifications', icon: 'bell' },
                { href: '/users/developer-options', label: 'Api Key & Secret', icon: 'lock' },
                { href: '/api-keys', label: 'API Keys', icon: 'code' },
                { href: '/sender-ips', label: 'IP Whitelist', icon: 'shield' },
                { href: '/docs', label: 'API Documentation', icon: 'doc' },
                { href: '/profile', label: 'My Profile', icon: 'users' },
            ],
        },
    ];
    if (role === 'sp' || role === 'ssp') {
        groups.splice(1, 0, {
            title: role === 'sp' ? 'Reseller (SP)' : 'Sub Reseller (SSP)',
            links: [
                ...(role === 'sp'
                    ? [
                          { href: '/reseller/sub-resellers/create', label: 'Create Sub Reseller', icon: 'users' },
                          { href: '/reseller/sub-resellers', label: 'Manage Sub Resellers', icon: 'users' },
                      ]
                    : []),
                { href: '/reseller/customers/create', label: 'Create Customer', icon: 'users' },
                { href: '/reseller/customers', label: 'Manage Customers', icon: 'users' },
                { href: '/reseller/tariffs', label: 'Tariff Management', icon: 'tag' },
                { href: '/reseller/recharge-requests', label: 'Recharge Requests', icon: 'money' },
                { href: '/reseller/my-recharge', label: 'Recharge My Account', icon: 'money' },
                { href: '/reseller/gateways/create', label: 'Add Gateway', icon: 'money' },
                { href: '/reseller/gateways', label: 'Manage Gateways', icon: 'money' },
                { href: '/reseller/queue-monitor', label: 'Live SMS Monitoring', icon: 'clock' },
                { href: '/reseller/profit-loss', label: 'Profit & Loss', icon: 'chart' },
                { href: '/reseller/traffic-reports', label: 'SMS Traffic Reports', icon: 'chart' },
                { href: '/reseller/white-label', label: 'White Label Branding', icon: 'globe' },
                { href: '/reseller/mail-settings', label: 'Mail / SMTP Settings', icon: 'mail' },
                { href: '/dashboard', label: 'Send SMS (User Portal)', icon: 'sms' },
            ],
        });
    }
    if (role === 'admin' || role === 'superadmin') {
        // Old PHP admin sidebar exactly (Sophia screenshot): black
        // sidebar, these items in this order, submenu arrow groups.
        return [
            { title: 'Dashboard', icon: 'dashboard', href: '/admin', links: [] },
            { title: 'Subscription Orders', icon: 'chart', href: '/admin/billing', links: [] },
            { title: 'Recharge Payments', icon: 'money', href: '/admin/billing', links: [] },
            { title: 'Tariff Management', icon: 'tag', href: '/admin/tariffs', links: [] },
            {
                title: 'Resellers (SP)',
                icon: 'users',
                links: [
                    { href: '/admin/users/create?users=sp', label: 'Create Reseller (SP)', icon: 'users' },
                    { href: '/admin/users?role=sp', label: 'All Resellers (SP)', icon: 'users' },
                ],
            },
            {
                title: 'Sub Resellers (SSP)',
                icon: 'list',
                links: [
                    { href: '/admin/users/create?users=ssp', label: 'Create Sub Reseller (SSP)', icon: 'users' },
                    { href: '/admin/users?role=ssp', label: 'All Sub Resellers (SSP)', icon: 'users' },
                ],
            },
            {
                title: 'Manage Customers',
                icon: 'users',
                links: [
                    { href: '/admin/users/create?users=user', label: 'Create Customer', icon: 'users' },
                    { href: '/admin/users?role=customer', label: 'Manage Customers', icon: 'users' },
                    { href: '/admin/users', label: 'All Users', icon: 'users' },
                ],
            },
            {
                title: 'Sender Ids',
                icon: 'id',
                links: [
                    { href: '/admin/sender-ids/create', label: 'Create Senderid', icon: 'id' },
                    { href: '/admin/sender-ids', label: 'Manage Senderids', icon: 'id' },
                ],
            },
            { title: 'IP Whitelist', icon: 'shield', href: '/admin/sender-ips', links: [] },
            {
                title: 'Campaigns',
                icon: 'sms',
                links: [
                    { href: '/admin/campaigns/create', label: 'Create Campaign', icon: 'sms' },
                    { href: '/admin/campaign-groups', label: 'Campaign Groups', icon: 'list' },
                    { href: '/admin/campaign-requests', label: 'Campaign Requests', icon: 'sms' },
                ],
            },
            {
                title: 'SMS Gateways',
                icon: 'globe',
                links: [
                    { href: '/admin/sms-gateways', label: 'Add New', icon: 'globe' },
                    { href: '/admin/sms-gateways', label: 'View List', icon: 'list' },
                    { href: '/admin/gateway-types', label: 'Gateway Types', icon: 'list' },
                ],
            },
            {
                title: 'Manage Staffs',
                icon: 'users',
                links: [
                    { href: '/admin/users/create?users=admin', label: 'Create Staff', icon: 'shield' },
                    { href: '/admin/users?role=admin', label: 'Manage Staffs', icon: 'shield' },
                ],
            },
            { title: 'Live SMS Monitoring', icon: 'clock', href: '/admin/queue-monitor', badge: 'LIVE', links: [] },
            { title: 'SMS Inbox', icon: 'inbox', href: '/admin/inbox', links: [] },
            {
                title: 'Reports',
                icon: 'chart',
                links: [
                    { href: '/reseller/profit-loss', label: 'Profit & Loss', icon: 'chart' },
                    { href: '/admin/reports/advanced', label: 'Advanced Analytics', icon: 'chart' },
                    { href: '/admin/reports/quick-sms', label: 'Quick Sms', icon: 'sms' },
                    { href: '/admin/reports/group-sms', label: 'Group Sms', icon: 'users' },
                    { href: '/admin/reports/campaigns-sms', label: 'Campaigns Sms', icon: 'list' },
                    { href: '/admin/reports/subscriptions-sms', label: 'Subscriptions', icon: 'tag' },
                    { href: '/admin/reports/recharges-sms', label: 'Recharges', icon: 'money' },
                    { href: '/admin/reports/transactions', label: 'Transactions', icon: 'list' },
                ],
            },
            {
                title: 'Website Settings',
                icon: 'gear',
                links: [
                    { href: '/admin/website-settings', label: 'Manage Pages', icon: 'globe' },
                    { href: '/admin/faqs', label: 'Manage FAQs', icon: 'ticket' },
                    { href: '/admin/testimonials', label: 'Testimonials', icon: 'users' },
                    { href: '/admin/services', label: 'Services', icon: 'list' },
                    { href: '/admin/blogs', label: 'Manage Blogs', icon: 'doc' },
                    { href: '/admin/comments', label: 'Blog Comments', icon: 'sms' },
                    { href: '/admin/newsletters', label: 'Newsletters', icon: 'mail' },
                    { href: '/admin/contact-messages', label: 'Contact Messages', icon: 'inbox' },
                ],
            },
            {
                title: 'Roles & Permissions',
                icon: 'shield',
                links: [
                    { href: '/admin/roles', label: 'Roles', icon: 'shield' },
                    { href: '/admin/permissions', label: 'Permissions', icon: 'lock' },
                ],
            },
            {
                title: 'Settings',
                icon: 'gear',
                links: [
                    { href: '/admin/currencies', label: 'Currency', icon: 'money' },
                    { href: '/admin/cron-jobs', label: 'Cron Jobs', icon: 'clock' },
                    { href: '/admin/notice', label: 'Notice Alert', icon: 'bell' },
                    { href: '/admin/sms-settings', label: 'Sms Settings', icon: 'sms' },
                    { href: '/admin/notifications', label: 'Notifications', icon: 'bell' },
                    { href: '/gateways', label: 'Payment Gateways', icon: 'money' },
                    { href: '/admin/plans', label: 'Plans / Packages', icon: 'list' },
                    { href: '/admin/tickets', label: 'Support Tickets', icon: 'ticket' },
                    { href: '/admin/settings', label: 'General Settings', icon: 'gear' },
                ],
            },
        ];
    }
    return groups;
}

// Public (guest) menu: flat top-level links like the old panel sidebar,
// not a collapsible "Menu" group — a group header looked broken and
// collapsed itself on detail pages such as /blogs/{slug}.
const publicGroups: NavGroup[] = [
    { title: 'Home', icon: 'home', href: '/', links: [] },
    { title: 'Pricing', icon: 'tag', href: '/pricing', links: [] },
    { title: 'Services', icon: 'list', href: '/services', links: [] },
    { title: 'Blogs', icon: 'doc', href: '/blogs', links: [] },
    { title: 'FAQs', icon: 'ticket', href: '/faqs', links: [] },
    { title: 'About Us', icon: 'users', href: '/about-us', links: [] },
    { title: 'Contact Us', icon: 'mail', href: '/contact-us', links: [] },
    { title: 'API Documentation', icon: 'code', href: '/docs', links: [] },
    { title: 'Login', icon: 'lock', href: '/login', links: [] },
    { title: 'Register', icon: 'users', href: '/register', links: [] },
];

function SidebarNav({ groups, current, onNavigate }: { groups: NavGroup[]; current: string; onNavigate?: () => void }) {
    const [open, setOpen] = useState<Record<string, boolean>>({});
    const linkClass = (active: boolean) =>
        `flex items-center gap-3 rounded-md px-4 py-3 text-[16px] text-white transition-colors hover:bg-[#4876FF] ${active ? 'bg-[#4876FF]' : ''}`;
    return (
        <nav className="px-4 pb-8">
            {groups.map((g) => {
                const linkActive = (href: string) => {
                    if (href.includes('?')) return current === href;
                    const path = current.split('?')[0];
                    // Detail pages keep their section highlighted
                    // (e.g. /blogs/{slug} -> Blogs, /admin/users/5 -> Users),
                    // but sibling actions (/campaigns/create) do not also
                    // light up the list item (/campaigns).
                    if (path === href) return true;
                    if (href === '/' || !path.startsWith(`${href}/`)) return false;
                    return !/^(create|edit)(\/|$)/.test(path.slice(href.length + 1));
                };
                const groupActive =
                    (g.href !== undefined && linkActive(g.href)) || g.links.some((l) => linkActive(l.href));
                if (g.href !== undefined) {
                    return (
                        <div key={g.title} className="my-1">
                            <Link href={g.href} onClick={onNavigate} className={linkClass(groupActive)}>
                                <Icon name={g.icon ?? 'list'} />
                                <span className="min-w-0 flex-1 break-words">{g.title}</span>
                                {g.badge && (
                                    <span className="rounded bg-emerald-600 px-1.5 py-0.5 text-[11px] font-bold text-white">
                                        {g.badge}
                                    </span>
                                )}
                            </Link>
                        </div>
                    );
                }
                const expanded = open[g.title] ?? groupActive;
                return (
                    <div key={g.title} className="my-1">
                        <button
                            type="button"
                            aria-expanded={expanded}
                            onClick={() => setOpen((s) => ({ ...s, [g.title]: !expanded }))}
                            className={`${linkClass(groupActive && expanded)} w-full text-left`}
                        >
                            <Icon name={g.icon ?? 'list'} />
                            <span className="min-w-0 flex-1 break-words">{g.title}</span>
                            <span aria-hidden="true" className="text-slate-300">
                                {expanded ? '⌄' : '›'}
                            </span>
                        </button>
                        {expanded && (
                            <ul className="mt-1 ml-4 border-l border-slate-700 pl-2">
                                {g.links.map((l) => {
                                    const active = linkActive(l.href);
                                    return (
                                        <li key={`${g.title}-${l.label}`} className="my-1">
                                            <Link href={l.href} onClick={onNavigate} className={linkClass(active)}>
                                                <Icon name={l.icon} />
                                                <span className="min-w-0 break-words">{l.label}</span>
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        )}
                    </div>
                );
            })}
        </nav>
    );
}

export default function Layout({ title, children, hideTitle }: { title: string; children: ReactNode; hideTitle?: boolean }) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const toast = page.flash?.toast;
    const impersonator = page.props.impersonator;
    const unread = page.props.unread_notifications ?? 0;
    const [menuOpen, setMenuOpen] = useState(false);
    const groups = user ? userGroups(user.role) : publicGroups;
    const current = page.url;
    const headerRight = user ? (
        <div className="ml-auto flex shrink-0 items-center gap-3 sm:gap-5">
            <Link href="/notifications" className="relative text-slate-800" aria-label="Notifications">
                <svg viewBox="0 0 24 24" className="h-7 w-7" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <path d={ICONS.bell} />
                </svg>
                {unread > 0 && (
                    <span className="absolute -top-1.5 -right-1.5 flex h-5 min-w-5 items-center justify-center rounded-full bg-red-500 px-1 text-[11px] font-bold text-white">
                        {unread}
                    </span>
                )}
            </Link>
            <Link href="/profile" aria-label={user.name} title={user.name}>
                <span className="flex h-11 w-11 items-center justify-center rounded-full bg-[#dbeafe] text-base font-bold text-[#4876FF]">
                    {user.name.trim().charAt(0).toUpperCase() || 'U'}
                </span>
            </Link>
            <Form action="/logout" method="post" className="hidden sm:block">
                <button type="submit" className="rounded bg-[#4876FF] px-3 py-1.5 text-sm text-white hover:bg-[#3560e0]">
                    Logout
                </button>
            </Form>
        </div>
    ) : (
        // Guest header: Login / Register actions. ("View Website" only
        // makes sense inside the logged-in panel, not on the website.)
        <div className="ml-auto flex shrink-0 items-center gap-2 sm:gap-3">
            <Link
                href="/login"
                className="rounded border border-[#4876FF] px-3 py-1.5 text-sm font-medium whitespace-nowrap text-[#4876FF] hover:bg-[#4876FF] hover:text-white"
            >
                Login
            </Link>
            <Link
                href="/register"
                className="rounded bg-[#4876FF] px-3 py-1.5 text-sm font-medium whitespace-nowrap text-white hover:bg-[#3560e0]"
            >
                Register
            </Link>
        </div>
    );

    const sidebarInner = (onNavigate?: () => void) => (
        <>
            <div className="border-b border-[rgba(69,74,84,0.4)] px-6 py-5">
                <Link href="/" className="flex items-center gap-2" onClick={onNavigate} aria-label="TEXTSMS home">
                    <span className="flex h-11 w-12 shrink-0 items-center justify-center rounded-xl rounded-bl-sm bg-[#0095f6] text-sm font-extrabold text-white">
                        SMS
                    </span>
                    <span className="min-w-0">
                        <span className="block text-[26px] leading-none font-extrabold tracking-wide text-white">
                            TEXTSMS
                        </span>
                        <span className="mt-1 block text-[9px] font-semibold tracking-wider text-slate-200">
                            POWERED BY SOFTCENTS SYSTEMS
                        </span>
                    </span>
                </Link>
                {user && (
                    <p className="mt-1 truncate text-sm text-slate-300">
                        {user.name} · {(user.balance_paisa / 100).toFixed(2)}৳
                    </p>
                )}
            </div>
            <SidebarNav groups={groups} current={current} onNavigate={onNavigate} />
        </>
    );

    return (
        <div className="min-h-screen overflow-x-clip bg-[#ecf1f9] font-[Roboto,Inter,sans-serif] text-[#171717]">
            {/* Desktop sidebar — old panel: fixed black 300px */}
            <aside className="fixed top-0 left-0 z-30 hidden h-full w-[300px] overflow-y-auto bg-black shadow-[0_0_5px_rgba(45,51,103,0.15)] lg:block">
                {sidebarInner()}
            </aside>

            {/* Mobile top bar — old panel: white header */}
            <header className="sticky top-0 z-40 flex items-center gap-3 bg-white px-4 py-3 shadow-sm lg:hidden">
                <button
                    type="button"
                    aria-label={menuOpen ? 'Close menu' : 'Open menu'}
                    aria-expanded={menuOpen}
                    onClick={() => setMenuOpen((v) => !v)}
                    className="flex h-11 w-11 shrink-0 items-center justify-center text-slate-900"
                >
                    <svg viewBox="0 0 24 24" className="h-7 w-7" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
                        <line x1="4" y1="7" x2="20" y2="7" />
                        <line x1="4" y1="12" x2="20" y2="12" />
                        <line x1="4" y1="17" x2="20" y2="17" />
                    </svg>
                </button>
                {user ? (
                    <Link href="/" className="flex min-w-0 items-center gap-2 text-[17px] font-semibold whitespace-nowrap text-[#4876FF]">
                        <Icon name="globe" /> View Website
                    </Link>
                ) : (
                    <Link href="/" className="flex min-w-0 items-center gap-2" aria-label="TEXTSMS home">
                        <span className="flex h-8 w-9 shrink-0 items-center justify-center rounded-lg rounded-bl-sm bg-[#0095f6] text-[10px] font-extrabold text-white">
                            SMS
                        </span>
                        <span className="text-lg font-extrabold tracking-wide whitespace-nowrap text-slate-900">TEXTSMS</span>
                    </Link>
                )}
                {headerRight}
            </header>
            {/* Mobile drawer */}
            {menuOpen && (
                <div className="fixed inset-0 z-50 lg:hidden">
                    <div className="absolute inset-0 bg-black/50" onClick={() => setMenuOpen(false)} />
                    <aside className="absolute top-0 left-0 h-full w-[300px] max-w-[85vw] overflow-y-auto bg-black shadow-xl">
                        <button
                            type="button"
                            aria-label="Close menu"
                            onClick={() => setMenuOpen(false)}
                            className="absolute top-3 right-3 z-10 flex h-10 w-10 items-center justify-center rounded-full text-white hover:bg-white/10"
                        >
                            <svg viewBox="0 0 24 24" className="h-6 w-6" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
                                <line x1="6" y1="6" x2="18" y2="18" />
                                <line x1="18" y1="6" x2="6" y2="18" />
                            </svg>
                        </button>
                        {sidebarInner(() => setMenuOpen(false))}
                        {user && (
                            <div className="px-6 pb-8">
                                <Form action="/logout" method="post">
                                    <button type="submit" className="w-full rounded bg-[#4876FF] px-4 py-3 text-white">
                                        Logout
                                    </button>
                                </Form>
                            </div>
                        )}
                    </aside>
                </div>
            )}

            <div className="flex min-h-screen flex-col lg:pl-[300px]">
                {/* Desktop header bar — old panel: white header */}
                <div className="sticky top-0 z-20 hidden items-center gap-4 bg-white px-6 py-3 shadow-sm lg:flex">
                    {user ? (
                        <Link href="/" className="flex items-center gap-2 text-[17px] font-semibold text-[#4876FF]">
                            <Icon name="globe" /> View Website
                        </Link>
                    ) : (
                        <span className="text-[17px] font-semibold text-slate-700">Bulk SMS Platform</span>
                    )}
                    {user && (
                        <span className="text-sm text-slate-600">
                            Balance: <strong>{(user.balance_paisa / 100).toFixed(2)}৳</strong>
                        </span>
                    )}
                    {headerRight}
                </div>
                {impersonator && (
                    <div className="border-b border-amber-300 bg-amber-100 px-4 py-2 text-center text-sm text-amber-900">
                        You are logged in as <strong>{user?.name ?? 'another user'}</strong> (impersonated by {impersonator.name}).{' '}
                        <Link href="/return-to-admin" className="font-medium underline">Return to your account</Link>
                    </div>
                )}
                <main className="mx-auto flex w-full max-w-7xl flex-1 flex-col px-3 py-5 sm:px-6 sm:py-8">
                    {!hideTitle && <h1 className="mb-4 break-words text-xl font-bold sm:mb-6 sm:text-2xl">{title}</h1>}
                    {typeof toast === 'string' && (
                        <div className="mb-6 rounded border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                            {toast}
                        </div>
                    )}
                    {children}
                    <div className="h-10 shrink-0" aria-hidden="true" />
                    <footer className="mt-auto border-t border-slate-200 pt-4 pb-2 text-center text-sm text-slate-500">
                        <nav className="mb-2 flex flex-wrap items-center justify-center gap-x-4 gap-y-1" aria-label="Footer">
                            <Link href="/about-us" className="hover:text-[#4876FF]">About Us</Link>
                            <Link href="/pricing" className="hover:text-[#4876FF]">Pricing</Link>
                            <Link href="/privacy" className="hover:text-[#4876FF]">Privacy Policy</Link>
                            <Link href="/refund" className="hover:text-[#4876FF]">Refund Policy</Link>
                            <Link href="/term/services" className="hover:text-[#4876FF]">Terms of Service</Link>
                            <Link href="/contact-us" className="hover:text-[#4876FF]">Contact Us</Link>
                        </nav>
                        Developed by <span className="font-semibold text-[#4876FF]">Softcents SMS</span>
                    </footer>
                </main>
            </div>
        </div>
    );
}

export function Pagination({ prev, next }: { prev: string | null; next: string | null }) {
    if (!prev && !next) return null;
    return (
        <div className="mt-4 flex flex-wrap gap-3 text-sm">
            {prev && (
                <Link href={prev} className="rounded border border-slate-300 bg-white px-4 py-2.5">
                    ← Previous
                </Link>
            )}
            {next && (
                <Link href={next} className="rounded border border-slate-300 bg-white px-4 py-2.5">
                    Next →
                </Link>
            )}
        </div>
    );
}

export const inputClass =
    'w-full min-w-0 rounded border border-slate-300 bg-white px-3 py-2.5 text-base focus:border-[#4876FF] focus:outline-none sm:py-2 sm:text-sm';
export const buttonClass =
    'inline-flex min-h-11 items-center justify-center rounded bg-[#4876FF] px-4 py-2.5 text-sm font-medium text-white hover:bg-[#3560e0] disabled:opacity-50 sm:min-h-0 sm:py-2';
export const cardClass = 'rounded-lg border border-slate-200 border-t-4 border-t-[#4876FF] bg-white p-4 shadow-sm sm:p-5';

/** Public URL for a stored upload path (avatar/logo/favicon). Uploads
 * live on the public disk under uploads/... and are served at
 * /storage/<path>; full URLs and absolute paths pass through as-is. */
export function imageUrl(path?: string | null): string | null {
    if (!path) return null;
    if (/^(https?:)?\/\//.test(path) || path.startsWith('/')) return path;
    return `/storage/${path.replace(/^storage\//, '')}`;
}
