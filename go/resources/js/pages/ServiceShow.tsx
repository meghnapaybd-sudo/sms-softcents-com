import { Link } from '@inertiajs/react';
import Layout, { cardClass } from '../components/Layout';
import type { CmsItem } from '../types';

export default function ServiceShow({ item }: { item: CmsItem }) {
    return (
        <Layout title={item.title}>
            <div className={`${cardClass} max-w-3xl`}>
                {item.excerpt && <p className="mb-4 break-words text-slate-600">{item.excerpt}</p>}
                <article className="break-words whitespace-pre-wrap text-slate-800">
                    {item.body?.trim() ? item.body : 'Details for this service will be published soon.'}
                </article>
            </div>
            <Link href="/services" className="mt-6 inline-block text-sm font-medium text-[#4876FF] hover:underline">
                ← Back to Services
            </Link>
        </Layout>
    );
}
