import { Link } from '@inertiajs/react';
import Layout, { buttonClass, cardClass } from '../components/Layout';
import type { Paginator, Rates, SmsPackage } from '../types';
import { taka } from '../types';

interface Props {
    packages: Paginator<SmsPackage>;
    rates: Rates;
}

const features = [
    ['Masking SMS', 'নিজের ব্র্যান্ড নামে Sender ID দিয়ে SMS পাঠান।'],
    ['Non-Masking SMS', 'সাধারণ নম্বর থেকে কম খরচে bulk SMS।'],
    ['HTTP API', 'API key দিয়ে নিজের সফটওয়্যার থেকে SMS পাঠান।'],
    ['Delivery Report', 'প্রতিটি SMS-এর DLR status দেখুন reports-এ।'],
    ['Contacts & Groups', 'Contact group বানিয়ে group SMS পাঠান।'],
    ['বাংলা SMS', 'Bangla (Unicode) ও English — segment হিসাব স্বয়ংক্রিয়।'],
];

export default function Home({ packages, rates }: Props) {
    return (
        <Layout title="SoftCents SMS — Bulk SMS Platform">
            <p className="mb-8 max-w-2xl text-slate-700">
                বাংলাদেশের ব্যবসার জন্য masking ও non-masking bulk SMS, Sender ID, HTTP API আর delivery report —
                সব এক জায়গায়। Non-masking {taka(rates.non_masking_paisa)}/segment, masking {taka(rates.masking_paisa)}/segment থেকে শুরু।
            </p>
            <div className="mb-10 flex gap-3">
                <Link href="/register" className={buttonClass}>শুরু করুন</Link>
                <Link href="/pricing" className="rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium">
                    প্যাকেজ দেখুন
                </Link>
            </div>
            <div className="mb-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {features.map(([title, body]) => (
                    <div key={title} className={cardClass}>
                        <h2 className="mb-1 font-semibold">{title}</h2>
                        <p className="text-sm text-slate-600">{body}</p>
                    </div>
                ))}
            </div>
            <h2 className="mb-4 text-xl font-bold">জনপ্রিয় প্যাকেজ</h2>
            <PackageGrid packages={packages.data} />
        </Layout>
    );
}

export function PackageGrid({ packages }: { packages: SmsPackage[] }) {
    if (packages.length === 0) {
        return <p className="text-sm text-slate-600">এখনো কোনো প্যাকেজ প্রকাশিত হয়নি।</p>;
    }
    return (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {packages.map((pkg) => (
                <div key={pkg.id} className={cardClass}>
                    <h3 className="font-semibold">{pkg.name}</h3>
                    <p className="mt-2 text-2xl font-bold">{taka(pkg.price_paisa)}</p>
                    <ul className="mt-3 space-y-1 text-sm text-slate-600">
                        <li>ব্যালেন্স ক্রেডিট: {taka(pkg.balance_credit_paisa)}</li>
                        <li>Masking rate: {taka(pkg.masking_rate_paisa)}/segment</li>
                        <li>Non-masking rate: {taka(pkg.non_masking_rate_paisa)}/segment</li>
                        <li>মেয়াদ: {pkg.validity_days} দিন</li>
                    </ul>
                </div>
            ))}
        </div>
    );
}
