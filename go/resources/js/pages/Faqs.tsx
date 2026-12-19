import Layout, { cardClass, Pagination } from '../components/Layout';
import type { CmsItem, Paginator } from '../types';

// The CMS list handler sends a paginator ({ data: [...] }), not a bare
// array — treating it as an array crashed the page to a blank screen.
export default function Faqs({ items }: { items: Paginator<CmsItem> }) {
    const faqs = items?.data ?? [];
    return (
        <Layout title="FAQs">
            <div className="max-w-3xl space-y-3">
                {faqs.map((item) => (
                    <details key={item.id} className={cardClass}>
                        <summary className="cursor-pointer font-semibold break-words">{item.title}</summary>
                        <p className="mt-2 text-sm break-words whitespace-pre-wrap text-slate-700">
                            {item.body ?? item.excerpt ?? ''}
                        </p>
                    </details>
                ))}
                {faqs.length === 0 && (
                    <div className={cardClass}>
                        <p className="text-sm text-slate-500">No FAQs have been published yet.</p>
                    </div>
                )}
            </div>
            <Pagination prev={items?.prev_page_url ?? null} next={items?.next_page_url ?? null} />
        </Layout>
    );
}
