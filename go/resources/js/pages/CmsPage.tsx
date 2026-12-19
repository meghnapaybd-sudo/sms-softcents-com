import { Form } from '@inertiajs/react';
import Layout, { buttonClass, cardClass, inputClass } from '../components/Layout';
import type { CmsItem } from '../types';

export default function CmsPage({ item }: { item: CmsItem }) {
    const hasBody = Boolean(item.body?.trim());
    return (
        <Layout title={item.title}>
            {(hasBody || item.slug !== 'contact-us') && (
                <div className={`${cardClass} max-w-3xl`}>
                    <article className="break-words whitespace-pre-wrap text-slate-800">
                        {hasBody ? item.body : 'This page has no content yet. Please check back soon.'}
                    </article>
                </div>
            )}
            {item.slug === 'contact-us' && (
                <div className={`${cardClass} max-w-xl ${hasBody ? 'mt-8' : ''}`}>
                    <h2 className="mb-3 font-semibold">Send Us a Message</h2>
                    <Form action="/contact/store" method="post" className="space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm">
                                    Name
                                    <input name="name" required placeholder="Your name" autoComplete="name" className={inputClass} />
                                    {errors.name && <span className="text-red-600">{errors.name}</span>}
                                </label>
                                <label className="block text-sm">
                                    Email
                                    <input name="email" type="email" required placeholder="Email" autoComplete="email" className={inputClass} />
                                    {errors.email && <span className="text-red-600">{errors.email}</span>}
                                </label>
                                <label className="block text-sm">
                                    Subject
                                    <input name="subject" placeholder="Subject" className={inputClass} />
                                    {errors.subject && <span className="text-red-600">{errors.subject}</span>}
                                </label>
                                <label className="block text-sm">
                                    Message
                                    <textarea name="message" required placeholder="Your message" className={inputClass} rows={4} />
                                    {errors.message && <span className="text-red-600">{errors.message}</span>}
                                </label>
                                <button type="submit" disabled={processing} className={buttonClass}>
                                    Send Message
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            )}
        </Layout>
    );
}
