import Layout, { cardClass } from '../components/Layout';
import type { CmsItem } from '../types';

export default function Faqs({ items }: { items: CmsItem[] }) {
    return (
        <Layout title="FAQs">
            <div className="space-y-3">
                {items.map((item) => (
                    <details key={item.id} className={cardClass}>
                        <summary className="cursor-pointer font-semibold">{item.title}</summary>
                        <p className="mt-2 whitespace-pre-wrap text-sm text-slate-700">{item.body ?? ''}</p>
                    </details>
                ))}
                {items.length === 0 && <p className="text-slate-500">এখনো FAQ নেই।</p>}
            </div>
        </Layout>
    );
}
