import { Link } from '@inertiajs/react';
import Layout, { cardClass, Pagination } from '../components/Layout';
import type { CmsItem, Paginator } from '../types';

// The CMS list handler sends a paginator ({ data: [...] }), not a bare
// array — treating it as an array crashed the page to a blank screen.
export default function Services({ items }: { items: Paginator<CmsItem> }) {
    const services = items?.data ?? [];
    return (
        <Layout title="Services">
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                {services.map((item) => (
                    <div key={item.id} className={cardClass}>
                        <h2 className="mb-2 font-semibold break-words">
                            <Link href={`/services/${item.slug}`} className="hover:text-[#4876FF]">
                                {item.title}
                            </Link>
                        </h2>
                        <p className="line-clamp-3 text-sm break-words text-slate-600">
                            {item.excerpt ?? item.body ?? ''}
                        </p>
                        <Link
                            href={`/services/${item.slug}`}
                            className="mt-3 inline-block text-sm font-medium text-[#4876FF] hover:underline"
                        >
                            Learn More
                        </Link>
                    </div>
                ))}
                {services.length === 0 && (
                    <div className={`${cardClass} md:col-span-2 lg:col-span-3`}>
                        <p className="text-sm text-slate-500">No services have been published yet.</p>
                    </div>
                )}
            </div>
            <Pagination prev={items?.prev_page_url ?? null} next={items?.next_page_url ?? null} />
        </Layout>
    );
}
