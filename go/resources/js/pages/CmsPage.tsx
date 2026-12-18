import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { CmsItem } from '../types';

export default function CmsPage({ item }: { item: CmsItem }) {
    return (
        <Layout title={item.title}>
            <article className="prose max-w-3xl whitespace-pre-wrap text-slate-800">{item.body ?? ''}</article>
            {item.slug === 'contact-us' && (
                <div className={`${cardClass} mt-8 max-w-xl`}>
                    <h2 className="mb-3 font-semibold">Message পাঠান</h2>
                    <Form action="/contact/store" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <input name="name" required placeholder="নাম" className={inputClass} />
                                <input name="email" type="email" required placeholder="Email" className={inputClass} />
                                {errors.email && <span className="text-sm text-red-600">{errors.email}</span>}
                                <input name="subject" placeholder="Subject" className={inputClass} />
                                <textarea name="message" required placeholder="আপনার message" className={inputClass} rows={4} />
                                <button type="submit" disabled={processing} className={buttonClass}>পাঠান</button>
                            </>
                        )}
                    </Form>
                </div>
            )}
        </Layout>
    );
}
