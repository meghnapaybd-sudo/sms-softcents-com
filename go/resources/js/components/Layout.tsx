import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { User } from '../types';

interface SharedProps {
    name?: string;
    auth?: { user?: User | null };
    impersonator?: { id: number; name: string } | null;
    [key: string]: unknown;
}

export default function Layout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user;
    const toast = page.flash?.toast;
    const impersonator = page.props.impersonator;

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-4 px-4 py-3">
                    <Link href="/" className="text-lg font-bold text-emerald-700">
                        SoftCents SMS
                    </Link>
                    <nav className="flex flex-wrap items-center gap-3 text-sm">
                        <Link href="/pricing" className="hover:text-emerald-700">Pricing</Link>
                        {user ? (
                            <>
                                <Link href="/dashboard" className="hover:text-emerald-700">Dashboard</Link>
                                <Link href="/send" className="hover:text-emerald-700">SMS পাঠান</Link>
                                <Link href="/contacts" className="hover:text-emerald-700">Contacts</Link>
                                <Link href="/campaigns" className="hover:text-emerald-700">Campaigns</Link>
                                <Link href="/reports" className="hover:text-emerald-700">Reports</Link>
                                <Link href="/sender-ids" className="hover:text-emerald-700">Sender ID</Link>
                                <Link href="/templates" className="hover:text-emerald-700">Templates</Link>
                                <Link href="/sender-ips" className="hover:text-emerald-700">IP Whitelist</Link>
                                <Link href="/inbox" className="hover:text-emerald-700">Inbox</Link>
                                <Link href="/tickets" className="hover:text-emerald-700">Support</Link>
                                <Link href="/billing" className="hover:text-emerald-700">Billing</Link>
                                <Link href="/gateways" className="hover:text-emerald-700">Gateways</Link>
                                <Link href="/reseller/profit-loss" className="hover:text-emerald-700">Profit/Loss</Link>
                                <Link href="/reseller/white-label" className="hover:text-emerald-700">White Label</Link>
                                <Link href="/reseller" className="hover:text-emerald-700">Reseller</Link>
                                <Link href="/api-keys" className="hover:text-emerald-700">API Keys</Link>
                                {user.role === 'admin' && (
                                    <Link href="/admin" className="font-medium text-red-700">Admin</Link>
                                )}
                            </>
                        ) : (
                            <>
                                <Link href="/login" className="hover:text-emerald-700">Login</Link>
                                <Link href="/register" className="rounded bg-emerald-600 px-3 py-1.5 text-white hover:bg-emerald-700">
                                    Register
                                </Link>
                            </>
                        )}
                    </nav>
                    {user && (
                        <div className="ml-auto flex items-center gap-3 text-sm">
                            <span className="text-slate-600">{user.name}</span>
                            <Form action="/logout" method="post">
                                <button type="submit" className="text-slate-600 underline hover:text-slate-900">
                                    Logout
                                </button>
                            </Form>
                        </div>
                    )}
                </div>
            </header>
            {impersonator && (
                <div className="border-b border-amber-300 bg-amber-100 px-4 py-2 text-center text-sm text-amber-900">
                    আপনি <strong>{impersonator.name}</strong> হিসেবে login করে আছেন।{' '}
                    <Link href="/return-to-admin" className="font-medium underline">নিজের account-এ ফিরুন</Link>
                </div>
            )}
            <main className="mx-auto max-w-6xl px-4 py-8">
                <h1 className="mb-6 text-2xl font-bold">{title}</h1>
                {typeof toast === 'string' && (
                    <div className="mb-6 rounded border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                        {toast}
                    </div>
                )}
                {children}
            </main>
        </div>
    );
}

export function Pagination({ prev, next }: { prev: string | null; next: string | null }) {
    if (!prev && !next) return null;
    return (
        <div className="mt-4 flex gap-3 text-sm">
            {prev && <Link href={prev} className="rounded border border-slate-300 bg-white px-3 py-1.5">← আগের</Link>}
            {next && <Link href={next} className="rounded border border-slate-300 bg-white px-3 py-1.5">পরের →</Link>}
        </div>
    );
}

export const inputClass =
    'w-full rounded border border-slate-300 bg-white px-3 py-2 text-sm focus:border-emerald-500 focus:outline-none';
export const buttonClass =
    'rounded bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-700 disabled:opacity-50';
export const cardClass = 'rounded-lg border border-slate-200 bg-white p-5 shadow-sm';
