import { Head, Link, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';
import type { User } from '../types';

interface SharedProps {
    auth?: { user?: User | null };
    [key: string]: unknown;
}

const NAV: [string, string][] = [
    ['Home', '/'],
    ['Pricing', '/pricing'],
    ['Services', '/services'],
    ['Blogs', '/blogs'],
    ['FAQs', '/faqs'],
    ['About Us', '/about-us'],
    ['Contact Us', '/contact-us'],
    ['API Documentation', '/docs'],
];

// Old PHP public site shell (layouts/web/master + partials/header|footer):
// top header with logo + menu + Login/Register, content, footer links.
// Used by the homepage (and the reseller alias domain, same app) and
// pricing — NOT the black panel sidebar.
export default function WebLayout({ title, children }: { title: string; children: ReactNode }) {
    const user = usePage<SharedProps>().props.auth?.user;
    const [open, setOpen] = useState(false);
    return (
        <div className="flex min-h-screen flex-col bg-[#ecf1f9] text-slate-900">
            <Head title={title} />
            <header className="sticky top-0 z-40 bg-black text-white shadow">
                <div className="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 py-3">
                    <Link href="/" className="flex items-center gap-2">
                        <span className="flex h-9 w-9 items-center justify-center rounded-lg bg-[#0aa5e8] text-xs font-bold">SMS</span>
                        <span className="leading-tight">
                            <span className="block text-lg font-bold tracking-wide">TEXTSMS</span>
                            <span className="block text-[9px] tracking-widest text-slate-300">POWERED BY SOFTCENTS SYSTEMS</span>
                        </span>
                    </Link>
                    <nav className="hidden items-center gap-5 text-sm lg:flex">
                        {NAV.map(([label, href]) => (
                            <a key={label} href={href} className="hover:text-[#7aa2ff]">{label}</a>
                        ))}
                    </nav>
                    <div className="flex items-center gap-2">
                        {user ? (
                            <Link href="/dashboard" className="rounded bg-[#4876FF] px-4 py-2 text-sm font-medium">Dashboard</Link>
                        ) : (
                            <>
                                <Link href="/login" className="rounded border border-white/40 px-4 py-2 text-sm font-medium">Login</Link>
                                <Link href="/register" className="rounded bg-[#4876FF] px-4 py-2 text-sm font-medium">Register</Link>
                            </>
                        )}
                        <button type="button" aria-label="Menu" onClick={() => setOpen(!open)} className="rounded border border-white/25 px-3 py-2 text-sm lg:hidden">☰</button>
                    </div>
                </div>
                {open && (
                    <nav className="border-t border-white/10 px-4 py-3 lg:hidden">
                        {NAV.map(([label, href]) => (
                            <a key={label} href={href} className="block py-2 text-sm">{label}</a>
                        ))}
                    </nav>
                )}
            </header>
            <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-8">{children}</main>
            <footer className="bg-black py-8 text-center text-sm text-slate-300">
                <div className="mb-3 flex flex-wrap justify-center gap-x-5 gap-y-2 px-4">
                    <a href="/about-us">About Us</a>
                    <a href="/pricing">Pricing</a>
                    <a href="/privacy">Privacy Policy</a>
                    <a href="/refund">Refund Policy</a>
                    <a href="/term/services">Terms of Service</a>
                    <a href="/contact-us">Contact Us</a>
                </div>
                <p>Developed by <span className="font-semibold text-[#7aa2ff]">Softcents SMS</span></p>
            </footer>
        </div>
    );
}
