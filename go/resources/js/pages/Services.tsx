import { Link } from '@inertiajs/react';
import Layout, { cardClass } from '../components/Layout';
import type { CmsItem } from '../types';

export default function Services({ items }: { items: CmsItem[] }) {
    return (
        <Layout title="Services">
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                {items.map((item) => (
                    <div key={item.id} className={cardClass}>
                        <h2 className="mb-2 font-semibold">
                            <Link href={`/services/${item.slug}`} className="hover:text-emerald-700">{item.title}</Link>
                        </h2>
                        <p className="text-sm text-slate-600">{item.excerpt ?? ''}</p>
                    </div>
                ))}
                {items.length === 0 && <p className="text-slate-500">এখনো কিছু নেই।</p>}
            </div>
        </Layout>
    );
}
