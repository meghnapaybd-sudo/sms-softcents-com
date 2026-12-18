import Layout from '../components/Layout';
import type { CmsItem } from '../types';

export default function ServiceShow({ item }: { item: CmsItem }) {
    return (
        <Layout title={item.title}>
            {item.excerpt && <p className="mb-4 text-slate-600">{item.excerpt}</p>}
            <article className="max-w-3xl whitespace-pre-wrap text-slate-800">{item.body ?? ''}</article>
        </Layout>
    );
}
